package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/TrungNguyen248/pixpaw-be/internal/entity"
	"github.com/redis/go-redis/v9"
)

type CheckoutRepository interface {
	SaveSession(ctx context.Context, session *entity.CheckoutSession, ttl time.Duration) error
	GetSession(ctx context.Context, sessionID string) (*entity.CheckoutSession, error)
}

type checkoutRepository struct {
	rdb *redis.Client
}

func NewCheckoutRepository(rdb *redis.Client) CheckoutRepository {
	return &checkoutRepository{rdb: rdb}
}

func (r *checkoutRepository) SaveSession(ctx context.Context, session *entity.CheckoutSession, ttl time.Duration) error {
	data, err := json.Marshal(session)
	if err != nil {
		return err
	}
	// Key format: checkout:{session_id}
	return r.rdb.Set(ctx, "checkout:"+session.SessionID, data, ttl).Err()
}

func (r *checkoutRepository) GetSession(ctx context.Context, sessionID string) (*entity.CheckoutSession, error) {
	val, err := r.rdb.Get(ctx, "checkout:"+sessionID).Result()
	if err == redis.Nil {
		return nil, errors.New("session not found or expired")
	}
	if err != nil {
		return nil, err
	}

	var session entity.CheckoutSession
	if err := json.Unmarshal([]byte(val), &session); err != nil {
		return nil, err
	}
	return &session, nil
}