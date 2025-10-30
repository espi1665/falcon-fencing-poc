package grpc

import (
	"fmt"
	"net"
	pb "falcon-fencing-poc/internal/proto/helloworld"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// GrpcServer wraps the gRPC functionality for Falcon Fencing
type GrpcServer struct {
	estimateService *EstimateServer
	server         *grpc.Server
	log            *logrus.Logger
	port           int
}

// NewGrpcServer creates a new gRPC server instance for Falcon Fencing
func NewGrpcServer(logger *logrus.Logger, port int) *GrpcServer {
	return &GrpcServer{
		estimateService: NewEstimateServer(logger),
		server:         grpc.NewServer(),
		log:            logger,
		port:           port,
	}
}

// StartServer starts the gRPC server for Falcon Fencing services
func (g *GrpcServer) StartServer() error {
	// Register the fence estimator service
	pb.RegisterFenceEstimatorServer(g.server, g.estimateService)
	
	// Enable reflection for grpcurl and other tools
	reflection.Register(g.server)
	
	// Listen on the specified port
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", g.port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %v", g.port, err)
	}
	
	g.log.Infof("Starting Falcon Fencing gRPC server on %s", lis.Addr())
	g.log.Info("gRPC reflection enabled - you can use grpcurl to test")
	g.log.Info("Services registered: FenceEstimator")
	
	// Start serving gRPC requests
	return g.server.Serve(lis)
}

// GracefulStop gracefully stops the gRPC server
func (g *GrpcServer) GracefulStop() {
	g.log.Info("Gracefully stopping gRPC server")
	g.server.GracefulStop()
}