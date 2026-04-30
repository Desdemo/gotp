package repository

import (
	"context"

	"gorm.io/gorm"

	"otp-receiver/internal/model"
)

type OTPRepository struct {
	db *gorm.DB
}

func NewOTPRepository(db *gorm.DB) *OTPRepository {
	return &OTPRepository{db: db}
}

func (r *OTPRepository) Save(ctx context.Context, record *model.OTPRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *OTPRepository) GetLatestByTarget(ctx context.Context, target string) (*model.OTPRecord, error) {
	var record model.OTPRecord
	err := r.db.WithContext(ctx).
		Where("target = ?", target).
		Order("received_at DESC").
		First(&record).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}
