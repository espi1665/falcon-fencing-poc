package tests

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func setupHealthTest() map[string]string {
	if envVars == nil {
		envVars = getEnvs()
	}
	return envVars
}

func teardownHealthTest() {
	// Teardown logic
}

// getHealthURL returns the health check URL
func getHealthURL() string {
	// In stage/prod environment, use the main service URL for health checks
	mainUrl := os.Getenv("FACLON_FENCING_POC_URL")
	if mainUrl != "" && !isLocalEnvironment(mainUrl) {
		return mainUrl // In stage/prod, health endpoints are on the same URL
	}

	// Default to local health port for development
	return "http://localhost:8000"
}

// isLocalEnvironment checks if we're running in local development environment
func isLocalEnvironment(url string) bool {
	return url == "" ||
		strings.Contains(url, "localhost") ||
		strings.Contains(url, "127.0.0.1") ||
		strings.Contains(url, ":8080") ||
		strings.Contains(url, ":8000")
}

// TestReadinessEndpoint tests the readiness endpoint of the IMP Inc DB service.
func TestReadinessEndpoint(t *testing.T) {
	_ = setupHealthTest()
	defer teardownHealthTest()

	healthURL := getHealthURL()
	resp, err := http.Get(healthURL + "/api/readiness")
	if err != nil {
		t.Errorf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Failed to read response: %v", err)
	}

	// Parse the JSON response - it's a simple string, not an object
	var response string
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse JSON response: %v", err)
	}

	// Check that it has the expected value
	if response != "Readiness::OK" {
		t.Errorf("Expected 'Readiness::OK', got response: %s", string(body))
	}
}

// TestLivenessEndpoint tests the liveness endpoint of the IMP Inc DB service.
func TestLivenessEndpoint(t *testing.T) {
	_ = setupHealthTest()
	defer teardownHealthTest()

	healthURL := getHealthURL()
	req, err := http.NewRequest("GET", healthURL+"/api/liveliness", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Failed to read response: %v", err)
	}

	// Parse the JSON response - it's a simple string, not an object
	var response string
	if err := json.Unmarshal(body, &response); err != nil {
		t.Errorf("Failed to parse JSON response: %v", err)
	}

	// Check that it has the expected value (liveness should always be healthy)
	if response != "Liveliness::OK" {
		t.Errorf("Expected 'Liveliness::OK', got response: %s", string(body))
	}
}
