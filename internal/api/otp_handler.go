package api

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) GetLatestOTP(c *gin.Context) {
	// 按 target 查询该目标最近一次捕获到的验证码
	target := c.Query("target")
	if target == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target query is required"})
		return
	}

	record, err := h.otpService.GetLatest(c.Request.Context(), target)
	if err != nil {
		log.Printf("get latest otp failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get latest otp"})
		return
	}

	if record == nil {
		// 找不到记录时返回 404，便于调用方区分“无数据”和“服务异常”
		c.JSON(http.StatusNotFound, gin.H{"error": "otp not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"target":      record.Target,
		"code":        record.Code,
		"source":      record.Source,
		"subject":     record.Subject,
		"received_at": record.ReceivedAt,
	})
}

func (h *Handler) GenerateTOTP(c *gin.Context) {
	// 基于 Base32 secret 生成当前时间片的 TOTP
	secret := c.Query("secret")
	if secret == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "secret query is required"})
		return
	}

	code, err := h.totpService.Generate(secret)
	if err != nil {
		log.Printf("generate totp failed: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid secret for totp"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": code,
	})
}
