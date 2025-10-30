package server

import (
	"context"
	"database/sql"
	"errors"
	"falcon-fencing-poc/api"
	"falcon-fencing-poc/handlers"
	grpcservice "falcon-fencing-poc/internal/grpc"
	"falcon-fencing-poc/middleware"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/kelseyhightower/envconfig"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

type Environment struct {
	// Initialize env vars

	// Sample on how to force env vars to be present during application startup
	// SomeEnvVar string `envconfig:"SomeEnvVar" required:"true"`

	// General Env Vars
	Port     int    `envconfig:"APP_PORT" default:"8000"`
	GrpcPort int    `envconfig:"GRPC_PORT" default:"9000"`
	Env      string `envconfig:"APP_ENV" default:"LOCAL"`
	LogLevel string `envconfig:"LOG_LEVEL" default:"4"`

	// Database Env Vars
	DBHost     string `envconfig:"DB_HOST" default:"localhost"`
	DBPort     string `envconfig:"DB_PORT" default:"5430"`
	DBUser     string `envconfig:"DB_USER" default:"postgres"`
	DBPassword string `envconfig:"DB_PASSWORD" default:"postgres"`
	DBName     string `envconfig:"DB_NAME" default:"falcon"`
	DBSSLMode  string `envconfig:"DB_SSLMODE" default:"disable"`
}

type Server struct {
	s                    *http.Server
	grpcServer           *grpcservice.GrpcServer
	log                  *logrus.Logger
	env                  *Environment
	FalconFencingHandler *handlers.FalconFencingHandler
}

func NewServer() *Server {

	id := "server"
	router := gin.New()
	// Get env
	var env Environment
	err := envconfig.Process("", &env)
	if err != nil {
		fmt.Printf("failed to load environment variables: %s", err.Error())
		os.Exit(1)
	}

	// Declare log packages and configs
	logPackage := logrus.New()

	// Set log level based on environment
	switch env.LogLevel {
	case "0":
		logPackage.SetLevel(logrus.PanicLevel)
	case "1":
		logPackage.SetLevel(logrus.FatalLevel)
	case "2":
		logPackage.SetLevel(logrus.ErrorLevel)
	case "3":
		logPackage.SetLevel(logrus.WarnLevel)
	case "4":
		logPackage.SetLevel(logrus.InfoLevel)
	case "5":
		logPackage.SetLevel(logrus.DebugLevel)
	default:
		logPackage.SetLevel(logrus.InfoLevel)
	}

	// Set JSON formatter for structured logging
	logPackage.SetFormatter(&logrus.JSONFormatter{})

	router.Use(gin.Recovery())

	// Static Paths SwaggerUI
	router.StaticFS("/swaggerui/", http.Dir("./swaggerui"))

	// Enable CORS for specific origins
	corsConfig := cors.Config{
		AllowAllOrigins:        true,
		AllowMethods:           []string{"*"},
		AllowPrivateNetwork:    true,
		AllowHeaders:           []string{"*"},
		AllowCredentials:       true,
		AllowWildcard:          true,
		AllowBrowserExtensions: true,
	}
	router.Use(cors.New(corsConfig))

	// Get the swagger object
	swagger, err := api.GetSwagger()
	if err != nil {
		n, _ := fmt.Fprintf(os.Stderr, "Error loading swagger spec\n: %s", err)
		logPackage.WithField("component", id).Errorf("Error loading swagger spec: %d", n)
		os.Exit(1)
	}
	swagger.Servers = nil

	// Initialize the middleware and add to gin router
	// This verifies the swagger spec and initializes it in the middleware
	// This will present consumers to input incorrect data and error automatically if they don't pass validation
	mw := createMiddleWare(swagger)
	router.Use(mw)

	// Initialize Database Connection
	dbConnStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		env.DBHost, env.DBPort, env.DBUser, env.DBPassword, env.DBName, env.DBSSLMode)

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		n, _ := fmt.Fprintf(os.Stderr, "Error connecting to database: %s", err.Error())
		logPackage.WithField("component", id).Errorf("Error connecting to database: %d", n)
		os.Exit(1)
	}

	// Test the database connection
	if err := db.Ping(); err != nil {
		logPackage.WithField("component", id).Warn("Database ping failed, but continuing startup: %s", err.Error())
	} else {
		logPackage.WithField("component", id).Info("Database connection established successfully")
	}

	// Initialize Handler
	falconFencingHandler, err := handlers.NewFalconFencingHandler(logPackage, db)
	if err != nil {
		n, _ := fmt.Fprintf(os.Stderr, "Error creating handlers , %s", err.Error())
		logPackage.WithField("component", id).Errorf("Error creating handlers: %d", n)
		os.Exit(1)
	}

	router.Use(gin.Logger())
	//Register the handlers
	api.RegisterHandlers(router, falconFencingHandler)

	// create and return http server
	s := &http.Server{
		Handler: router,
		Addr:    fmt.Sprintf("0.0.0.0:%d", env.Port),
	}

	// Initialize gRPC-like server
	grpcServer := grpcservice.NewGrpcServer(logPackage, env.GrpcPort)

	logPackage.WithField("component", id).Infof("gRPC server initialized and will listen on port %d", env.GrpcPort)

	return &Server{
		s:                    s,
		grpcServer:           grpcServer,
		log:                  logPackage,
		env:                  &env,
		FalconFencingHandler: falconFencingHandler,
	}
}

// createMiddleWare to validate swagger spec
func createMiddleWare(swagger *openapi3.T) gin.HandlerFunc {

	validator := middleware.OapiRequestValidatorWithOptions(swagger,
		&middleware.Options{
			Options: openapi3filter.Options{
				ExcludeRequestBody: false, // @@@@ make it false else the request body will not be validated as per swagger spec @@@@
			},
		})
	return validator
}

// Start the application server
func Start(srv *Server) {

	id := "server"
	srv.log.WithField("component", id).Info("Starting servers (HTTP and gRPC)...")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	// Start HTTP server in a goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		srv.log.WithField("component", id).Infof("Starting HTTP server on port %d", srv.env.Port)
		if err := srv.s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			srv.log.WithField("component", id).Errorf("HTTP server error: %s\n", err)
		}
	}()

	// Start gRPC server in a goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		srv.log.WithField("component", id).Infof("Starting gRPC server on port %d", srv.env.GrpcPort)
		if err := srv.grpcServer.StartServer(); err != nil {
			srv.log.WithField("component", id).Errorf("gRPC server error: %s\n", err)
		}
	}()

	srv.log.WithField("component", id).Info("Servers are ready! HTTP on port %d, gRPC on port %d", srv.env.Port, srv.env.GrpcPort)

	// Wait for interrupt signal
	<-ctx.Done()

	// Graceful shutdown
	srv.log.WithField("component", id).Info("Shutting down gracefully, press Ctrl+C again to force")

	// Shutdown HTTP server
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.s.Shutdown(shutdownCtx); err != nil {
		srv.log.WithField("component", id).Errorf("HTTP server forced to shutdown: %s", err.Error())
	}

	// Gracefully shutdown gRPC server
	srv.grpcServer.GracefulStop()

	srv.log.WithField("component", id).Info("Servers exiting")
}
