package models

import "time"

type SMSRequest struct {
	ID              string    `json:"id" gorm:"column:id;primaryKey"`
	PhoneNumber     string    `json:"phone_number" gorm:"column:phone_number"`
	Message         string    `json:"message" gorm:"column:message"`
	Status          string    `json:"status" gorm:"column:status"`
	FailureCode     string    `json:"failure_code" gorm:"column:failure_code"`
	FailureComments string    `json:"failure_comments" gorm:"column:failure_comments"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"column:updated_at;autoUpdateTime"`
}

func (SMSRequest) TableName() string {
	return "sms_requests"
}
