package tests

import (
	"bytes"
	"encoding/json"
	"falcon-fencing-poc/api"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Project response structures using API types
type CreateProjectResponse struct {
	Success bool   `json:"success"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

type GetProjectsResponse struct {
	Projects []api.Project `json:"projects"`
	Total    int           `json:"total"`
}

func setupProjectsTest() map[string]string {
	if envVars == nil {
		envVars = getEnvs()
	}
	return envVars
}

func teardownProjectsTest() {
	// Teardown logic - could clean up test projects if needed
}

// getProjectsURL returns the projects API URL
func getProjectsURL() string {
	// In stage/prod environment, use the main service URL
	mainUrl := os.Getenv("FACLON_FENCING_POC_URL")
	if mainUrl != "" && !isLocalEnvironment(mainUrl) {
		return mainUrl // In stage/prod, API endpoints are on the same URL
	}

	// Default to local development port
	return "http://localhost:8000"
}

// EndToEndProjectsTest performs a complete end-to-end test of project operations
func TestEndToEndProjectsTest(t *testing.T) {
	_ = setupProjectsTest()
	defer teardownProjectsTest()

	projectsURL := getProjectsURL()
	client := createHTTPClient()

	// Generate unique test data
	randomSuffix := getRandomString()
	testCustomerName := fmt.Sprintf("Test Customer %s", randomSuffix)
	testProjectName := fmt.Sprintf("Test Project %s", randomSuffix)

	// Step 1: Create a project (POST)
	t.Log("Step 1: Creating a new project...")

	createProjectData := map[string]interface{}{
		"customer_name":       testCustomerName,
		"customer_address":    "123 Test St, Test City, TC 12345",
		"customer_phone":      "+1-555-0123",
		"customer_email":      fmt.Sprintf("test%s@example.com", strings.ToLower(randomSuffix)),
		"project_name":        testProjectName,
		"project_description": "Integration test project for E2E testing",
		"fence_type":          "privacy",
		"picket_type":         "cedar",
		"fence_distance":      100,
		"is_accepted":         true,
		"is_completed":        false,
	}

	projectJSON, err := json.Marshal(createProjectData)
	assertNoErr(t, err, "Failed to marshal project data")

	createReq, err := http.NewRequest("POST", projectsURL+"/api/v1/project", bytes.NewBuffer(projectJSON))
	assertNoErr(t, err, "Failed to create POST request")
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Accept", "application/json")

	createResp, err := client.Do(createReq)
	assertNoErr(t, err, "POST request failed")
	defer createResp.Body.Close()

	if createResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(createResp.Body)
		t.Fatalf("Expected status 201, got %d. Response: %s", createResp.StatusCode, string(body))
	}

	createBody, err := io.ReadAll(createResp.Body)
	assertNoErr(t, err, "Failed to read create response")

	var createResponse CreateProjectResponse
	err = json.Unmarshal(createBody, &createResponse)
	assertNoErr(t, err, "Failed to parse create response JSON")

	// Validate create response
	if !createResponse.Success {
		t.Errorf("Expected success=true, got %v", createResponse.Success)
	}
	if createResponse.ID == "" {
		t.Errorf("Expected non-empty project ID, got empty string")
	}
	if createResponse.Message != "Project created successfully" {
		t.Errorf("Expected message 'Project created successfully', got %s", createResponse.Message)
	}

	// Validate the ID is a valid UUID
	projectID := createResponse.ID
	_, err = uuid.Parse(projectID)
	assertNoErr(t, err, "Project ID is not a valid UUID")

	// Step 2: Get projects without filters (GET)
	t.Log("Step 2: Retrieving projects without filters...")

	getReq, err := http.NewRequest("GET", projectsURL+"/api/v1/project", nil)
	assertNoErr(t, err, "Failed to create GET request")
	getReq.Header.Set("Accept", "application/json")

	getResp, err := client.Do(getReq)
	assertNoErr(t, err, "GET request failed")
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(getResp.Body)
		t.Fatalf("Expected status 200, got %d. Response: %s", getResp.StatusCode, string(body))
	}

	getBody, err := io.ReadAll(getResp.Body)
	assertNoErr(t, err, "Failed to read get response")

	var getResponse GetProjectsResponse
	err = json.Unmarshal(getBody, &getResponse)
	assertNoErr(t, err, "Failed to parse get response JSON")

	// Validate get response
	if getResponse.Total <= 0 {
		t.Errorf("Expected total > 0, got %d", getResponse.Total)
	}
	if len(getResponse.Projects) == 0 {
		t.Errorf("Expected at least one project, got empty array")
	}

	// Find our created project in the list
	var foundProject *api.Project
	for _, project := range getResponse.Projects {
		if project.Id != nil && project.Id.String() == projectID {
			foundProject = &project
			break
		}
	}

	if foundProject == nil {
		t.Fatalf("Created project with ID %s not found in projects list", projectID)
	}

	// Validate project data
	if foundProject.CustomerName == nil || *foundProject.CustomerName != testCustomerName {
		t.Errorf("Expected customer_name %s, got %v", testCustomerName, foundProject.CustomerName)
	}
	if foundProject.ProjectName == nil || *foundProject.ProjectName != testProjectName {
		t.Errorf("Expected project_name %s, got %v", testProjectName, foundProject.ProjectName)
	}
	if foundProject.FenceType == nil || string(*foundProject.FenceType) != "privacy" {
		t.Errorf("Expected fence_type 'privacy', got %v", foundProject.FenceType)
	}
	if foundProject.FenceDistance == nil || *foundProject.FenceDistance != 100 {
		t.Errorf("Expected fence_distance 100, got %v", foundProject.FenceDistance)
	}

	// Step 3: Get projects with bid calculation (GET with include_bid=true)
	t.Log("Step 3: Retrieving projects with bid calculation...")

	getBidReq, err := http.NewRequest("GET", projectsURL+"/api/v1/project?include_bid=true", nil)
	assertNoErr(t, err, "Failed to create GET request with bid")
	getBidReq.Header.Set("Accept", "application/json")

	getBidResp, err := client.Do(getBidReq)
	assertNoErr(t, err, "GET request with bid failed")
	defer getBidResp.Body.Close()

	if getBidResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(getBidResp.Body)
		t.Fatalf("Expected status 200, got %d. Response: %s", getBidResp.StatusCode, string(body))
	}

	getBidBody, err := io.ReadAll(getBidResp.Body)
	assertNoErr(t, err, "Failed to read get bid response")

	var getBidResponse GetProjectsResponse
	err = json.Unmarshal(getBidBody, &getBidResponse)
	assertNoErr(t, err, "Failed to parse get bid response JSON")

	// Find our project again and check for bid data
	var foundProjectWithBid *api.Project
	for _, project := range getBidResponse.Projects {
		if project.Id != nil && project.Id.String() == projectID {
			foundProjectWithBid = &project
			break
		}
	}

	if foundProjectWithBid == nil {
		t.Fatalf("Created project with ID %s not found in projects list with bid", projectID)
	}

	// Validate bid data (it may or may not be present depending on the gRPC service)
	if foundProjectWithBid.Bid != nil {
		totalCost := float64(0)
		if foundProjectWithBid.Bid.TotalProjectCost != nil {
			totalCost = *foundProjectWithBid.Bid.TotalProjectCost
		}

		if totalCost <= 0 {
			t.Errorf("Expected total_project_cost > 0, got %.2f", totalCost)
		}

		if foundProjectWithBid.Bid.Materials != nil && foundProjectWithBid.Bid.Materials.TotalMaterials != nil {
			materialTotal := *foundProjectWithBid.Bid.Materials.TotalMaterials
			if materialTotal <= 0 {
				t.Errorf("Expected materials total > 0, got %.2f", materialTotal)
			}
		}
	}
}
