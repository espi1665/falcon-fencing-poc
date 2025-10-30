package tests

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

// global envVars is used in all integration tests
var envVars map[string]string

// createHTTPClient creates an HTTP client with appropriate timeout for integration tests
func createHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second, // 30 second timeout for integration tests
	}
}

// getEnvs initializes the test environment by loading the .env file and returning environment variables.
func getEnvs() map[string]string {
	err := godotenv.Load("../.env")
	if err != nil {
		// If .env file doesn't exist, we're probably in CI/CD environment
		log.Println("Warning: .env file not found, using environment variables")
	}

	// Priority: Environment variable > .env file > default
	impIncDbUrl := os.Getenv("FACLON_FENCING_POC_URL")
	if impIncDbUrl == "" {
		impIncDbUrl = "http://localhost:8080" // fallback for local development
	}

	envVars := map[string]string{
		"FACLON_FENCING_POC_URL": impIncDbUrl,
	}

	// Log the environment variables to console for debugging env vars
	fmt.Println(strings.Repeat("-", 80))
	fmt.Printf("FACLON_FENCING_POC_URL: %s\n", envVars["FACLON_FENCING_POC_URL"]) // Log to console
	if strings.Contains(envVars["FACLON_FENCING_POC_URL"], "localhost") {
		envVars["env"] = "local"
		fmt.Println("env=local")
	} else if strings.Contains(envVars["FACLON_FENCING_POC_URL"], "stage") {
		envVars["env"] = "stage"
		fmt.Println("env=stage")
	} else {
		envVars["env"] = "stage" // Default to stage for CI environments
		fmt.Printf("env=stage (default - URL pattern not recognized: %s)\n", envVars["FACLON_FENCING_POC_URL"])
	}
	fmt.Println(strings.Repeat("-", 80))
	return envVars
}

// getRandomString generates a random string of 3 uppercase letters and digits.
func getRandomString() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 3)

	for i := 0; i < 3; i++ {
		result[i] = chars[rand.Intn(len(chars))]
	}

	return string(result)
}

func assertNoErr(t *testing.T, err error, msg string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", msg, err)
	}
}
