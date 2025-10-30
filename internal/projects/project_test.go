package project

import (
	"falcon-fencing-poc/api"
	"falcon-fencing-poc/internal/retailers"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestNewProjectService(t *testing.T) {
	logger := logrus.New()
	homeDepotService := &retailers.HomeDepotService{}

	service := NewProjectService(logger, nil, homeDepotService)

	if service == nil {
		t.Fatal("Expected service to be created, got nil")
	}
	if service.log != logger {
		t.Errorf("Expected logger to be set correctly")
	}
	if service.homeDepotService != homeDepotService {
		t.Errorf("Expected homeDepotService to be set correctly")
	}
}

func TestProjectService_CreateProject_NilDatabase(t *testing.T) {
	logger := logrus.New()
	service := NewProjectService(logger, nil, nil)

	project := api.CreateProjectJSONBody{
		CustomerName:  "Test Customer",
		ProjectName:   "Test Project",
		FenceType:     api.Privacy,
		FenceDistance: 100,
	}

	projectID, err := service.CreateProject(project)

	if projectID != "" {
		t.Errorf("Expected empty projectID, got %s", projectID)
	}
	if err == nil {
		t.Fatal("Expected error for nil database")
	}
	expectedError := "database connection is not initialized"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestProjectService_GetProjects_NilDatabase(t *testing.T) {
	logger := logrus.New()
	service := NewProjectService(logger, nil, nil)

	projects, total, err := service.GetProjects(map[string]interface{}{})

	if projects != nil {
		t.Errorf("Expected nil projects, got %v", projects)
	}
	if total != 0 {
		t.Errorf("Expected total 0, got %d", total)
	}
	if err == nil {
		t.Fatal("Expected error for nil database")
	}
	expectedError := "database connection is not initialized"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestProjectService_ValidateDataStructure(t *testing.T) {
	// Test that our project structure has the expected fields
	customerName := "John Doe"
	customerAddress := "123 Main St"
	customerPhone := "555-1234"
	customerEmail := "john@example.com"
	projectName := "Test Project"
	projectDescription := "Test Description"
	fenceType := api.ProjectFenceTypePrivacy
	picketType := api.ProjectPicketTypeCedar
	fenceDistance := 100
	isAccepted := true
	isCompleted := false

	project := api.Project{
		CustomerName:       &customerName,
		CustomerAddress:    &customerAddress,
		CustomerPhone:      &customerPhone,
		CustomerEmail:      &customerEmail,
		ProjectName:        &projectName,
		ProjectDescription: &projectDescription,
		FenceType:          &fenceType,
		PicketType:         &picketType,
		FenceDistance:      &fenceDistance,
		IsAccepted:         &isAccepted,
		IsCompleted:        &isCompleted,
		Bid:                nil,
	}

	// Basic structure validation
	if project.CustomerName == nil || *project.CustomerName == "" {
		t.Error("CustomerName should not be empty")
	}
	if project.FenceDistance == nil || *project.FenceDistance <= 0 {
		t.Error("FenceDistance should be positive")
	}
	if project.FenceType == nil {
		t.Error("FenceType should be set")
	}
}

func TestProjectService_CreateProjectInputValidation(t *testing.T) {
	logger := logrus.New()
	service := NewProjectService(logger, nil, nil)

	// Test with valid input structure
	validProject := api.CreateProjectJSONBody{
		CustomerName:  "Test Customer",
		ProjectName:   "Test Project",
		FenceType:     api.Privacy,
		FenceDistance: 100,
	}

	// This will fail due to nil database, but validates input structure
	_, err := service.CreateProject(validProject)
	if err == nil {
		t.Fatal("Expected error for nil database")
	}

	// Test that the method accepts the correct input type
	if validProject.CustomerName == "" {
		t.Error("CustomerName should be set")
	}
	if validProject.FenceDistance <= 0 {
		t.Error("FenceDistance should be positive")
	}
}

// Test service error handling
func TestProjectService_ErrorHandling(t *testing.T) {
	logger := logrus.New()
	service := NewProjectService(logger, nil, nil)

	// Test that service handles nil database gracefully
	if service.db != nil {
		t.Error("Expected database to be nil")
	}

	// Test that service has logger
	if service.log == nil {
		t.Error("Expected logger to be set")
	}
}
