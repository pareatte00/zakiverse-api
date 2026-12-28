// Package webpush sends notifications to browsers and phones through the push
// service each browser named when the player allowed them.
package webpush

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	wp "github.com/SherClockHolmes/webpush-go"
	"github.com/zakiverse/zakiverse-api/config"
)

const (
	timeout = 10 * time.Second
	// A phone that is off for longer does not need old news.
	keepSeconds = 24 * 60 * 60
)

// The push services of Chrome and Android, Firefox, Safari and iPhone, and Edge.
var hosts = []string{"fcm.googleapis.com", "push.services.mozilla.com", "push.apple.com", "notify.windows.com"}

type Client struct {
	client    *http.Client
	publicKey string
	subject   string
}

func New(conf config.ConfigConstant) *Client {
	return &Client{
		client:    &http.Client{Timeout: timeout},
		publicKey: conf.Outbound.WebPush.PublicKey,
		subject:   conf.Outbound.WebPush.Subject,
	}
}

func (c *Client) Disconnect() {
	c.client.CloseIdleConnections()
}

type SendParam struct {
	Endpoint   string
	P256dh     string
	Auth       string
	PrivateKey string
	Payload    []byte
}

// Send delivers one message. isGone is true when the browser no longer wants any.
func (c *Client) Send(ctx context.Context, param SendParam) (isGone bool, err error) {
	resp, err := wp.SendNotificationWithContext(ctx, param.Payload, &wp.Subscription{
		Endpoint: param.Endpoint,
		Keys:     wp.Keys{P256dh: param.P256dh, Auth: param.Auth},
	}, &wp.Options{
		HTTPClient:      c.client,
		Subscriber:      c.subject,
		VAPIDPublicKey:  c.publicKey,
		VAPIDPrivateKey: param.PrivateKey,
		TTL:             keepSeconds,
		Urgency:         wp.UrgencyNormal,
	})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return true, nil
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return false, fmt.Errorf("push service answered %d", resp.StatusCode)
	}
	return false, nil
}

// IsEndpoint tells if a link is one of a known push service. The server calls
// it, so it must not be just any address a player sends.
func IsEndpoint(link string) bool {
	parsed, err := url.Parse(link)
	if err != nil || parsed.Scheme != "https" || parsed.Port() != "" {
		return false
	}
	for _, host := range hosts {
		if parsed.Hostname() == host || strings.HasSuffix(parsed.Hostname(), "."+host) {
			return true
		}
	}
	return false
}
