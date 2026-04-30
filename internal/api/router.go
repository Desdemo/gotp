package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"otp-receiver/internal/service"
)

type Handler struct {
	otpService  *service.OTPService
	totpService *service.TOTPService
}

func NewRouter(otpService *service.OTPService, totpService *service.TOTPService) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	handler := &Handler{
		otpService:  otpService,
		totpService: totpService,
	}

	v1 := router.Group("/api/v1")
	{
		v1.GET("/otp/latest", handler.GetLatestOTP)
		v1.GET("/otp/totp", handler.GenerateTOTP)
	}

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return router
}
