package models

import "encoding/json"

type KafkaPayload struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type SendSmsPayload struct {
	MessageId string `json:"message_id"`
}
