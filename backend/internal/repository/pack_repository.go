package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const packsKey = "pack_calculator:pack_sizes"

type PackRepository interface {
	GetPackSizes(ctx context.Context) ([]int, error)
	SetPackSizes(ctx context.Context, sizes []int) error
}

type redisPackRepository struct {
	client       *redis.Client
	defaultSizes []int
}

func NewRedisPackRepository(client *redis.Client, defaultSizes []int) PackRepository {
	return &redisPackRepository{
		client:       client,
		defaultSizes: defaultSizes,
	}
}

// GetPackSizes retrieves the current pack sizes from Redis.
// If the key does not exist yet, it seeds the defaults and returns them.
func (r *redisPackRepository) GetPackSizes(ctx context.Context) ([]int, error) {
	val, err := r.client.Get(ctx, packsKey).Result()

	if errors.Is(err, redis.Nil) {
		// First run — persist the defaults so subsequent reads are consistent.
		if seedErr := r.SetPackSizes(ctx, r.defaultSizes); seedErr != nil {
			return nil, fmt.Errorf("repository: seeding defaults: %w", seedErr)
		}
		return r.defaultSizes, nil
	}

	if err != nil {
		return nil, fmt.Errorf("repository: redis GET: %w", err)
	}

	var sizes []int
	if err := json.Unmarshal([]byte(val), &sizes); err != nil {
		return nil, fmt.Errorf("repository: unmarshal pack sizes: %w", err)
	}

	return sizes, nil
}

// SetPackSizes persists the given pack sizes to Redis.
func (r *redisPackRepository) SetPackSizes(ctx context.Context, sizes []int) error {
	data, err := json.Marshal(sizes)
	if err != nil {
		return fmt.Errorf("repository: marshal pack sizes: %w", err)
	}

	if err := r.client.Set(ctx, packsKey, data, 0).Err(); err != nil {
		return fmt.Errorf("repository: redis SET: %w", err)
	}

	return nil
}
