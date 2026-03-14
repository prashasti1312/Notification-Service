package dao

import (
	"context"
	"errors"
	"sync"

	"github.com/NotificationService/internal/config"
	"github.com/NotificationService/internal/utils"
	"github.com/redis/go-redis/v9"
)

const (
	blacklistedNumbersSet = "blacklisted_numbers_set"
)

// BlacklistDao defines the contract for blacklist cache operations.
type BlacklistDao interface {
	AddNumbers(ctx context.Context, numbers []string) error
	RemoveNumbers(ctx context.Context, numbers []string) error
	IsBlacklisted(ctx context.Context, number string) (bool, error)
	GetAll(ctx context.Context) ([]string, error)
}

type RedisDaoImpl struct {
	client *redis.Client
}

var (
	redisDaoOnce  sync.Once
	redisInstance *RedisDaoImpl
)

func NewRedisDao() *RedisDaoImpl {
	redisDaoOnce.Do(func() {
		redisInstance = &RedisDaoImpl{
			client: config.GetRedisClient().RedisClient,
		}
	})
	return redisInstance
}

func (r *RedisDaoImpl) AddNumbers(ctx context.Context, numbers []string) error {
	logger := utils.DatabaseLogger(ctx, "sadd", blacklistedNumbersSet, "")

	members := make([]interface{}, len(numbers))
	for i, n := range numbers {
		members[i] = n
	}

	if err := r.client.SAdd(ctx, blacklistedNumbersSet, members...).Err(); err != nil {
		logger.Error().Err(err).Msg("Failed to add numbers to blacklist")
		return errors.New("failed to add numbers to blacklist")
	}

	logger.Info().Int("count", len(numbers)).Msg("Numbers added to blacklist")
	return nil
}

func (r *RedisDaoImpl) RemoveNumbers(ctx context.Context, numbers []string) error {
	logger := utils.DatabaseLogger(ctx, "srem", blacklistedNumbersSet, "")

	members := make([]interface{}, len(numbers))
	for i, n := range numbers {
		members[i] = n
	}

	if err := r.client.SRem(ctx, blacklistedNumbersSet, members...).Err(); err != nil {
		logger.Error().Err(err).Msg("Failed to remove numbers from blacklist")
		return errors.New("failed to remove numbers from blacklist")
	}

	logger.Info().Int("count", len(numbers)).Msg("Numbers removed from blacklist")
	return nil
}

func (r *RedisDaoImpl) IsBlacklisted(ctx context.Context, number string) (bool, error) {
	logger := utils.DatabaseLogger(ctx, "sismember", blacklistedNumbersSet, "")

	exists, err := r.client.SIsMember(ctx, blacklistedNumbersSet, number).Result()
	if err != nil {
		logger.Error().Err(err).Str("phone_number", number).Msg("Failed to check blacklist")
		return false, errors.New("failed to check blacklist status")
	}

	logger.Debug().Str("phone_number", number).Bool("blacklisted", exists).Msg("Blacklist check done")
	return exists, nil
}

func (r *RedisDaoImpl) GetAll(ctx context.Context) ([]string, error) {
	logger := utils.DatabaseLogger(ctx, "smembers", blacklistedNumbersSet, "")

	members, err := r.client.SMembers(ctx, blacklistedNumbersSet).Result()
	if err != nil {
		logger.Error().Err(err).Msg("Failed to get blacklisted numbers")
		return nil, errors.New("failed to retrieve blacklisted numbers")
	}

	logger.Info().Int("count", len(members)).Msg("Blacklisted numbers retrieved")
	return members, nil
}
