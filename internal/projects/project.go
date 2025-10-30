package project

import (
	"context"
	"database/sql"
	"falcon-fencing-poc/api"
	pb "falcon-fencing-poc/internal/proto/helloworld"
	"falcon-fencing-poc/internal/retailers"
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type ProjectService struct {
	log              *logrus.Logger
	db               *sql.DB
	homeDepotService *retailers.HomeDepotService
}

func NewProjectService(log *logrus.Logger, db *sql.DB, homeDepotService *retailers.HomeDepotService) *ProjectService {
	return &ProjectService{
		log:              log,
		db:               db,
		homeDepotService: homeDepotService,
	}
}

func (h *ProjectService) CreateProject(project api.CreateProjectJSONBody) (string, error) {
	if h.db == nil {
		return "", fmt.Errorf("database connection is not initialized")
	}

	// 1. Get the most recent Home Depot materials UUID (id) from the materials table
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

	insertSQL := `
        INSERT INTO project (
            customer_name, customer_address, customer_phone, customer_email,
            project_name, project_description, fence_type, picket_type, fence_distance,
            is_accepted, is_completed, home_depot_estimate_id
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
        RETURNING id
    `

	var projectID string
	err = h.db.QueryRow(
		insertSQL,
		project.CustomerName, project.CustomerAddress, project.CustomerPhone, project.CustomerEmail,
		project.ProjectName, project.ProjectDescription, project.FenceType, project.PicketType, project.FenceDistance,
		project.IsAccepted, project.IsCompleted, homeDepotMaterialsID,
	).Scan(&projectID)

	if err != nil {
		h.log.WithError(err).Error("Failed to insert project record")
		return "", fmt.Errorf("failed to insert project: %w", err)
	}

	return projectID, nil
}

type Project struct {
	ID                  string       `json:"id"`
	CustomerName        string       `json:"customer_name"`
	CustomerAddress     *string      `json:"customer_address,omitempty"`
	CustomerPhone       *string      `json:"customer_phone,omitempty"`
	CustomerEmail       *string      `json:"customer_email,omitempty"`
	ProjectName         string       `json:"project_name"`
	ProjectDescription  *string      `json:"project_description,omitempty"`
	FenceType           string       `json:"fence_type"`
	PicketType          *string      `json:"picket_type,omitempty"`
	FenceDistance       int          `json:"fence_distance"`
	IsAccepted          *bool        `json:"is_accepted,omitempty"`
	IsCompleted         *bool        `json:"is_completed,omitempty"`
	HomeDepotEstimateId *string      `json:"home_depot_estimate_id,omitempty"`
	CreatedAt           *string      `json:"created_at,omitempty"`
	UpdatedAt           *string      `json:"updated_at,omitempty"`
	Bid                 *EstimateBid `json:"bid,omitempty"`
}

// EstimateBid represents the bid calculation from gRPC service
type EstimateBid struct {
	ProjectID          string            `json:"project_id"`
	Materials          MaterialBreakdown `json:"materials"`
	Labor              LaborBreakdown    `json:"labor"`
	TotalMaterialsCost float64           `json:"total_materials_cost"`
	TotalLaborCost     float64           `json:"total_labor_cost"`
	TotalProjectCost   float64           `json:"total_project_cost"`
	EstimateDate       string            `json:"estimate_date"`
}

// MaterialBreakdown matches the gRPC response structure
type MaterialBreakdown struct {
	PicketQuantity    int32   `json:"picket_quantity"`
	PicketUnitPrice   float64 `json:"picket_unit_price"`
	PicketTotal       float64 `json:"picket_total"`
	PostQuantity      int32   `json:"post_quantity"`
	PostUnitPrice     float64 `json:"post_unit_price"`
	PostTotal         float64 `json:"post_total"`
	LumberQuantity    int32   `json:"lumber_quantity"`
	LumberUnitPrice   float64 `json:"lumber_unit_price"`
	LumberTotal       float64 `json:"lumber_total"`
	ConcreteBags      int32   `json:"concrete_bags"`
	ConcreteUnitPrice float64 `json:"concrete_unit_price"`
	ConcreteTotal     float64 `json:"concrete_total"`
	GateSets          int32   `json:"gate_sets"`
	GateUnitPrice     float64 `json:"gate_unit_price"`
	GateTotal         float64 `json:"gate_total"`
	LatchKits         int32   `json:"latch_kits"`
	LatchUnitPrice    float64 `json:"latch_unit_price"`
	LatchTotal        float64 `json:"latch_total"`
	TotalMaterials    float64 `json:"total_materials"`
}

// LaborBreakdown matches the gRPC response structure
type LaborBreakdown struct {
	FenceLaborRate float64 `json:"fence_labor_rate"`
	FenceFeet      int32   `json:"fence_feet"`
	FenceLaborCost float64 `json:"fence_labor_cost"`
	GateCount      int32   `json:"gate_count"`
	GateLaborRate  float64 `json:"gate_labor_rate"`
	GateLaborCost  float64 `json:"gate_labor_cost"`
	TotalLabor     float64 `json:"total_labor"`
}

func (h *ProjectService) GetProjects(filters map[string]interface{}) ([]Project, int, error) {
	if h.db == nil {
		return nil, 0, fmt.Errorf("database connection is not initialized")
	}

	baseSQL := `SELECT id, customer_name, customer_address, customer_phone, customer_email, project_name, project_description, fence_type, picket_type, fence_distance, is_accepted, is_completed, home_depot_estimate_id, created_at, updated_at FROM project WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	// Extract include_bid flag from filters
	includeBid := false
	if val, exists := filters["include_bid"]; exists {
		if b, ok := val.(bool); ok {
			includeBid = b
		}
	}

	for k, v := range filters {
		switch k {
		case "customer_name", "project_name", "fence_type":
			baseSQL += fmt.Sprintf(" AND %s = $%d", k, argIdx)
			args = append(args, v)
			argIdx++
		case "is_accepted", "is_completed":
			baseSQL += fmt.Sprintf(" AND %s = $%d", k, argIdx)
			args = append(args, v)
			argIdx++
		case "created_after":
			baseSQL += fmt.Sprintf(" AND created_at >= $%d", argIdx)
			args = append(args, v)
			argIdx++
		case "created_before":
			baseSQL += fmt.Sprintf(" AND created_at <= $%d", argIdx)
			args = append(args, v)
			argIdx++
		case "include_bid":
			// Skip this as it's not a database filter
			continue
		}
	}

	baseSQL += " ORDER BY created_at DESC"

	rows, err := h.db.Query(baseSQL, args...)
	if err != nil {
		h.log.WithError(err).Error("Failed to query projects")
		return nil, 0, fmt.Errorf("failed to query projects: %w", err)
	}
	defer rows.Close()

	var projects []Project
	for rows.Next() {
		var p Project
		err := rows.Scan(
			&p.ID, &p.CustomerName, &p.CustomerAddress, &p.CustomerPhone, &p.CustomerEmail,
			&p.ProjectName, &p.ProjectDescription, &p.FenceType, &p.PicketType, &p.FenceDistance,
			&p.IsAccepted, &p.IsCompleted, &p.HomeDepotEstimateId,
			&p.CreatedAt, &p.UpdatedAt,
		)
		if err != nil {
			h.log.WithError(err).Error("Failed to scan project row")
			continue
		}

		// If bid calculation is requested, call gRPC service
		if includeBid {
			bid, err := h.generateBidForProject(&p)
			if err != nil {
				h.log.WithError(err).WithField("project_id", p.ID).Warn("Failed to generate bid for project")
				// Continue without bid rather than failing the entire request
			} else {
				p.Bid = bid
			}
		}

		projects = append(projects, p)
	}

	if err = rows.Err(); err != nil {
		h.log.WithError(err).Error("Error iterating over project rows")
		return nil, 0, fmt.Errorf("error reading projects: %w", err)
	}

	total := len(projects)
	return projects, total, nil
}

// getGrpcServerAddress returns the gRPC server address from environment variable or default
func getGrpcServerAddress() string {
	if addr := os.Getenv("GRPC_SERVER_ADDRESS"); addr != "" {
		return addr
	}
	return "localhost:9000"
}

// generateBidForProject calls the gRPC estimate service to generate a bid
func (h *ProjectService) generateBidForProject(project *Project) (*EstimateBid, error) {
	// Connect to gRPC service
	grpcAddress := getGrpcServerAddress()
	conn, err := grpc.NewClient(grpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to gRPC service: %w", err)
	}
	defer conn.Close()

	client := pb.NewFenceEstimatorClient(conn)
	ctx := context.Background()

	// Prepare request from project data
	picketType := "cedar" // default
	if project.PicketType != nil {
		picketType = *project.PicketType
	}

	customerAddress := ""
	if project.CustomerAddress != nil {
		customerAddress = *project.CustomerAddress
	}

	customerPhone := ""
	if project.CustomerPhone != nil {
		customerPhone = *project.CustomerPhone
	}

	customerEmail := ""
	if project.CustomerEmail != nil {
		customerEmail = *project.CustomerEmail
	}

	projectDescription := ""
	if project.ProjectDescription != nil {
		projectDescription = *project.ProjectDescription
	}

	req := &pb.EstimateRequest{
		CustomerName:       project.CustomerName,
		CustomerAddress:    customerAddress,
		CustomerPhone:      customerPhone,
		CustomerEmail:      customerEmail,
		ProjectName:        project.ProjectName,
		ProjectDescription: projectDescription,
		FenceType:          project.FenceType,
		PicketType:         picketType,
		FenceDistance:      int32(project.FenceDistance),
		IncludeGate:        false, // Default to false, could be made configurable
	}

	// Call gRPC service
	resp, err := client.GenerateEstimate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to call gRPC estimate service: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("estimate service returned error: %s", resp.Message)
	}

	// Convert gRPC response to JSON structure
	bid := &EstimateBid{
		ProjectID:          resp.ProjectId,
		TotalMaterialsCost: resp.TotalMaterialsCost,
		TotalLaborCost:     resp.TotalLaborCost,
		TotalProjectCost:   resp.TotalProjectCost,
		EstimateDate:       resp.EstimateDate,
	}

	// Convert materials breakdown
	if resp.Materials != nil {
		bid.Materials = MaterialBreakdown{
			PicketQuantity:    resp.Materials.PicketQuantity,
			PicketUnitPrice:   resp.Materials.PicketUnitPrice,
			PicketTotal:       resp.Materials.PicketTotal,
			PostQuantity:      resp.Materials.PostQuantity,
			PostUnitPrice:     resp.Materials.PostUnitPrice,
			PostTotal:         resp.Materials.PostTotal,
			LumberQuantity:    resp.Materials.LumberQuantity,
			LumberUnitPrice:   resp.Materials.LumberUnitPrice,
			LumberTotal:       resp.Materials.LumberTotal,
			ConcreteBags:      resp.Materials.ConcreteBags,
			ConcreteUnitPrice: resp.Materials.ConcreteUnitPrice,
			ConcreteTotal:     resp.Materials.ConcreteTotal,
			GateSets:          resp.Materials.GateSets,
			GateUnitPrice:     resp.Materials.GateUnitPrice,
			GateTotal:         resp.Materials.GateTotal,
			LatchKits:         resp.Materials.LatchKits,
			LatchUnitPrice:    resp.Materials.LatchUnitPrice,
			LatchTotal:        resp.Materials.LatchTotal,
			TotalMaterials:    resp.Materials.TotalMaterials,
		}
	}

	// Convert labor breakdown
	if resp.Labor != nil {
		bid.Labor = LaborBreakdown{
			FenceLaborRate: resp.Labor.FenceLaborRate,
			FenceFeet:      resp.Labor.FenceFeet,
			FenceLaborCost: resp.Labor.FenceLaborCost,
			GateCount:      resp.Labor.GateCount,
			GateLaborRate:  resp.Labor.GateLaborRate,
			GateLaborCost:  resp.Labor.GateLaborCost,
			TotalLabor:     resp.Labor.TotalLabor,
		}
	}

	return bid, nil
}
