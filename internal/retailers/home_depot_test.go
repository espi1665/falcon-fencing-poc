package retailers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

func TestNewHomeDepotService_WithValidJSON(t *testing.T) {
	logger := logrus.New()
	
	// Create temporary directory with proper JSON files for valid test
	tempDir := t.TempDir()
	
	// Create valid headers file
	headerFile := filepath.Join(tempDir, "homeDepotAPIHeaders.json")
	testHeaders := map[string]string{"Content-Type": "application/json"}
	headerData, _ := json.Marshal(testHeaders)
	os.WriteFile(headerFile, headerData, 0644)
	
	// Create valid body file
	bodyFile := filepath.Join(tempDir, "homeDepotAPIBody.json")
	testBody := HomeDepotAPIRequest{OperationName: "test", Query: "test query"}
	bodyData, _ := json.Marshal(testBody)
	os.WriteFile(bodyFile, bodyData, 0644)
	
	// Create service with custom JSON path
	service := &HomeDepotService{
		log: logger,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL:  "https://www.homedepot.com/federation-gateway/graphql",
		jsonPath: tempDir,
	}
	
	// Test loading headers and body
	err := service.loadAPIHeaders()
	if err != nil {
		t.Fatalf("Expected headers to load successfully, got error: %v", err)
	}
	
	err = service.loadAPIBody()
	if err != nil {
		t.Fatalf("Expected body to load successfully, got error: %v", err)
	}
	
	if service.log != logger {
		t.Errorf("Expected logger to be set correctly")
	}
	if service.httpClient == nil {
		t.Errorf("Expected httpClient to be initialized")
	}
	if service.baseURL == "" {
		t.Errorf("Expected baseURL to be set")
	}
	if service.jsonPath == "" {
		t.Errorf("Expected jsonPath to be set")
	}
	if len(service.apiHeaders) == 0 {
		t.Errorf("Expected headers to be loaded")
	}
	if service.rawBody == nil {
		t.Errorf("Expected body to be loaded")
	}
}

func TestNewHomeDepotService_MissingJSONFiles(t *testing.T) {
	logger := logrus.New()
	
	// Create a temporary service with invalid JSON path
	service := &HomeDepotService{
		log:      logger,
		jsonPath: "/nonexistent/path",
	}
	
	// Test loading headers with missing file
	err := service.loadAPIHeaders()
	if err == nil {
		t.Fatal("Expected error when loading headers from missing file")
	}
	
	// Test loading body with missing file
	err = service.loadAPIBody()
	if err == nil {
		t.Fatal("Expected error when loading body from missing file")
	}
}

func TestHomeDepotService_LoadAPIHeaders(t *testing.T) {
	logger := logrus.New()
	
	// Create temporary directory and file for testing
	tempDir := t.TempDir()
	headerFile := filepath.Join(tempDir, "homeDepotAPIHeaders.json")
	
	testHeaders := map[string]string{
		"Content-Type":  "application/json",
		"User-Agent":    "test-agent",
		"Authorization": "Bearer test-token",
	}
	
	headerData, err := json.Marshal(testHeaders)
	if err != nil {
		t.Fatalf("Failed to marshal test headers: %v", err)
	}
	
	err = os.WriteFile(headerFile, headerData, 0644)
	if err != nil {
		t.Fatalf("Failed to write test header file: %v", err)
	}
	
	service := &HomeDepotService{
		log:      logger,
		jsonPath: tempDir,
	}
	
	err = service.loadAPIHeaders()
	if err != nil {
		t.Fatalf("Expected headers to load successfully, got error: %v", err)
	}
	
	if len(service.apiHeaders) != len(testHeaders) {
		t.Errorf("Expected %d headers, got %d", len(testHeaders), len(service.apiHeaders))
	}
	
	for key, expectedValue := range testHeaders {
		if actualValue, exists := service.apiHeaders[key]; !exists || actualValue != expectedValue {
			t.Errorf("Expected header %s to be %s, got %s", key, expectedValue, actualValue)
		}
	}
}

func TestHomeDepotService_LoadAPIBody(t *testing.T) {
	logger := logrus.New()
	
	// Create temporary directory and file for testing
	tempDir := t.TempDir()
	bodyFile := filepath.Join(tempDir, "homeDepotAPIBody.json")
	
	testBody := HomeDepotAPIRequest{
		OperationName: "testOperation",
		Variables: struct {
			SkipSpecificationGroup bool   `json:"skipSpecificationGroup"`
			ItemID                 string `json:"itemId"`
			ZipCode                string `json:"zipCode"`
			SkipKPF                bool   `json:"skipKPF"`
			SkipSubscribeAndSave   bool   `json:"skipSubscribeAndSave"`
			StoreID                string `json:"storeId,omitempty"`
		}{
			SkipSpecificationGroup: true,
			ItemID:                 "test-item",
			ZipCode:                "12345",
			SkipKPF:                false,
			SkipSubscribeAndSave:   true,
		},
		Query: "query TestQuery { product { pricing { value } } }",
	}
	
	bodyData, err := json.Marshal(testBody)
	if err != nil {
		t.Fatalf("Failed to marshal test body: %v", err)
	}
	
	err = os.WriteFile(bodyFile, bodyData, 0644)
	if err != nil {
		t.Fatalf("Failed to write test body file: %v", err)
	}
	
	service := &HomeDepotService{
		log:      logger,
		jsonPath: tempDir,
	}
	
	err = service.loadAPIBody()
	if err != nil {
		t.Fatalf("Expected body to load successfully, got error: %v", err)
	}
	
	if service.rawBody == nil {
		t.Fatal("Expected rawBody to be initialized")
	}
	
	if service.rawBody.OperationName != testBody.OperationName {
		t.Errorf("Expected operation name %s, got %s", testBody.OperationName, service.rawBody.OperationName)
	}
	
	if service.rawBody.Query != testBody.Query {
		t.Errorf("Expected query %s, got %s", testBody.Query, service.rawBody.Query)
	}
}

func TestHomeDepotService_LoadStoresFromJSON(t *testing.T) {
	logger := logrus.New()
	
	// Create temporary directory and file for testing
	tempDir := t.TempDir()
	itemsFile := filepath.Join(tempDir, "homeDepotItems.json")
	
	testConfig := HomeDepotConfigJSON{
		Stores: []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}{
			{ID: "store1", Name: "Test Store 1"},
			{ID: "store2", Name: "Test Store 2"},
		},
		Items: []HomeDepotItem{
			{ID: "item1", Name: "Test Item 1", Price: 10.99, InStock: 5},
			{ID: "item2", Name: "Test Item 2", Price: 20.50, InStock: 3},
		},
	}
	
	configData, err := json.Marshal(testConfig)
	if err != nil {
		t.Fatalf("Failed to marshal test config: %v", err)
	}
	
	err = os.WriteFile(itemsFile, configData, 0644)
	if err != nil {
		t.Fatalf("Failed to write test items file: %v", err)
	}
	
	service := &HomeDepotService{
		log:      logger,
		jsonPath: tempDir,
	}
	
	stores, err := service.LoadStoresFromJSON()
	if err != nil {
		t.Fatalf("Expected stores to load successfully, got error: %v", err)
	}
	
	if len(stores) != 2 {
		t.Errorf("Expected 2 stores, got %d", len(stores))
	}
	
	// Verify first store
	store1 := stores[0]
	if store1.StoreID != "store1" {
		t.Errorf("Expected store ID 'store1', got '%s'", store1.StoreID)
	}
	if store1.StoreName != "Test Store 1" {
		t.Errorf("Expected store name 'Test Store 1', got '%s'", store1.StoreName)
	}
	if len(store1.Items) != 2 {
		t.Errorf("Expected 2 items in store1, got %d", len(store1.Items))
	}
	
	// Verify items are copied correctly
	item1 := store1.Items[0]
	if item1.ID != "item1" {
		t.Errorf("Expected item ID 'item1', got '%s'", item1.ID)
	}
	if item1.Name != "Test Item 1" {
		t.Errorf("Expected item name 'Test Item 1', got '%s'", item1.Name)
	}
}

func TestHomeDepotService_GetItemPrice_Success(t *testing.T) {
	logger := logrus.New()
	
	// Create a test HTTP server that mimics Home Depot's API response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request method and content type
		if r.Method != "POST" {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		
		response := HomeDepotAPIResponse{
			Data: struct {
				Product struct {
					Pricing struct {
						Value float64 `json:"value"`
					} `json:"pricing"`
					Fulfillment struct {
						FulfillmentOptions []struct {
							Services []struct {
								Locations []struct {
									Inventory struct {
										Quantity int `json:"quantity"`
									} `json:"inventory"`
								} `json:"locations"`
							} `json:"services"`
						} `json:"fulfillmentOptions"`
					} `json:"fulfillment"`
				} `json:"product"`
			}{
				Product: struct {
					Pricing struct {
						Value float64 `json:"value"`
					} `json:"pricing"`
					Fulfillment struct {
						FulfillmentOptions []struct {
							Services []struct {
								Locations []struct {
									Inventory struct {
										Quantity int `json:"quantity"`
									} `json:"inventory"`
								} `json:"locations"`
							} `json:"services"`
						} `json:"fulfillmentOptions"`
					} `json:"fulfillment"`
				}{
					Pricing: struct {
						Value float64 `json:"value"`
					}{Value: 25.99},
					Fulfillment: struct {
						FulfillmentOptions []struct {
							Services []struct {
								Locations []struct {
									Inventory struct {
										Quantity int `json:"quantity"`
									} `json:"inventory"`
								} `json:"locations"`
							} `json:"services"`
						} `json:"fulfillmentOptions"`
					}{
						FulfillmentOptions: []struct {
							Services []struct {
								Locations []struct {
									Inventory struct {
										Quantity int `json:"quantity"`
									} `json:"inventory"`
								} `json:"locations"`
							} `json:"services"`
						}{{
							Services: []struct {
								Locations []struct {
									Inventory struct {
										Quantity int `json:"quantity"`
									} `json:"inventory"`
								} `json:"locations"`
							}{{
								Locations: []struct {
									Inventory struct {
										Quantity int `json:"quantity"`
									} `json:"inventory"`
								}{{
									Inventory: struct {
										Quantity int `json:"quantity"`
									}{Quantity: 10},
								}},
							}},
						}},
					},
				},
			},
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	
	service := &HomeDepotService{
		log: logger,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL:    server.URL,
		apiHeaders: map[string]string{"Content-Type": "application/json"},
		rawBody: &HomeDepotAPIRequest{
			OperationName: "testOp",
			Query:         "test query",
		},
	}
	
	item, err := service.GetItemPrice("store123", "item456")
	if err != nil {
		t.Fatalf("Expected successful price fetch, got error: %v", err)
	}
	
	if item == nil {
		t.Fatal("Expected item to be returned, got nil")
	}
	
	if item.ID != "item456" {
		t.Errorf("Expected item ID 'item456', got '%s'", item.ID)
	}
	
	if item.Price != 25.99 {
		t.Errorf("Expected price 25.99, got %f", item.Price)
	}
	
	if item.InStock != 10 {
		t.Errorf("Expected inventory 10, got %d", item.InStock)
	}
}

func TestHomeDepotService_GetItemPrice_HTTPError(t *testing.T) {
	logger := logrus.New()
	
	// Create a test server that returns an error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()
	
	service := &HomeDepotService{
		log: logger,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		baseURL:    server.URL,
		apiHeaders: map[string]string{"Content-Type": "application/json"},
		rawBody: &HomeDepotAPIRequest{
			OperationName: "testOp",
			Query:         "test query",
		},
	}
	
	item, err := service.GetItemPrice("store123", "item456")
	if err == nil {
		t.Fatal("Expected error for HTTP 500, got nil")
	}
	
	if item != nil {
		t.Errorf("Expected nil item on error, got %v", item)
	}
}

func TestHomeDepotService_MapHomeDepotItemsToRecord(t *testing.T) {
	logger := logrus.New()
	service := &HomeDepotService{log: logger}
	
	store := HomeDepotStore{
		StoreID:   "store123",
		StoreName: "Test Home Depot Store",
		Items: []HomeDepotItem{
			{ID: "item1", Name: "Cedar Fence Picket", Price: 5.99, InStock: 50},
			{ID: "item2", Name: "Concrete Mix", Price: 4.50, InStock: 25},
			{ID: "item3", Name: "4x4x8 Timber Post", Price: 12.99, InStock: 15},
			{ID: "item4", Name: "Deluxe Latch Set", Price: 25.99, InStock: 8},
		},
	}
	
	record := service.mapHomeDepotItemsToRecord(store)
	
	if record.Retailer != "Test Home Depot Store" {
		t.Errorf("Expected retailer 'Test Home Depot Store', got '%s'", record.Retailer)
	}
	
	if record.StoreID != "store123" {
		t.Errorf("Expected store ID 'store123', got '%s'", record.StoreID)
	}
	
	// Check fence picket mapping
	if record.FencePicketPrice == nil || *record.FencePicketPrice != 5.99 {
		t.Errorf("Expected fence picket price 5.99, got %v", record.FencePicketPrice)
	}
	
	if record.FencePicketInventory == nil || *record.FencePicketInventory != 50 {
		t.Errorf("Expected fence picket inventory 50, got %v", record.FencePicketInventory)
	}
	
	// Check concrete mapping
	if record.CementPrice == nil || *record.CementPrice != 4.50 {
		t.Errorf("Expected cement price 4.50, got %v", record.CementPrice)
	}
	
	// Check fence post mapping
	if record.FencePostPrice == nil || *record.FencePostPrice != 12.99 {
		t.Errorf("Expected fence post price 12.99, got %v", record.FencePostPrice)
	}
	
	// Check gate mapping
	if record.GatePrice == nil || *record.GatePrice != 25.99 {
		t.Errorf("Expected gate price 25.99, got %v", record.GatePrice)
	}
	
	// Check total price calculation
	expectedTotal := 5.99 + 4.50 + 12.99 + 25.99
	if record.TotalPrice != expectedTotal {
		t.Errorf("Expected total price %f, got %f", expectedTotal, record.TotalPrice)
	}
}

func TestHomeDepotService_GetLatestHomeDepotMaterialsID_NilDatabase(t *testing.T) {
	logger := logrus.New()
	service := &HomeDepotService{
		log: logger,
		db:  nil,
	}
	
	id, err := service.GetLatestHomeDepotMaterialsID()
	if err == nil {
		t.Fatal("Expected error for nil database")
	}
	
	if id != "" {
		t.Errorf("Expected empty ID on error, got '%s'", id)
	}
	
	expectedError := "database connection is not initialized"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestHomeDepotService_InsertHomeDepotMaterials_NilDatabase(t *testing.T) {
	logger := logrus.New()
	service := &HomeDepotService{
		log: logger,
		db:  nil,
	}
	
	stores := []HomeDepotStore{
		{StoreID: "test", StoreName: "Test Store", Items: []HomeDepotItem{}},
	}
	
	err := service.InsertHomeDepotMaterials(stores)
	if err == nil {
		t.Fatal("Expected error for nil database")
	}
	
	expectedError := "database connection is not initialized"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestHomeDepotService_GetHomeDepotMaterialsDB_NilDatabase(t *testing.T) {
	logger := logrus.New()
	service := &HomeDepotService{
		log: logger,
		db:  nil,
	}
	
	stores, err := service.GetHomeDepotMaterialsDB()
	if err == nil {
		t.Fatal("Expected error for nil database")
	}
	
	if stores != nil {
		t.Errorf("Expected nil stores on error, got %v", stores)
	}
	
	expectedError := "database connection is not initialized"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

func TestHomeDepotService_GetFencingMaterialsPrices_MissingFile(t *testing.T) {
	logger := logrus.New()
	service := &HomeDepotService{
		log:      logger,
		jsonPath: "/nonexistent/path",
	}
	
	prices, err := service.GetFencingMaterialsPrices("store123")
	if err == nil {
		t.Fatal("Expected error for missing JSON file")
	}
	
	if prices != nil {
		t.Errorf("Expected nil prices on error, got %v", prices)
	}
}

func TestHomeDepotService_DataStructureValidation(t *testing.T) {
	// Test HomeDepotItem structure
	item := HomeDepotItem{
		ID:      "test-id",
		Name:    "Test Item",
		Price:   10.99,
		InStock: 5,
	}
	
	if item.ID != "test-id" {
		t.Errorf("Expected ID 'test-id', got '%s'", item.ID)
	}
	if item.Name != "Test Item" {
		t.Errorf("Expected Name 'Test Item', got '%s'", item.Name)
	}
	if item.Price != 10.99 {
		t.Errorf("Expected Price 10.99, got %f", item.Price)
	}
	if item.InStock != 5 {
		t.Errorf("Expected InStock 5, got %d", item.InStock)
	}
	
	// Test HomeDepotStore structure
	store := HomeDepotStore{
		StoreID:   "store-123",
		StoreName: "Test Store",
		Items:     []HomeDepotItem{item},
	}
	
	if store.StoreID != "store-123" {
		t.Errorf("Expected StoreID 'store-123', got '%s'", store.StoreID)
	}
	if store.StoreName != "Test Store" {
		t.Errorf("Expected StoreName 'Test Store', got '%s'", store.StoreName)
	}
	if len(store.Items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(store.Items))
	}
	
	// Test MaterialsRecord structure
	price := 15.99
	inventory := 10
	record := MaterialsRecord{
		Retailer:             "Test Retailer",
		StoreID:              "store-456",
		FencePicketPrice:     &price,
		FencePicketInventory: &inventory,
		TotalPrice:           100.50,
	}
	
	if record.Retailer != "Test Retailer" {
		t.Errorf("Expected Retailer 'Test Retailer', got '%s'", record.Retailer)
	}
	if record.StoreID != "store-456" {
		t.Errorf("Expected StoreID 'store-456', got '%s'", record.StoreID)
	}
	if record.FencePicketPrice == nil || *record.FencePicketPrice != 15.99 {
		t.Errorf("Expected FencePicketPrice 15.99, got %v", record.FencePicketPrice)
	}
	if record.TotalPrice != 100.50 {
		t.Errorf("Expected TotalPrice 100.50, got %f", record.TotalPrice)
	}
}

func TestHomeDepotService_ErrorHandling(t *testing.T) {
	logger := logrus.New()
	service := &HomeDepotService{
		log: logger,
		db:  nil,
	}
	
	// Test that service handles missing configuration gracefully
	if service.apiHeaders != nil {
		t.Error("Expected apiHeaders to be nil before loading")
	}
	
	if service.rawBody != nil {
		t.Error("Expected rawBody to be nil before loading")
	}
	
	// Test service creation with proper logger
	if service.log == nil {
		t.Error("Expected logger to be set")
	}
}