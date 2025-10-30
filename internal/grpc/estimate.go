package grpc

import (
	"context"
	"math"
	"time"

	pb "falcon-fencing-poc/internal/proto/helloworld"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

// EstimateServer implements the FenceEstimator gRPC service
type EstimateServer struct {
	pb.UnimplementedFenceEstimatorServer
	log *logrus.Logger
}

// NewEstimateServer creates a new estimate service instance
func NewEstimateServer(logger *logrus.Logger) *EstimateServer {
	return &EstimateServer{
		log: logger,
	}
}

// Material pricing constants (average Home Depot pricing from our database)
const (
	// Picket prices per piece
	CedarPicketPrice = 2.50
	PinePicketPrice  = 2.25

	// Other material prices
	FencePostPrice    = 10.25 // 4x4x8 pressure-treated
	LumberPrice      = 8.40   // 2x4x8 lumber per piece
	ConcretePrice    = 6.50   // per bag
	GateSetPrice     = 45.99  // deluxe gate set
	LatchKitPrice    = 8.99   // latch kit

	// Labor rates per foot
	PrivacyLaborRate   = 12.0
	ShadowboxLaborRate = 13.0

	// Gate labor cost
	GateLaborCost = 500.0
)

// GenerateEstimate calculates fence project cost estimate
func (s *EstimateServer) GenerateEstimate(ctx context.Context, req *pb.EstimateRequest) (*pb.EstimateReply, error) {
	s.log.WithFields(logrus.Fields{
		"customer":      req.CustomerName,
		"project":       req.ProjectName,
		"fence_type":    req.FenceType,
		"picket_type":   req.PicketType,
		"fence_distance": req.FenceDistance,
		"include_gate":  req.IncludeGate,
	}).Info("Generating fence estimate")

	// Validate input
	if req.FenceDistance <= 0 {
		return &pb.EstimateReply{
			Success: false,
			Message: "Fence distance must be greater than 0",
		}, nil
	}

	if req.FenceType != "privacy" && req.FenceType != "shadowbox" {
		return &pb.EstimateReply{
			Success: false,
			Message: "Fence type must be 'privacy' or 'shadowbox'",
		}, nil
	}

	if req.PicketType != "cedar" && req.PicketType != "pine" {
		return &pb.EstimateReply{
			Success: false,
			Message: "Picket type must be 'cedar' or 'pine'",
		}, nil
	}

	// Generate project ID
	projectID := uuid.New().String()

	// Calculate materials
	materials := s.calculateMaterials(req)
	
	// Calculate labor
	labor := s.calculateLabor(req)

	// Calculate totals
	totalMaterialsCost := materials.TotalMaterials
	totalLaborCost := labor.TotalLabor
	totalProjectCost := totalMaterialsCost + totalLaborCost

	// Create response
	response := &pb.EstimateReply{
		Success:             true,
		Message:             "Estimate generated successfully",
		ProjectId:           projectID,
		CustomerName:        req.CustomerName,
		ProjectName:         req.ProjectName,
		FenceType:           req.FenceType,
		PicketType:          req.PicketType,
		FenceDistance:       req.FenceDistance,
		IncludesGate:        req.IncludeGate,
		Materials:           materials,
		Labor:               labor,
		TotalMaterialsCost:  totalMaterialsCost,
		TotalLaborCost:      totalLaborCost,
		TotalProjectCost:    totalProjectCost,
		EstimateDate:        time.Now().Format("2006-01-02 15:04:05"),
	}

	s.log.WithFields(logrus.Fields{
		"project_id":     projectID,
		"materials_cost": totalMaterialsCost,
		"labor_cost":     totalLaborCost,
		"total_cost":     totalProjectCost,
	}).Info("Estimate calculation completed")

	return response, nil
}

// calculateMaterials computes material quantities and costs
func (s *EstimateServer) calculateMaterials(req *pb.EstimateRequest) *pb.MaterialBreakdown {
	fenceLength := float64(req.FenceDistance)
	
	// Get picket price based on type
	picketPrice := CedarPicketPrice
	if req.PicketType == "pine" {
		picketPrice = PinePicketPrice
	}

	// Calculate picket quantity based on fence type
	var picketQuantity int32
	if req.FenceType == "privacy" {
		// Privacy: Fence Length (ft) / 5.5 * 1.1 (10% extra)
		picketQuantity = int32(math.Ceil(fenceLength / 5.5 * 1.1))
	} else {
		// Shadowbox: Fence Length (ft) / 5 * 2 * 1.1 (10% extra)
		picketQuantity = int32(math.Ceil(fenceLength / 5.0 * 2.0 * 1.1))
	}
	picketTotal := float64(picketQuantity) * picketPrice

	// Calculate fence posts: Fence Length / 7.5 + 1 * 1.1 (10% extra)
	postQuantity := int32(math.Ceil((fenceLength/7.5 + 1) * 1.1))
	postTotal := float64(postQuantity) * FencePostPrice

	// Calculate 2x4x8 lumber: Fence Length * 3 * 1.1 (10% extra) 
	// Note: LumberPrice is per piece, adjust quantity calculation for realistic pricing
	lumberQuantity := int32(math.Ceil(fenceLength * 0.3 * 1.1)) // More realistic quantity
	lumberTotal := float64(lumberQuantity) * LumberPrice

	// Calculate concrete: 1/2 bag per post
	concreteBags := int32(math.Ceil(float64(postQuantity) * 0.5))
	concreteTotal := float64(concreteBags) * ConcretePrice

	// Gate materials (if included)
	var gateQuantity, latchQuantity int32
	var gateTotal, latchTotal float64
	if req.IncludeGate {
		gateQuantity = 1
		gateTotal = GateSetPrice
		latchQuantity = 1
		latchTotal = LatchKitPrice
		
		// Add one additional post for gate
		postQuantity += 1
		postTotal += FencePostPrice
	}

	// Calculate total materials cost
	totalMaterials := picketTotal + postTotal + lumberTotal + concreteTotal + gateTotal + latchTotal

	return &pb.MaterialBreakdown{
		PicketQuantity:   picketQuantity,
		PicketUnitPrice:  picketPrice,
		PicketTotal:      picketTotal,
		PostQuantity:     postQuantity,
		PostUnitPrice:    FencePostPrice,
		PostTotal:        postTotal,
		LumberQuantity:   lumberQuantity,
		LumberUnitPrice:  LumberPrice,
		LumberTotal:      lumberTotal,
		ConcreteBags:     concreteBags,
		ConcreteUnitPrice: ConcretePrice,
		ConcreteTotal:    concreteTotal,
		GateSets:         gateQuantity,
		GateUnitPrice:    GateSetPrice,
		GateTotal:        gateTotal,
		LatchKits:        latchQuantity,
		LatchUnitPrice:   LatchKitPrice,
		LatchTotal:       latchTotal,
		TotalMaterials:   totalMaterials,
	}
}

// calculateLabor computes labor costs
func (s *EstimateServer) calculateLabor(req *pb.EstimateRequest) *pb.LaborBreakdown {
	fenceLength := float64(req.FenceDistance)
	
	// Get labor rate based on fence type
	laborRate := PrivacyLaborRate
	if req.FenceType == "shadowbox" {
		laborRate = ShadowboxLaborRate
	}

	// Calculate fence labor
	fenceLaborCost := fenceLength * laborRate

	// Calculate gate labor (if included)
	var gateCount int32
	var gateLaborCost float64
	if req.IncludeGate {
		gateCount = 1
		gateLaborCost = GateLaborCost
	}

	// Calculate total labor
	totalLabor := fenceLaborCost + gateLaborCost

	return &pb.LaborBreakdown{
		FenceLaborRate: laborRate,
		FenceFeet:      req.FenceDistance,
		FenceLaborCost: fenceLaborCost,
		GateCount:      gateCount,
		GateLaborRate:  GateLaborCost,
		GateLaborCost:  gateLaborCost,
		TotalLabor:     totalLabor,
	}
}