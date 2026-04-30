package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"

	"otp-receiver/internal/api"
	"otp-receiver/internal/model"
	"otp-receiver/internal/repository"
	"otp-receiver/internal/service"
	"otp-receiver/internal/worker"
)

func TestMailParseAndLatestOTPAPIFlow(t *testing.T) {

	db, err := gorm.Open(sqlite.Dialector{
		DSN:        "file:" + url.QueryEscape(t.Name()) + "?mode=memory&cache=shared",
		DriverName: "sqlite",
	}, &gorm.Config{})
	if err != nil {
		t.Fatalf("open in-memory sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.OTPRecord{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}

	otpRepo := repository.NewOTPRepository(db)
	otpService := service.NewOTPService(otpRepo)
	totpService := service.NewTOTPService()
	router := api.NewRouter(otpService, totpService)

	rawMail := strings.Join([]string{
		"From: no-reply@example.com",
		"To: receiver@example.com",
		"Subject: Your login code",
		"MIME-Version: 1.0",
		"Content-Type: multipart/alternative; boundary=ABC123",
		"",
		"--ABC123",
		"Content-Type: text/plain; charset=UTF-8",
		"",
		"Hello, your verify code is 654321.",
		"--ABC123--",
		"",
	}, "\r\n")

	parsedBody, err := worker.ParseMailBody([]byte(rawMail))
	if err != nil {
		t.Fatalf("parse mail body failed: %v", err)
	}

	receivedAt := time.Now().UTC().Truncate(time.Second)
	record, err := otpService.ExtractAndStore(
		context.Background(),
		"receiver@example.com",
		"imap",
		"Your login code",
		parsedBody,
		receivedAt,
	)
	if err != nil {
		t.Fatalf("extract and store failed: %v", err)
	}
	if record == nil {
		t.Fatal("expected otp record, got nil")
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/otp/latest?target=receiver@example.com", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status code: got=%d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Target string `json:"target"`
		Code   string `json:"code"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}

	if resp.Target != "receiver@example.com" {
		t.Fatalf("unexpected target: %s", resp.Target)
	}
	if resp.Code != "654321" {
		t.Fatalf("unexpected code: %s", resp.Code)
	}
	if resp.Source != "imap" {
		t.Fatalf("unexpected source: %s", resp.Source)
	}
}

func TestLatestOTPAPINotFound(t *testing.T) {
	db, err := gorm.Open(sqlite.Dialector{
		DSN:        "file:" + url.QueryEscape(t.Name()) + "?mode=memory&cache=shared",
		DriverName: "sqlite",
	}, &gorm.Config{})
	if err != nil {
		t.Fatalf("open in-memory sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.OTPRecord{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}

	otpRepo := repository.NewOTPRepository(db)
	otpService := service.NewOTPService(otpRepo)
	totpService := service.NewTOTPService()
	router := api.NewRouter(otpService, totpService)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/otp/latest?target=missing@example.com", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("unexpected status code: got=%d body=%s", rec.Code, rec.Body.String())
	}
}
