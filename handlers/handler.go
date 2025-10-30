package handlers

import (
	"database/sql"
	"falcon-fencing-poc/api"
	project "falcon-fencing-poc/internal/projects"
	"falcon-fencing-poc/internal/retailers"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

type FalconFencingHandler struct {
	log              *logrus.Logger
	homeDepotService *retailers.HomeDepotService
	projectService   *project.ProjectService
	Cron             *cron.Cron
}

func NewFalconFencingHandler(log *logrus.Logger, db *sql.DB) (*FalconFencingHandler, error) {
	homeDepotService, err := retailers.NewHomeDepotService(log, db)
	if err != nil {
		log.WithError(err).Error("Failed to create Home Depot service")
		return nil, err
	}

	projectService := project.NewProjectService(log, db, homeDepotService)

	falconFencingHandler := &FalconFencingHandler{
		log:              log,
		homeDepotService: homeDepotService,
		projectService:   projectService,
		Cron:             cron.New(),
	}

	// Initialize cron jobs before returning
	falconFencingHandler.initCronJobs()

	return falconFencingHandler, nil
}

// initCronJobs initializes all cron job schedules
func (n *FalconFencingHandler) initCronJobs() {
	_, err := n.Cron.AddFunc("0 1 * * *", n.saveMaterials)
	if err != nil {
		n.log.Fatalf("Failed to add Close Stale Incidents job: %v", err)
	}

	n.Cron.Start()
}

func (n *FalconFencingHandler) saveMaterials() {
	// TODO: Error Handling. Email?
	materials, _ := n.homeDepotService.GetHomeDepotMaterials()

	if err := n.homeDepotService.InsertHomeDepotMaterials(materials); err != nil {
		n.log.WithError(err).Error("Failed to insert Home Depot materials into database")
	}
}

//====================================================================

// Get Home Depot materials pricing
// (GET /api/v1/materials/homedepot)
func (n *FalconFencingHandler) GetHomeDepotMaterials(c *gin.Context, params api.GetHomeDepotMaterialsParams) {

	// TODO: Add Query Params query parameters
	// TODO: Improve Error Handling
	// First, try to get recent data from the database
	materials, err := n.homeDepotService.GetHomeDepotMaterialsDB()
	if err != nil || len(materials) == 0 {
		materials, err = n.homeDepotService.GetHomeDepotMaterials()
		if err != nil {
			n.log.WithError(err).Error("Failed to get Home Depot materials")
			c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"success": false,
				"error":   "Failed to retrieve materials data",
			})
			return
		}
	}

	// TODO: Remove this after CRON is running in deployed
	if err := n.homeDepotService.InsertHomeDepotMaterials(materials); err != nil {
		n.log.WithError(err).Error("Failed to insert Home Depot materials into database")
		// Note: We continue with the response even if database insertion fails
		// This allows the API to still return data while logging the database issue
	}

	response := map[string]interface{}{
		"success":     true,
		"message":     "Home Depot materials endpoint called successfully",
		"totalStores": len(materials),
		"stores":      materials,
	}

	c.JSON(http.StatusOK, response)
}

// Create Project (POST /api/v1/project)
func (n *FalconFencingHandler) CreateProject(c *gin.Context) {
	var body api.CreateProjectJSONBody
	if err := c.ShouldBindJSON(&body); err != nil {
		n.log.WithError(err).Error("Invalid request body for CreateProject")
		c.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid request body",
		})
		return
	}

	projectID, err := n.projectService.CreateProject(body)
	if err != nil {
		n.log.WithError(err).Error("Failed to create project")
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to create project",
		})
		return
	}

	c.JSON(http.StatusCreated, map[string]interface{}{
		"success": true,
		"id":      projectID,
		"message": "Project created successfully",
	})
}

// Get Projects (GET /api/v1/project)
func (n *FalconFencingHandler) GetProjects(c *gin.Context, params api.GetProjectsParams) {
	// Convert API params to filters map
	filters := map[string]interface{}{}

	if params.CustomerName != nil {
		filters["customer_name"] = *params.CustomerName
	}
	if params.ProjectName != nil {
		filters["project_name"] = *params.ProjectName
	}
	if params.FenceType != nil {
		filters["fence_type"] = string(*params.FenceType)
	}
	if params.IsAccepted != nil {
		filters["is_accepted"] = *params.IsAccepted
	}
	if params.IsCompleted != nil {
		filters["is_completed"] = *params.IsCompleted
	}
	if params.HomeDepotEstimateId != nil {
		filters["home_depot_estimate_id"] = params.HomeDepotEstimateId.String()
	}
	if params.CreatedAfter != nil {
		filters["created_after"] = *params.CreatedAfter
	}
	if params.CreatedBefore != nil {
		filters["created_before"] = *params.CreatedBefore
	}
	if params.IncludeBid != nil {
		filters["include_bid"] = *params.IncludeBid
	}

	projects, total, err := n.projectService.GetProjects(filters)
	if err != nil {
		n.log.WithError(err).Error("Failed to get projects")
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to get projects",
		})
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"projects": projects,
		"total":    total,
	})
}

//====================================================================

// Liveliness Check (GET /api/liveliness)
func (n *FalconFencingHandler) GetLivelinessCheck(c *gin.Context) {
	generateResponse(c, http.StatusOK, "Liveliness::OK")
}

// Readiness Check (GET /api/readiness)
func (n *FalconFencingHandler) GetReadinessCheck(c *gin.Context) {
	generateResponse(c, http.StatusOK, "Readiness::OK")
}
