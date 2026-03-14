package dao

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/NotificationService/internal/config"
	"github.com/NotificationService/internal/models"
	"github.com/NotificationService/internal/utils"
	"gorm.io/gorm"
)

const (
	statusPending = "Pending"
)

// SMSDao defines the contract for SMS persistence operations.
type SMSDao interface {
	InsertSMSRequest(ctx context.Context, sms models.AddSmsEntryInDb) error
	GetSMSByID(ctx context.Context, requestID string) (*models.SMSRequest, error)
	UpdateSMSStatus(ctx context.Context, update models.UpdateSmsStatusInDb) error
}

type MySQLDaoImpl struct {
	db *gorm.DB
}

var (
	mysqlDaoOnce     sync.Once
	mysqlDaoInstance *MySQLDaoImpl
)

func NewMySQLDao() *MySQLDaoImpl {
	mysqlDaoOnce.Do(func() {
		mysqlDaoInstance = &MySQLDaoImpl{
			db: config.GetMySQLClient().DB,
		}
	})
	return mysqlDaoInstance
}

func (d *MySQLDaoImpl) InsertSMSRequest(ctx context.Context, sms models.AddSmsEntryInDb) error {
	logger := utils.DatabaseLogger(ctx, "insert", "sms_requests", sms.RequestID)

	record := models.SMSRequest{
		ID:          sms.RequestID,
		PhoneNumber: sms.PhoneNumber,
		Message:     sms.Message,
		Status:      statusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := d.db.WithContext(ctx).Create(&record).Error; err != nil {
		logger.Error().Err(err).Str("request_id", sms.RequestID).Msg("Failed to insert SMS request")
		return err
	}

	logger.Info().Str("request_id", sms.RequestID).Msg("SMS request inserted")
	return nil
}

func (d *MySQLDaoImpl) GetSMSByID(ctx context.Context, requestID string) (*models.SMSRequest, error) {
	logger := utils.DatabaseLogger(ctx, "select", "sms_requests", requestID)

	var record models.SMSRequest
	err := d.db.WithContext(ctx).Where("id = ?", requestID).First(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("request_id not found")
	}
	if err != nil {
		logger.Error().Err(err).Str("request_id", requestID).Msg("Failed to get SMS request")
		return nil, err
	}

	logger.Info().Str("request_id", requestID).Msg("SMS request retrieved")
	return &record, nil
}

func (d *MySQLDaoImpl) UpdateSMSStatus(ctx context.Context, update models.UpdateSmsStatusInDb) error {
	logger := utils.DatabaseLogger(ctx, "update", "sms_requests", update.ID)

	result := d.db.WithContext(ctx).Model(&models.SMSRequest{}).
		Where("id = ?", update.ID).
		Updates(map[string]interface{}{
			"status":           update.Status,
			"failure_code":     update.FailureCode,
			"failure_comments": update.FailureComments,
			"updated_at":       time.Now(),
		})

	if result.Error != nil {
		logger.Error().Err(result.Error).Str("request_id", update.ID).Msg("Failed to update SMS status")
		return result.Error
	}

	logger.Info().Str("request_id", update.ID).Str("status", update.Status).Msg("SMS status updated")
	return nil
}
