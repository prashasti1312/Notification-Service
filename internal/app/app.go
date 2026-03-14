package app

import (
	"github.com/NotificationService/internal/config"
	"github.com/NotificationService/internal/dao"
	"github.com/NotificationService/internal/kafka"
	"github.com/NotificationService/internal/models"
	"github.com/NotificationService/internal/repo"
	"github.com/NotificationService/internal/utils"
)

func NewApp(appConfig models.AppConfig) {
	logger := utils.ComponentLogger("app")

	logger.Info().Msg("Starting application initialization")

	config.InitMySQL(&appConfig)
	config.NewRedisCache(&appConfig)

	smsDao := dao.NewMySQLDao()
	blacklistDao := dao.NewRedisDao()

	serviceInstance := repo.NewNotificationService(smsDao, blacklistDao, appConfig.ProcessingMode)
	repo.SetNotificationServiceInstance(serviceInstance)

	// NewNotificationService normalizes anything non-"direct" to "kafka".
	// Read the effective mode back from the constant to stay consistent.
	if appConfig.ProcessingMode != repo.ProcessingModeDirect {
		kafkaClient := config.NewKafkaClient(&appConfig)
		if kafkaClient == nil {
			logger.Fatal().Msg("Failed to initialize Kafka client")
		}

		kafkaDao := kafka.NewKafkaDao()
		go func() {
			logger.Info().Msg("Starting Kafka consumer")
			kafkaDao.Consume(serviceInstance)
		}()
	}

	logger.Info().Str("processing_mode", appConfig.ProcessingMode).Msg("Application initialized")
}
