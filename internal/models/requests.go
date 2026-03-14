package models

type SendSms struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Message     string `json:"message" binding:"required"`
}

type BlacklistRequest struct {
	PhoneNumbers []string `json:"phone_numbers" binding:"required,min=1"`
}

type AddSmsEntryInDb struct {
	RequestID   string
	PhoneNumber string
	Message     string
}

type UpdateSmsStatusInDb struct {
	ID              string
	Status          string
	FailureCode     string
	FailureComments string
}
