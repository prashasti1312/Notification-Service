package kafka

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/NotificationService/internal/config"
	"github.com/NotificationService/internal/models"
	"github.com/NotificationService/internal/utils"
	"github.com/confluentinc/confluent-kafka-go/kafka"
)

const (
	topicName         = "notification.send_sms"
	eventTypeSMSReq   = "SMS_REQUEST"
	consumerTimeoutMs = 5000
)

// SMSHandler is implemented by the service layer and injected into the consumer.
// This breaks the import cycle between kafka and repo packages.
type SMSHandler interface {
	HandleSMSFromKafka(ctx context.Context, requestID string) error
}

// KafkaDao defines Kafka producer/consumer operations.
type KafkaDao interface {
	Produce(payload models.KafkaPayload) error
	Consume(handler SMSHandler)
}

type KafkaDaoImpl struct {
	producer *kafka.Producer
	consumer *kafka.Consumer
}

var (
	kafkaInstance *KafkaDaoImpl
	kafkaDaoOnce  sync.Once
)

func NewKafkaDao() *KafkaDaoImpl {
	logger := utils.ComponentLogger("kafka")

	kafkaDaoOnce.Do(func() {
		kafkaConfig := config.GetKafkaClient()
		if kafkaConfig == nil {
			logger.Fatal().Msg("Kafka client not initialized")
		}
		kafkaInstance = &KafkaDaoImpl{
			producer: kafkaConfig.KafkaProducer,
			consumer: kafkaConfig.KafkaConsumer,
		}
		logger.Info().Msg("Kafka DAO initialized")
	})
	return kafkaInstance
}

func GetKafkaDao() *KafkaDaoImpl {
	return kafkaInstance
}

func (k *KafkaDaoImpl) Produce(payload models.KafkaPayload) error {
	logger := utils.KafkaLogger("produce", topicName)

	data, err := json.Marshal(&payload)
	if err != nil {
		logger.Error().Err(err).Msg("Failed to marshal payload")
		return err
	}

	topic := topicName
	err = k.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{Topic: &topic, Partition: kafka.PartitionAny},
		Value:          data,
	}, nil)
	if err != nil {
		logger.Error().Err(err).Str("type", payload.Type).Msg("Failed to produce message")
		return err
	}

	logger.Info().Str("type", payload.Type).Msg("Message produced")
	return nil
}

// Consume starts a blocking loop that reads from Kafka and delegates to the injected SMSHandler.
func (k *KafkaDaoImpl) Consume(handler SMSHandler) {
	logger := utils.KafkaLogger("consume", topicName)
	defer k.consumer.Close()

	k.consumer.SubscribeTopics([]string{topicName}, nil)
	logger.Info().Msg("Kafka consumer started")

	for {
		msg, err := k.consumer.ReadMessage(-1)
		if err != nil {
			logger.Error().Err(err).Msg("Error reading from Kafka")
			continue
		}

		var payload models.KafkaPayload
		if err := json.Unmarshal(msg.Value, &payload); err != nil {
			logger.Error().Err(err).Msg("Failed to unmarshal payload")
			continue
		}

		switch payload.Type {
		case eventTypeSMSReq:
			var smsPayload models.SendSmsPayload
			if err := json.Unmarshal(payload.Data, &smsPayload); err != nil {
				logger.Error().Err(err).Msg("Failed to unmarshal SMS payload")
				continue
			}

			ctx, cancel := context.WithTimeout(context.Background(), time.Duration(consumerTimeoutMs)*time.Millisecond)
			err = handler.HandleSMSFromKafka(ctx, smsPayload.MessageId)
			cancel()

			if err != nil {
				logger.Error().Err(err).Str("message_id", smsPayload.MessageId).Msg("Failed to process SMS")
			} else {
				logger.Info().Str("message_id", smsPayload.MessageId).Msg("SMS processed")
			}

		default:
			logger.Warn().Str("type", payload.Type).Msg("Unknown message type")
		}
	}
}
