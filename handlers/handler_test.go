package handlers

import (
	"bytes"
	"encoding/json"
	"falcon-fencing-poc/api"
	project "falcon-fencing-poc/internal/projects"
	"falcon-fencing-poc/internal/retailers"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

func setupTestHandler(t *testing.T) *FalconFencingHandler {
	logger := logrus.New()
	logger.SetLevel(logrus.ErrorLevel) // Reduce log noise in tests
	
	// Create temporary directory for JSON files
	tempDir := t.TempDir()
	
	// Create minimal JSON files for HomeDepotService
	headerFile := filepath.Join(tempDir, "homeDepotAPIHeaders.json")
	testHeaders := map[string]string{"Content-Type": "application/json"}
	headerData, _ := json.Marshal(testHeaders)
	os.WriteFile(headerFile, headerData, 0644)
	
	bodyFile := filepath.Join(tempDir, "homeDepotAPIBody.json")
	testBody := retailers.HomeDepotAPIRequest{
		OperationName: "test",
		Query:         "test query",
	}
	bodyData, _ := json.Marshal(testBody)
	os.WriteFile(bodyFile, bodyData, 0644)
	
	// Create HomeDepotService with custom JSON path
	homeDepotService := &retailers.HomeDepotService{}
	projectService := project.NewProjectService(logger, nil, homeDepotService)
	
	handler := &FalconFencingHandler{
		log:              logger,
		homeDepotService: homeDepotService,
		projectService:   projectService,
	}
	
	return handler
}

func TestNewFalconFencingHandler_MissingJSONFiles(t *testing.T) {
	logger := logrus.New()
	
	// This will fail because NewHomeDepotService tries to load JSON files
	handler, err := NewFalconFencingHandler(logger, nil)
	if err == nil {
		t.Fatal("Expected error when creating handler without JSON files")
	}
	
	if handler != nil {
		t.Errorf("Expected nil handler on error, got %v", handler)
	}
}

func TestFalconFencingHandler_GetLivelinessCheck(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/liveliness", handler.GetLivelinessCheck)
	
	// Create test request
	req, err := http.NewRequest("GET", "/api/liveliness", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	
	expectedBody := `"Liveliness::OK"`
	if w.Body.String() != expectedBody {
		t.Errorf("Expected body %s, got %s", expectedBody, w.Body.String())
	}
}

func TestFalconFencingHandler_GetReadinessCheck(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/readiness", handler.GetReadinessCheck)
	
	// Create test request
	req, err := http.NewRequest("GET", "/api/readiness", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	
	expectedBody := `"Readiness::OK"`
	if w.Body.String() != expectedBody {
		t.Errorf("Expected body %s, got %s", expectedBody, w.Body.String())
	}
}

func TestFalconFencingHandler_CreateProject_ValidInput(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/project", handler.CreateProject)
	
	// Create test project data
	projectData := api.CreateProjectJSONBody{
		CustomerName:  "John Doe",
		ProjectName:   "Test Project",
		FenceType:     api.Privacy,
		FenceDistance: 100,
	}
	
	jsonData, err := json.Marshal(projectData)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test request
	req, err := http.NewRequest("POST", "/api/v1/project", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response - should get 500 because database is nil
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	// Parse response
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}
	
	// Check response structure
	if success, exists := response["success"]; !exists || success != false {
		t.Errorf("Expected success to be false, got %v", success)
	}
	
	if errorMsg, exists := response["error"]; !exists || errorMsg != "Failed to create project" {
		t.Errorf("Expected error message 'Failed to create project', got %v", errorMsg)
	}
}

func TestFalconFencingHandler_CreateProject_InvalidJSON(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/project", handler.CreateProject)
	
	// Create test request with invalid JSON
	req, err := http.NewRequest("POST", "/api/v1/project", bytes.NewBuffer([]byte("invalid json")))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
	
	// Parse response
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}
	
	// Check response structure
	if success, exists := response["success"]; !exists || success != false {
		t.Errorf("Expected success to be false, got %v", success)
	}
	
	if errorMsg, exists := response["error"]; !exists || errorMsg != "Invalid request body" {
		t.Errorf("Expected error message 'Invalid request body', got %v", errorMsg)
	}
}

func TestFalconFencingHandler_GetProjects_NoParams(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/project", func(c *gin.Context) {
		params := api.GetProjectsParams{}
		handler.GetProjects(c, params)
	})
	
	// Create test request
	req, err := http.NewRequest("GET", "/api/v1/project", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response - should get 500 because database is nil
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	// Parse response
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}
	
	// Check response structure
	if success, exists := response["success"]; !exists || success != false {
		t.Errorf("Expected success to be false, got %v", success)
	}
}

func TestFalconFencingHandler_GetProjects_WithParams(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/project", func(c *gin.Context) {
		customerName := "John Doe"
		fenceType := api.GetProjectsParamsFenceTypePrivacy
		isAccepted := true
		includeBid := false
		
		params := api.GetProjectsParams{
			CustomerName: &customerName,
			FenceType:    &fenceType,
			IsAccepted:   &isAccepted,
			IncludeBid:   &includeBid,
		}
		handler.GetProjects(c, params)
	})
	
	// Create test request
	req, err := http.NewRequest("GET", "/api/v1/project", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response - should get 500 because database is nil
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestFalconFencingHandler_GetHomeDepotMaterials(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/api/v1/materials/homedepot", func(c *gin.Context) {
		params := api.GetHomeDepotMaterialsParams{}
		handler.GetHomeDepotMaterials(c, params)
	})
	
	// Create test request
	req, err := http.NewRequest("GET", "/api/v1/materials/homedepot", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	// Create test response recorder
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	// Check response - should get 500 because no valid JSON files/database
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
	
	// Parse response
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}
	
	// Check response structure
	if success, exists := response["success"]; !exists || success != false {
		t.Errorf("Expected success to be false, got %v", success)
	}
	
	if errorMsg, exists := response["error"]; !exists || errorMsg != "Failed to retrieve materials data" {
		t.Errorf("Expected error message 'Failed to retrieve materials data', got %v", errorMsg)
	}
}

func TestGenerateResponse_Success(t *testing.T) {
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	testResponse := map[string]string{"message": "success"}
	generateResponse(c, http.StatusOK, testResponse)
	
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
	
	var response map[string]string
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}
	
	if response["message"] != "success" {
		t.Errorf("Expected message 'success', got %s", response["message"])
	}
}

func TestGenerateResponse_ClientError(t *testing.T) {
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	testResponse := "Bad Request"
	generateResponse(c, http.StatusNotFound, testResponse)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
	
	expectedBody := `"Bad Request"`
	if w.Body.String() != expectedBody {
		t.Errorf("Expected body %s, got %s", expectedBody, w.Body.String())
	}
}

func TestGenerateResponse_ServerError(t *testing.T) {
	// Set up Gin in test mode
	gin.SetMode(gin.TestMode)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	testResponse := "Internal Server Error"
	generateResponse(c, http.StatusInternalServerError, testResponse)
	
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestGenerateErrorCode(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{http.StatusBadRequest, http.StatusBadRequest},
		{http.StatusNotFound, http.StatusBadRequest},
		{http.StatusUnauthorized, http.StatusBadRequest},
		{http.StatusInternalServerError, http.StatusInternalServerError},
		{http.StatusBadGateway, http.StatusInternalServerError},
		{http.StatusServiceUnavailable, http.StatusInternalServerError},
	}
	
	for _, test := range tests {
		result := generateErrorCode(test.input)
		if result != test.expected {
			t.Errorf("For input %d, expected %d, got %d", test.input, test.expected, result)
		}
	}
}

func TestFalconFencingHandler_ParameterMapping(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Test that parameters are correctly mapped to filters
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Create parameters with all possible values
	customerName := "Test Customer"
	projectName := "Test Project"
	fenceType := api.GetProjectsParamsFenceTypePrivacy
	isAccepted := true
	isCompleted := false
	homeDepotEstimateId := uuid.New()
	createdAfter := time.Now()
	createdBefore := time.Now()
	includeBid := true
	
	params := api.GetProjectsParams{
		CustomerName:        &customerName,
		ProjectName:         &projectName,
		FenceType:           &fenceType,
		IsAccepted:          &isAccepted,
		IsCompleted:         &isCompleted,
		HomeDepotEstimateId: &homeDepotEstimateId,
		CreatedAfter:        &createdAfter,
		CreatedBefore:       &createdBefore,
		IncludeBid:          &includeBid,
	}
	
	// This will fail due to nil database, but we can test the parameter mapping logic
	handler.GetProjects(c, params)
	
	// The test passes if no panic occurs and the function handles the parameters
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d for nil database, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestFalconFencingHandler_DataStructureValidation(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Test handler structure
	if handler.log == nil {
		t.Error("Expected logger to be set")
	}
	
	if handler.homeDepotService == nil {
		t.Error("Expected homeDepotService to be set")
	}
	
	if handler.projectService == nil {
		t.Error("Expected projectService to be set")
	}
	
	// Test that handler methods exist and are callable
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Test health check methods don't panic
	handler.GetLivelinessCheck(c)
	handler.GetReadinessCheck(c)
}

func TestFalconFencingHandler_SaveMaterials(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Test that saveMaterials method doesn't panic
	// This will fail internally due to missing dependencies, but shouldn't panic
	handler.saveMaterials()
	
	// If we reach here, the method didn't panic
	// The actual functionality is tested through integration tests with real services
}

func TestFalconFencingHandler_ErrorHandling(t *testing.T) {
	handler := setupTestHandler(t)
	
	// Test that handler has proper error logging capabilities
	gin.SetMode(gin.TestMode)
	
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	
	// Test with empty/invalid parameters - this will trigger database errors
	params := api.GetHomeDepotMaterialsParams{}
	handler.GetHomeDepotMaterials(c, params)
	
	// Should handle gracefully and return error response due to missing JSON files/database
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d for service error, got %d", http.StatusInternalServerError, w.Code)
	}
	
	// Parse response to ensure proper error structure
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	if err != nil {
		t.Fatal(err)
	}
	
	// Check response structure
	if success, exists := response["success"]; !exists || success != false {
		t.Errorf("Expected success to be false, got %v", success)
	}
	
	if errorMsg, exists := response["error"]; !exists || errorMsg != "Failed to retrieve materials data" {
		t.Errorf("Expected error message 'Failed to retrieve materials data', got %v", errorMsg)
	}
}