package service

import (
	"context"
	"regexp"
	"time"

	"otp-receiver/internal/model"
	"otp-receiver/internal/repository"
)

// OTP 提取规则：匹配 4~8 位纯数字（取第一个命中）
var otpCodeRegexp = regexp.MustCompile(`\b\d{4,8}\b`)

type OTPService struct {
	repo *repository.OTPRepository
}

func NewOTPService(repo *repository.OTPRepository) *OTPService {
	return &OTPService{repo: repo}
}

func (s *OTPService) ExtractAndStore(ctx context.Context, target, source, subject, body string, receivedAt time.Time) (*model.OTPRecord, error) {
	// 从邮件正文提取验证码，未命中则直接返回 nil
	code := otpCodeRegexp.FindString(body)
	if code == "" {
		return nil, nil
	}

	// 命中后写入数据库，供 API 查询最新记录
	record := &model.OTPRecord{
		Target:     target,
		Code:       code,
		Source:     source,
		Subject:    subject,
		ReceivedAt: receivedAt,
	}

	if err := s.repo.Save(ctx, record); err != nil {
		return nil, err
	}

	return record, nil
}

func (s *OTPService) GetLatest(ctx context.Context, target string) (*model.OTPRecord, error) {
	return s.repo.GetLatestByTarget(ctx, target)
}
