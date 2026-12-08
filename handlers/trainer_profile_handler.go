package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/thoufeee/common-system/middleware"
	"github.com/thoufeee/profile-system/dto"
	"github.com/thoufeee/profile-system/services"

	"gorm.io/gorm"
)

type TrainerProfileHandler struct {
	trainerService *services.TrainerProfileService
	logger         *slog.Logger
}

func NewTrainerProfileHandler(
	trainerService *services.TrainerProfileService,
	logger *slog.Logger,
) *TrainerProfileHandler {
	return &TrainerProfileHandler{
		trainerService: trainerService,
		logger:         logger,
	}
}

// handler for get trainer profile
func (h *TrainerProfileHandler) GetTrainerProfile(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	profile, err := h.trainerService.GetTrainerProfile(
		c.Request.Context(),
		userID,
	)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Trainer profile not found",
			})
			return
		}

		h.logger.Error("failed to get trainer profile",
			"user_id", userID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Unable to retrieve trainer profile",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Trainer profile retrieved successfully",
		"data":    profile,
	})
}

// update trainer profile
func (h *TrainerProfileHandler) UpdateTrainerProfile(c *gin.Context) {
	userID, ok := getAuthenticatedUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Unauthorized",
		})
		return
	}

	var req dto.UpdateTrainerProfileRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid trainer profile details",
		})
		return
	}

	profile, err := h.trainerService.UpdateTrainerProfile(
		c.Request.Context(),
		userID,
		req,
	)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "Trainer profile not found",
			})
			return
		}

		h.logger.Error("failed to update trainer profile",
			"user_id", userID,
			"error", err,
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Unable to update trainer profile",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Trainer profile updated successfully",
		"data":    profile,
	})
}

// helper for checking id

func getAuthenticatedUserID(c *gin.Context) (uuid.UUID, bool) {
	userID := middleware.GetUserID(c.Request.Context())

	parsedID, err := uuid.Parse(userID)
	if err != nil {
		return uuid.Nil, false
	}

	return parsedID, true
}
