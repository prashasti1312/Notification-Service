package repo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/NotificationService/internal/dao"
	"github.com/NotificationService/internal/kafka"
	"github.com/NotificationService/internal/models"
	"github.com/NotificationService/internal/utils"
	"github.com/google/uuid"
)

const (
	ProcessingModeDirect = "direct"
	ProcessingModeKafka  = "kafka"
	kafkaEventType       = "SMS_REQUEST"
	statusSuccess        = "Success"
	statusFailed         = "Failed"
	failureCodeBlacklist = "BLACKLISTED"
)

// NotificationService defines the business operations for the notification service.
type NotificationService interface {
	SendSMS(ctx context.Context, req models.SendSms) (string, error)
	HandleSMSFromKafka(ctx context.Context, requestID string) error
	GetSMS(ctx context.Context, requestID string) (*models.SMSRequest, error)
	GetBlacklist(ctx context.Context) ([]string, error)
	AddToBlacklist(ctx context.Context, numbers []string) error
	RemoveFromBlacklist(ctx context.Context, numbers []string) error
	IsBlacklisted(ctx context.Context, number string) (bool, error)
}

type notificationServiceImpl struct {
	smsDao         dao.SMSDao
	blacklistDao   dao.BlacklistDao
	processingMode string
}

var serviceInstance NotificationService

func NewNotificationService(smsDao dao.SMSDao, blacklistDao dao.BlacklistDao, processingMode string) NotificationService {
	if processingMode != ProcessingModeDirect {
		processingMode = ProcessingModeKafka
	}
	return &notificationServiceImpl{
		smsDao:         smsDao,
		blacklistDao:   blacklistDao,
		processingMode: processingMode,
	}
}

func SetNotificationServiceInstance(s NotificationService) {
	serviceInstance = s
}

func GetNotificationServiceInstance() NotificationService {
	return serviceInstance
}

func (s *notificationServiceImpl) SendSMS(ctx context.Context, req models.SendSms) (string, error) {
	logger := utils.RequestLogger(ctx, "service", "send_sms")

	requestID := uuid.New().String()
	logger.Info().Str("request_id", requestID).Str("phone_number", req.PhoneNumber).Msg("Inserting SMS request")

	entry := models.AddSmsEntryInDb{
		RequestID:   requestID,
		PhoneNumber: req.PhoneNumber,
		Message:     req.Message,
	}
	if err := s.smsDao.InsertSMSRequest(ctx, entry); err != nil {
		return "", err
	}

	if s.processingMode == ProcessingModeDirect {
		if err := s.processAndSend(ctx, requestID); err != nil {
			logger.Error().Err(err).Str("request_id", requestID).Msg("Direct processing failed")
		}
	} else {
		if err := s.publishToKafka(requestID); err != nil {
			logger.Error().Err(err).Str("request_id", requestID).Msg("Kafka publish failed")
		}
	}

	return requestID, nil
}

// HandleSMSFromKafka is called by the Kafka consumer for each incoming SMS event.
func (s *notificationServiceImpl) HandleSMSFromKafka(ctx context.Context, requestID string) error {
	return s.processAndSend(ctx, requestID)
}

// processAndSend fetches the SMS record, checks the blacklist, sends (or marks failed), and updates status.
// Used by both direct mode and the Kafka consumer path.
func (s *notificationServiceImpl) processAndSend(ctx context.Context, requestID string) error {
	logger := utils.RequestLogger(ctx, "service", "process_and_send")

	sms, err := s.smsDao.GetSMSByID(ctx, requestID)
	if err != nil {
		logger.Error().Err(err).Str("request_id", requestID).Msg("SMS record not found")
		return err
	}

	blacklisted, err := s.blacklistDao.IsBlacklisted(ctx, sms.PhoneNumber)
	if err != nil {
		return err
	}

	update := models.UpdateSmsStatusInDb{ID: requestID}
	if blacklisted {
		logger.Warn().Str("phone_number", sms.PhoneNumber).Msg("Number is blacklisted, skipping send")
		update.Status = statusFailed
		update.FailureCode = failureCodeBlacklist
		update.FailureComments = "Phone number is blacklisted"
	} else {
		sendSMS(sms)
		update.Status = statusSuccess
	}

	return s.smsDao.UpdateSMSStatus(ctx, update)
}

func (s *notificationServiceImpl) publishToKafka(requestID string) error {
	payload := models.SendSmsPayload{MessageId: requestID}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	kafkaPayload := models.KafkaPayload{Type: kafkaEventType, Data: data}
	kafkaDao := kafka.GetKafkaDao()
	if kafkaDao == nil {
		return fmt.Errorf("kafka DAO not initialized")
	}
	return kafkaDao.Produce(kafkaPayload)
}

func (s *notificationServiceImpl) GetSMS(ctx context.Context, requestID string) (*models.SMSRequest, error) {
	return s.smsDao.GetSMSByID(ctx, requestID)
}

func (s *notificationServiceImpl) GetBlacklist(ctx context.Context) ([]string, error) {
	return s.blacklistDao.GetAll(ctx)
}

func (s *notificationServiceImpl) AddToBlacklist(ctx context.Context, numbers []string) error {
	return s.blacklistDao.AddNumbers(ctx, numbers)
}

func (s *notificationServiceImpl) RemoveFromBlacklist(ctx context.Context, numbers []string) error {
	return s.blacklistDao.RemoveNumbers(ctx, numbers)
}

func (s *notificationServiceImpl) IsBlacklisted(ctx context.Context, number string) (bool, error) {
	return s.blacklistDao.IsBlacklisted(ctx, number)
}

// sendSMS is a mock — replace with a real SMS gateway client when available.
func sendSMS(sms *models.SMSRequest) {
	logger := utils.ComponentLogger("sms_gateway")
	logger.Info().Str("request_id", sms.ID).Str("phone_number", sms.PhoneNumber).Msg("[MOCK] Sending SMS")
	fmt.Printf("[MOCK SMS] To: %s | Message: %s | RequestID: %s\n", sms.PhoneNumber, sms.Message, sms.ID)
}
