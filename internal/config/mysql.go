package config

import (
	"sync"

	"github.com/NotificationService/internal/models"
	"github.com/NotificationService/internal/utils"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	mysqlOnce   sync.Once
	mysqlClient *MySQLClient
)

type MySQLClient struct {
	DB *gorm.DB
}

func InitMySQL(appConfig *models.AppConfig) *MySQLClient {
	logger := utils.ComponentLogger("mysql")

	mysqlOnce.Do(func() {
		db, err := gorm.Open(mysql.Open(appConfig.MySQL.DSN), &gorm.Config{})
		if err != nil {
			logger.Fatal().Err(err).Msg("Failed to connect to MySQL")
		}

		if err := db.AutoMigrate(&models.SMSRequest{}); err != nil {
			logger.Fatal().Err(err).Msg("Failed to run MySQL migrations")
		}

		mysqlClient = &MySQLClient{DB: db}
		logger.Info().Msg("MySQL connected and migrations applied")
	})

	return mysqlClient
}

func GetMySQLClient() *MySQLClient {
	return mysqlClient
}
