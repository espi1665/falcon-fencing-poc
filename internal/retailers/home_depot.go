package retailers

import (
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
	"github.com/sirupsen/logrus"
)

// HomeDepotConfigJSON represents the new JSON structure with shared items
type HomeDepotConfigJSON struct {
	Stores []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"stores"`
	Items []HomeDepotItem `json:"items"`
}

// HomeDepotItem represents an individual item to fetch pricing for
type HomeDepotItem struct {
	ID      string  `json:"id"`
	Name    string  `json:"name,omitempty"`
	Price   float64 `json:"price"`
	InStock int     `json:"inStock"`
}

// HomeDepotStore represents a store with its items
type HomeDepotStore struct {
	StoreID   string          `json:"storeId"`
	StoreName string          `json:"name"`
	Items     []HomeDepotItem `json:"items"`
}

// HomeDepotAPIRequest represents the GraphQL request body (loaded from JSON)
type HomeDepotAPIRequest struct {
	OperationName string `json:"operationName"`
	Variables     struct {
		SkipSpecificationGroup bool   `json:"skipSpecificationGroup"`
		ItemID                 string `json:"itemId"`
		ZipCode                string `json:"zipCode"`
		SkipKPF                bool   `json:"skipKPF"`
		SkipSubscribeAndSave   bool   `json:"skipSubscribeAndSave"`
		StoreID                string `json:"storeId,omitempty"`
	} `json:"variables"`
	Query string `json:"query"`
}

// HomeDepotAPIResponse represents the GraphQL response
type HomeDepotAPIResponse struct {
	Data struct {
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
	} `json:"data"`
}

type HomeDepotService struct {
	log        *logrus.Logger
	httpClient *http.Client
	apiHeaders map[string]string
	baseURL    string
	jsonPath   string
	rawBody    *HomeDepotAPIRequest
	db         *sql.DB
}

func NewHomeDepotService(log *logrus.Logger, db *sql.DB) (*HomeDepotService, error) {
	service := &HomeDepotService{
		log: log,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL:  "https://www.homedepot.com/federation-gateway/graphql",
		jsonPath: "internal/retailers/json", // Default path to JSON files
		db:       db,
	}

	// Load API headers from JSON file
	if err := service.loadAPIHeaders(); err != nil {
		return nil, fmt.Errorf("failed to load API headers: %w", err)
	}

	// Load API body template from JSON file
	if err := service.loadAPIBody(); err != nil {
		return nil, fmt.Errorf("failed to load API body: %w", err)
	}

	return service, nil
}

// loadAPIHeaders loads the headers from homeDepotAPIHeaders.json
func (h *HomeDepotService) loadAPIHeaders() error {
	headerFile := filepath.Join(h.jsonPath, "homeDepotAPIHeaders.json")
	data, err := os.ReadFile(headerFile)
	if err != nil {
		return fmt.Errorf("failed to read headers file %s: %w", headerFile, err)
	}

	h.apiHeaders = make(map[string]string)
	if err := json.Unmarshal(data, &h.apiHeaders); err != nil {
		return fmt.Errorf("failed to unmarshal headers: %w", err)
	}

	return nil
}

// loadAPIBody loads the request body template from homeDepotAPIBody.json
func (h *HomeDepotService) loadAPIBody() error {
	bodyFile := filepath.Join(h.jsonPath, "homeDepotAPIBody.json")
	data, err := os.ReadFile(bodyFile)
	if err != nil {
		return fmt.Errorf("failed to read body file %s: %w", bodyFile, err)
	}

	h.rawBody = &HomeDepotAPIRequest{}
	if err := json.Unmarshal(data, h.rawBody); err != nil {
		return fmt.Errorf("failed to unmarshal body: %w", err)
	}

	return nil
}

// LoadStoresFromJSON loads the stores and shared items configuration from homeDepotItems.json
func (h *HomeDepotService) LoadStoresFromJSON() ([]HomeDepotStore, error) {
	itemsFile := filepath.Join(h.jsonPath, "homeDepotItems.json")
	data, err := os.ReadFile(itemsFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read items file %s: %w", itemsFile, err)
	}

	var config HomeDepotConfigJSON
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal items: %w", err)
	}

	// Create stores with shared items
	var stores []HomeDepotStore
	for _, storeConfig := range config.Stores {
		// Create a copy of items for each store (they start with zero prices)
		storeItems := make([]HomeDepotItem, len(config.Items))
		copy(storeItems, config.Items)

		store := HomeDepotStore{
			StoreID:   storeConfig.ID,
			StoreName: storeConfig.Name,
			Items:     storeItems,
		}
		stores = append(stores, store)
	}

	return stores, nil
}

// GetItemPrice fetches the price for a single item from Home Depot
func (h *HomeDepotService) GetItemPrice(storeID, itemID string) (*HomeDepotItem, error) {
	// Create a copy of the raw body template
	requestBody := *h.rawBody

	// Update the variables with the specific storeID and itemID
	requestBody.Variables.StoreID = storeID
	requestBody.Variables.ItemID = itemID

	// Marshal request body
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		h.log.WithError(err).Error("Failed to marshal request body")
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	url := fmt.Sprintf("%s?opname=%s", h.baseURL, requestBody.OperationName)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		h.log.WithError(err).Error("Failed to create HTTP request")
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers from JSON configuration
	for key, value := range h.apiHeaders {
		req.Header.Set(key, value)
	}

	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.log.WithError(err).Error("HTTP request failed")
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	// Handle gzip compressed responses
	var reader io.ReadCloser
	switch resp.Header.Get("Content-Encoding") {
	case "gzip":
		reader, err = gzip.NewReader(resp.Body)
		if err != nil {
			h.log.WithError(err).Error("Failed to create gzip reader")
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer reader.Close()
	default:
		reader = resp.Body
	}

	// Read response body
	body, err := io.ReadAll(reader)
	if err != nil {
		h.log.WithError(err).Error("Failed to read response body")
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		h.log.WithFields(logrus.Fields{
			"statusCode": resp.StatusCode,
			"body":       string(body),
		}).Error("Home Depot API returned non-200 status")
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var apiResponse HomeDepotAPIResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		h.log.WithError(err).Error("Failed to unmarshal response")
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Extract price and inventory
	item := &HomeDepotItem{
		ID:    itemID,
		Price: apiResponse.Data.Product.Pricing.Value,
	}

	// Extract inventory if available
	if len(apiResponse.Data.Product.Fulfillment.FulfillmentOptions) > 0 &&
		len(apiResponse.Data.Product.Fulfillment.FulfillmentOptions[0].Services) > 0 &&
		len(apiResponse.Data.Product.Fulfillment.FulfillmentOptions[0].Services[0].Locations) > 0 {
		item.InStock = apiResponse.Data.Product.Fulfillment.FulfillmentOptions[0].Services[0].Locations[0].Inventory.Quantity
	}

	return item, nil
}

// GetFencingMaterialsPrices fetches prices for common fencing materials using JSON configuration
func (h *HomeDepotService) GetFencingMaterialsPrices(storeID string) (map[string]float64, error) {
	// Load stores and items from JSON file
	stores, err := h.LoadStoresFromJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to load stores from JSON: %w", err)
	}

	// Find the store with the matching storeID
	var targetStore *HomeDepotStore
	for _, store := range stores {
		if store.StoreID == storeID {
			targetStore = &store
			break
		}
	}

	if targetStore == nil {
		// If exact store not found, use the first store as fallback
		if len(stores) > 0 {
			targetStore = &stores[0]
			h.log.WithFields(logrus.Fields{
				"requestedStoreId": storeID,
				"fallbackStoreId":  targetStore.StoreID,
			}).Warn("Requested store not found, using fallback store")
		} else {
			return nil, fmt.Errorf("no stores found in JSON configuration")
		}
	}

	prices := make(map[string]float64)

	// Fetch prices for all items in the store from JSON configuration
	for _, item := range targetStore.Items {
		_, err := h.GetItemPrice(targetStore.StoreID, item.ID)
		if err != nil {
			h.log.WithError(err).WithFields(logrus.Fields{
				"material": item.Name,
				"itemId":   item.ID,
				"storeId":  targetStore.StoreID,
			}).Error("Failed to fetch material price from JSON config")
			continue
		}
	}

	return prices, nil
}

// GetHomeDepotMaterials checks database first for recent data, then falls back to API calls
// It loads items from JSON and updates their prices for all stores, like the original JS code
func (h *HomeDepotService) GetHomeDepotMaterials() ([]HomeDepotStore, error) {
	// Load all stores and shared items from JSON file (equivalent to require("./json/homeDepotItems.json"))
	stores, err := h.LoadStoresFromJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to load stores from JSON: %w", err)
	}

	for storeIdx := range stores {
		store := &stores[storeIdx]

		// Process each item in the store
		for itemIdx := range store.Items {
			item := &store.Items[itemIdx]

			// Add delay to avoid rate limiting (like in JS, but more conservative)
			if itemIdx > 0 {
				time.Sleep(500 * time.Millisecond)
			}

			// Fetch the price for this item (equivalent to the fetch call in JS)
			updatedItem, err := h.GetItemPrice(store.StoreID, item.ID)
			if err != nil {
				h.log.WithError(err).WithFields(logrus.Fields{
					"storeId":  store.StoreID,
					"itemId":   item.ID,
					"itemName": item.Name,
				}).Error("Failed to fetch item price")

				// Continue with next item instead of failing completely
				continue
			}

			// Update the item with the fetched price and inventory
			// (equivalent to home_depot_items[counter].items[i].price = result.data.product.pricing.value)
			item.Price = updatedItem.Price
			item.InStock = updatedItem.InStock
		}
	}

	return stores, nil
}

// MaterialsRecord represents a database record for the materials table
type MaterialsRecord struct {
	Retailer             string
	StoreID              string
	FencePicketPrice     *float64
	FencePicketInventory *int
	CementPrice          *float64
	CementInventory      *int
	FencePostPrice       *float64
	FencePostInventory   *int
	NailsPrice           *float64
	NailsInventory       *int
	GatePrice            *float64
	GateInventory        *int
	HingesPrice          *float64
	HingesInventory      *int
	LatchPrice           *float64
	LatchInventory       *int
	TotalPrice           float64
}

// mapHomeDepotItemsToRecord converts HomeDepot items to a materials database record
func (h *HomeDepotService) mapHomeDepotItemsToRecord(store HomeDepotStore) MaterialsRecord {
	record := MaterialsRecord{
		Retailer: store.StoreName,
		StoreID:  store.StoreID,
	}

	var totalPrice float64

	for _, item := range store.Items {
		itemName := strings.ToLower(item.Name)

		// Map items to database fields based on their names
		switch {
		case strings.Contains(itemName, "cedar fence picket") || strings.Contains(itemName, "pine fence picket"):
			record.FencePicketPrice = &item.Price
			record.FencePicketInventory = &item.InStock
			totalPrice += item.Price

		case strings.Contains(itemName, "concrete mix"):
			record.CementPrice = &item.Price
			record.CementInventory = &item.InStock
			totalPrice += item.Price

		case strings.Contains(itemName, "4x4x8") && strings.Contains(itemName, "timber"):
			record.FencePostPrice = &item.Price
			record.FencePostInventory = &item.InStock
			totalPrice += item.Price

		case strings.Contains(itemName, "2x4x8") && strings.Contains(itemName, "lumber"):
			// For now, map lumber to nails - you may want to adjust this mapping
			record.NailsPrice = &item.Price
			record.NailsInventory = &item.InStock
			totalPrice += item.Price

		case strings.Contains(itemName, "gate set") || strings.Contains(itemName, "deluxe latch"):
			record.GatePrice = &item.Price
			record.GateInventory = &item.InStock
			totalPrice += item.Price

		case strings.Contains(itemName, "latch"):
			record.LatchPrice = &item.Price
			record.LatchInventory = &item.InStock
			totalPrice += item.Price
		}
	}

	record.TotalPrice = totalPrice
	return record
}

// InsertHomeDepotMaterials inserts Home Depot materials data into AlloyDB for each store
func (h *HomeDepotService) InsertHomeDepotMaterials(stores []HomeDepotStore) error {
	if h.db == nil {
		return fmt.Errorf("database connection is not initialized")
	}

	// Prepare the insert statement
	insertSQL := `
		INSERT INTO materials (
			retailer,
			fence_picket_price, fence_picket_inventory,
			cement_price, cement_price_inventory,
			fence_post_price, fence_post_inventory,
			nails_price, nails_inventory,
			gate_price, gate_inventory,
			hinges_price, hinges_inventory,
			latch_price, latch_inventory,
			total_price
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id`

	stmt, err := h.db.Prepare(insertSQL)
	if err != nil {
		h.log.WithError(err).Error("Failed to prepare materials insert statement")
		return fmt.Errorf("failed to prepare insert statement: %w", err)
	}
	defer stmt.Close()

	// Insert data for each store
	for _, store := range stores {
		record := h.mapHomeDepotItemsToRecord(store)

		var materialID string
		err := stmt.QueryRow(
			record.Retailer,
			record.FencePicketPrice, record.FencePicketInventory,
			record.CementPrice, record.CementInventory,
			record.FencePostPrice, record.FencePostInventory,
			record.NailsPrice, record.NailsInventory,
			record.GatePrice, record.GateInventory,
			record.HingesPrice, record.HingesInventory,
			record.LatchPrice, record.LatchInventory,
			record.TotalPrice,
		).Scan(&materialID)

		if err != nil {
			h.log.WithError(err).WithFields(logrus.Fields{
				"storeId":  store.StoreID,
				"retailer": record.Retailer,
			}).Error("Failed to insert materials record")
			return fmt.Errorf("failed to insert materials for store %s: %w", store.StoreID, err)
		}
	}

	return nil
}

// GetHomeDepotMaterialsDB retrieves Home Depot materials data from the database for the last 24 hours
func (h *HomeDepotService) GetHomeDepotMaterialsDB() ([]HomeDepotStore, error) {

	if h.db == nil {
		return nil, fmt.Errorf("database connection is not initialized")
	}

	// Query to get materials from the last 24 hours for Home Depot stores
	selectSQL := `
		SELECT 
			id, retailer,
			fence_picket_price, fence_picket_inventory,
			cement_price, cement_price_inventory,
			fence_post_price, fence_post_inventory,
			nails_price, nails_inventory,
			gate_price, gate_inventory,
			hinges_price, hinges_inventory,
			latch_price, latch_inventory,
			total_price, created_at
		FROM materials 
		WHERE retailer IN ('Rogers Home Depot', 'Fayetteville Home Depot')
		AND created_at >= NOW() - INTERVAL '24 hours'
		ORDER BY retailer, created_at DESC`

	rows, err := h.db.Query(selectSQL)
	if err != nil {
		h.log.WithError(err).Error("Failed to query materials from database")
		return nil, fmt.Errorf("failed to query materials: %w", err)
	}
	defer rows.Close()

	var materials []MaterialsRecord
	for rows.Next() {
		var record MaterialsRecord
		var id string
		var createdAt time.Time

		err := rows.Scan(
			&id, &record.Retailer,
			&record.FencePicketPrice, &record.FencePicketInventory,
			&record.CementPrice, &record.CementInventory,
			&record.FencePostPrice, &record.FencePostInventory,
			&record.NailsPrice, &record.NailsInventory,
			&record.GatePrice, &record.GateInventory,
			&record.HingesPrice, &record.HingesInventory,
			&record.LatchPrice, &record.LatchInventory,
			&record.TotalPrice, &createdAt,
		)

		if err != nil {
			h.log.WithError(err).Error("Failed to scan materials record")
			continue
		}

		materials = append(materials, record)
	}

	if err = rows.Err(); err != nil {
		h.log.WithError(err).Error("Error iterating over materials rows")
		return nil, fmt.Errorf("error reading materials: %w", err)
	}

	return h.convertDBMaterialsToStores(materials)
}

// convertDBMaterialsToStores converts database MaterialsRecord back to HomeDepotStore format
func (h *HomeDepotService) convertDBMaterialsToStores(dbMaterials []MaterialsRecord) ([]HomeDepotStore, error) {
	// Load the store configuration to get item names and IDs
	stores, err := h.LoadStoresFromJSON()
	if err != nil {
		return nil, fmt.Errorf("failed to load store configuration: %w", err)
	}

	// Create a map to find stores by retailer name
	storeMap := make(map[string]*HomeDepotStore)
	for i := range stores {
		storeMap[stores[i].StoreName] = &stores[i]
	}

	// Convert database records back to store format
	var resultStores []HomeDepotStore
	for _, dbRecord := range dbMaterials {
		// Find the corresponding store configuration
		storeConfig, exists := storeMap[dbRecord.Retailer]
		if !exists {
			h.log.WithField("retailer", dbRecord.Retailer).Warn("Store configuration not found for retailer")
			continue
		}

		// Create a new store with updated prices from database
		store := HomeDepotStore{
			StoreID:   dbRecord.StoreID,
			StoreName: dbRecord.Retailer,
			Items:     make([]HomeDepotItem, 0),
		}

		// Map database fields back to items
		// This is a reverse mapping of what we did in mapHomeDepotItemsToRecord
		for _, item := range storeConfig.Items {
			itemName := strings.ToLower(item.Name)
			newItem := HomeDepotItem{
				ID:   item.ID,
				Name: item.Name,
			}

			// Map database fields back to item prices based on item names
			switch {
			case strings.Contains(itemName, "cedar fence picket") || strings.Contains(itemName, "pine fence picket"):
				if dbRecord.FencePicketPrice != nil {
					newItem.Price = *dbRecord.FencePicketPrice
				}
				if dbRecord.FencePicketInventory != nil {
					newItem.InStock = *dbRecord.FencePicketInventory
				}

			case strings.Contains(itemName, "concrete mix"):
				if dbRecord.CementPrice != nil {
					newItem.Price = *dbRecord.CementPrice
				}
				if dbRecord.CementInventory != nil {
					newItem.InStock = *dbRecord.CementInventory
				}

			case strings.Contains(itemName, "4x4x8") && strings.Contains(itemName, "timber"):
				if dbRecord.FencePostPrice != nil {
					newItem.Price = *dbRecord.FencePostPrice
				}
				if dbRecord.FencePostInventory != nil {
					newItem.InStock = *dbRecord.FencePostInventory
				}

			case strings.Contains(itemName, "2x4x8") && strings.Contains(itemName, "lumber"):
				if dbRecord.NailsPrice != nil {
					newItem.Price = *dbRecord.NailsPrice
				}
				if dbRecord.NailsInventory != nil {
					newItem.InStock = *dbRecord.NailsInventory
				}

			case strings.Contains(itemName, "gate set") || strings.Contains(itemName, "deluxe latch"):
				if dbRecord.GatePrice != nil {
					newItem.Price = *dbRecord.GatePrice
				}
				if dbRecord.GateInventory != nil {
					newItem.InStock = *dbRecord.GateInventory
				}

			case strings.Contains(itemName, "latch"):
				if dbRecord.LatchPrice != nil {
					newItem.Price = *dbRecord.LatchPrice
				}
				if dbRecord.LatchInventory != nil {
					newItem.InStock = *dbRecord.LatchInventory
				}
			}

			store.Items = append(store.Items, newItem)
		}

		resultStores = append(resultStores, store)
	}

	return resultStores, nil
}

// GetLatestHomeDepotMaterialsID returns the most recent Home Depot materials UUID from the database
func (h *HomeDepotService) GetLatestHomeDepotMaterialsID() (string, error) {
	if h.db == nil {
		return "", fmt.Errorf("database connection is not initialized")
	}
	var homeDepotMaterialsID string
	err := h.db.QueryRow(`
		SELECT id FROM materials
		WHERE retailer = 'Rogers Home Depot' OR retailer = 'Fayetteville Home Depot'
		ORDER BY created_at DESC LIMIT 1
	`).Scan(&homeDepotMaterialsID)
	if err != nil {
		h.log.WithError(err).Error("Failed to get Home Depot materials id")
		return "", fmt.Errorf("failed to get Home Depot materials id: %w", err)
	}
	return homeDepotMaterialsID, nil
}
