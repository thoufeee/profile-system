package services

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/thoufeee/common-system/nats"
	"github.com/thoufeee/profile-system/repository"
)

type EventHandler interface {
	HandleEvent(ctx context.Context, event nats.Event) error
}

// nats consumer  model
type NATSConsumerService struct {
	Client  *nats.Client
	Handler EventHandler
	Store   *repository.GormIdempotencyStore
	Logger  *slog.Logger

	wg sync.WaitGroup
}

// for nats consumer
func NewNATSConsumerService(
	client *nats.Client,
	handler EventHandler,
	store *repository.GormIdempotencyStore,
	logger *slog.Logger,
) *NATSConsumerService {
	return &NATSConsumerService{
		Client:  client,
		Handler: handler,
		Store:   store,
		Logger:  logger,
	}
}

// to start the consumer
func (s *NATSConsumerService) Start(
	ctx context.Context,
	stream string,
) error {
	if s.Client == nil || s.Handler == nil || s.Store == nil {
		return fmt.Errorf("NATS client, handler and idempotency store are required")
	}

	consumers := []nats.ConsumerConfig{
		{
			Stream:        stream,
			Durable:       "profile-user-created",
			Subject:       nats.SubjectUserCreated,
			Source:        "profile-service",
			MaxDeliver:    5,
			AckWait:       30 * time.Second,
			MaxAckPending: 100,
			RetryDelay:    5 * time.Second,
			Store:         s.Store,
		},
		{
			Stream:        stream,
			Durable:       "profile-trainer-registered",
			Subject:       nats.SubjectTrainerRegistered,
			Source:        "profile-service",
			MaxDeliver:    5,
			AckWait:       30 * time.Second,
			MaxAckPending: 100,
			RetryDelay:    5 * time.Second,
			Store:         s.Store,
		},
	}

	// Create consumers before starting background processing
	for _, cfg := range consumers {
		if err := s.Client.CreateConsumer(cfg, s.Logger); err != nil {
			return fmt.Errorf(
				"create consumer %s: %w",
				cfg.Durable,
				err,
			)
		}

		s.Logger.Info(
			"JetStream consumer created",
			"durable", cfg.Durable,
			"subject", cfg.Subject,
		)
	}

	// Start consuming events
	for _, cfg := range consumers {
		consumerConfig := cfg

		s.wg.Add(1)

		go func() {
			defer s.wg.Done()

			for {
				// Stop if the application is shutting down
				if ctx.Err() != nil {
					return
				}

				err := s.Client.Consume(
					ctx,
					consumerConfig,
					s.Handler.HandleEvent,
					s.Logger,
				)

				// Normal shutdown
				if ctx.Err() != nil {
					return
				}

				if err != nil {
					s.Logger.Error(
						"NATS consumer failed; retrying",
						"durable", consumerConfig.Durable,
						"error", err,
					)
				} else {
					s.Logger.Warn(
						"NATS consumer stopped unexpectedly",
						"durable", consumerConfig.Durable,
					)
				}

				// Wait before restarting
				timer := time.NewTimer(5 * time.Second)

				select {
				case <-ctx.Done():
					timer.Stop()
					return

				case <-timer.C:
					s.Logger.Info(
						"restarting NATS consumer",
						"durable", consumerConfig.Durable,
					)
				}
			}
		}()

	}

	return nil
}

// waiting consumer
func (s *NATSConsumerService) Wait(ctx context.Context) error {
	done := make(chan struct{})

	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		s.Logger.Info("all NATS consumers stopped")
		return nil

	case <-ctx.Done():
		return fmt.Errorf("timed out waiting for NATS consumers: %w", ctx.Err())
	}
}
