package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"Acouning/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
)

type UserActionsHandlers struct {
	Svc *services.UserActionsService
}

func RegisterUserActionsRoutes(rg *gin.RouterGroup, svc *services.UserActionsService) {
	h := &UserActionsHandlers{Svc: svc}
	g := rg.Group("/user-actions")
	{
		g.POST("/", h.log)
		g.GET("/", h.list)
	}
}

// @Summary Log user action
// @Description Create a user action log entry
// @Tags UserActions
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Action data"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid input"
// @Router /api/user-actions/ [post]
func (h *UserActionsHandlers) log(c *gin.Context) {
	uidStr, _ := c.Get("user_id")
	userID, _ := uuid.Parse(uidStr.(string))
	var body struct {
		ActionType string                `json:"action_type" binding:"required"`
		EntityType sql.NullString        `json:"entity_type"`
		EntityID   uuid.NullUUID         `json:"entity_id"`
		Details    pqtype.NullRawMessage `json:"details"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	row, err := h.Svc.Log(c.Request.Context(), userID, body.ActionType, body.EntityType, body.EntityID, body.Details)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, row)
}

// @Summary List user actions
// @Description List user action logs with filters
// @Tags UserActions
// @Security ApiKeyAuth
// @Produce json
// @Param limit query int false "Limit"
// @Param offset query int false "Offset"
// @Param user_id query string false "User ID"
// @Param action_type query string false "Action type"
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {array} map[string]interface{}
// @Failure 400 {object} map[string]string "Invalid filters"
// @Router /api/user-actions/ [get]
func (h *UserActionsHandlers) list(c *gin.Context) {
	var q struct {
		Limit            int32     `form:"limit"`
		Offset           int32     `form:"offset"`
		UserIDFilter     uuid.UUID `form:"user_id"`
		ActionTypeFilter string    `form:"action_type"`
		StartDate        time.Time `form:"start_date" time_format:"2006-01-02"`
		EndDate          time.Time `form:"end_date" time_format:"2006-01-02"`
	}
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rows, err := h.Svc.List(c.Request.Context(), q.Limit, q.Offset, q.UserIDFilter, q.ActionTypeFilter, q.StartDate, q.EndDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rows)
}
