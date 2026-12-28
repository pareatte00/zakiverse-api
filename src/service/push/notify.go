package push

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/cst"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/logger"
	webpush "github.com/zakiverse/zakiverse-api/src/outbound/web_push"
)

const (
	notifyTimeout = time.Minute
	atOnce        = 8
)

// Message is what the service worker of the website shows.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	// Image is the art beside the text.
	Image string `json:"image,omitempty"`
	// URL is the page a tap opens.
	URL string `json:"url"`
	// Tag replaces an older message with the same one.
	Tag string `json:"tag,omitempty"`
}

// Notify sends a message to every phone and browser that asked for them, but not
// to exceptUserID. It returns at once: nothing waits for a notification.
func (s *Service) Notify(exceptUserID *uuid.UUID, message Message) {
	if !s.isEnabled() {
		return
	}
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("Push notification panic", logger.Field("panic", rec))
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), notifyTimeout)
		defer cancel()
		s.notify(ctx, exceptUserID, message)
	}()
}

func (s *Service) notify(ctx context.Context, exceptUserID *uuid.UUID, message Message) {
	payload, err := json.Marshal(message)
	if err != nil {
		logger.Error("Push notification failed", logger.Field(cst.LoggerKeyError, err))
		return
	}
	subscriptions, err := s.repository.PushSubscription.FindAll(ctx, exceptUserID)
	if err != nil {
		logger.Error("Push notification failed", logger.Field(cst.LoggerKeyError, err))
		return
	}

	var wait sync.WaitGroup
	slots := make(chan struct{}, atOnce)
	for _, subscription := range subscriptions {
		slots <- struct{}{}
		wait.Go(func() {
			defer func() { <-slots }()
			s.send(ctx, subscription, payload)
		})
	}
	wait.Wait()
}

func (s *Service) send(ctx context.Context, subscription modelx.PushSubscription, payload []byte) {
	isGone, err := s.outbound.WebPush.Send(ctx, webpush.SendParam{
		Endpoint:   subscription.Endpoint,
		P256dh:     subscription.P256dh,
		Auth:       subscription.Auth,
		PrivateKey: s.credential.WebPushPrivateKey,
		Payload:    payload,
	})
	if err != nil {
		logger.Error("Push notification failed", logger.Field(cst.LoggerKeyError, err))
		return
	}
	if !isGone {
		return
	}
	if err := s.repository.PushSubscription.DeleteOne(ctx, subscription.Endpoint); err != nil {
		logger.Error("Push subscription not removed", logger.Field(cst.LoggerKeyError, err))
	}
}
