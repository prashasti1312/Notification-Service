package handlers

import (
	"net/http"

	"github.com/NotificationService/internal/apperror"
	"github.com/NotificationService/internal/models"
	"github.com/NotificationService/internal/repo"
	"github.com/NotificationService/internal/utils"
	"github.com/gin-gonic/gin"
)

func SendSmsController(c *gin.Context) {
	logger := utils.LogWithContext(c.Request.Context())

	var req models.SendSms
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, apperror.FromBindError(err))
		return
	}

	svc := repo.GetNotificationServiceInstance()

	blacklisted, err := svc.IsBlacklisted(c.Request.Context(), req.PhoneNumber)
	if err != nil {
		writeError(c, http.StatusInternalServerError, apperror.Internal())
		return
	}
	if blacklisted {
		logger.Info().Str("phone_number", req.PhoneNumber).Msg("Rejected — number is blacklisted")
		writeError(c, http.StatusBadRequest, apperror.Blacklisted())
		return
	}

	requestID, err := svc.SendSMS(c.Request.Context(), req)
	if err != nil {
		writeError(c, http.StatusInternalServerError, apperror.Internal())
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"requestId": requestID,
			"comments":  "Successfully Queued",
		},
	})
}

func GetSmsController(c *gin.Context) {
	requestID := c.Param("request_id")

	sms, err := repo.GetNotificationServiceInstance().GetSMS(c.Request.Context(), requestID)
	if err != nil {
		writeError(c, http.StatusNotFound, apperror.NotFound("request_id"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": sms})
}

func GetBlacklistController(c *gin.Context) {
	numbers, err := repo.GetNotificationServiceInstance().GetBlacklist(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, apperror.Internal())
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": numbers})
}

func AddToBlacklistController(c *gin.Context) {
	var req models.BlacklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, apperror.FromBindError(err))
		return
	}

	if err := repo.GetNotificationServiceInstance().AddToBlacklist(c.Request.Context(), req.PhoneNumbers); err != nil {
		writeError(c, http.StatusInternalServerError, apperror.Internal())
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": "Successfully blacklisted"})
}

func RemoveFromBlacklistController(c *gin.Context) {
	var req models.BlacklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, apperror.FromBindError(err))
		return
	}

	if err := repo.GetNotificationServiceInstance().RemoveFromBlacklist(c.Request.Context(), req.PhoneNumbers); err != nil {
		writeError(c, http.StatusInternalServerError, apperror.Internal())
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": "Successfully whitelisted"})
}

func writeError(c *gin.Context, status int, err *apperror.AppError) {
	c.JSON(status, gin.H{"error": err})
}
