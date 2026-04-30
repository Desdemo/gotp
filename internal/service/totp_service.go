package service

import (
	"time"

	"github.com/pquerna/otp/totp"
)

type TOTPService struct{}

func NewTOTPService() *TOTPService {
	return &TOTPService{}
}

func (s *TOTPService) Generate(secret string) (string, error) {
	return totp.GenerateCode(secret, time.Now())
}
