package webpush

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	wp "github.com/SherClockHolmes/webpush-go"
	"github.com/zakiverse/zakiverse-api/config"
)

func TestSend(t *testing.T) {
	private, public, err := wp.GenerateVAPIDKeys()
	if err != nil {
		t.Fatal(err)
	}
	browser, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	for status, wantGone := range map[int]bool{http.StatusCreated: false, http.StatusGone: true, http.StatusNotFound: true} {
		var authorization string
		var body []byte
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorization = r.Header.Get("Authorization")
			body, _ = io.ReadAll(r.Body)
			w.WriteHeader(status)
		}))
		defer server.Close()

		client := New(config.ConfigConstant{Outbound: config.ConfigConstantOutbound{WebPush: config.ConfigConstantOutboundWebPush{PublicKey: public, Subject: "https://example.test"}}})
		isGone, err := client.Send(context.Background(), SendParam{
			Endpoint:   server.URL,
			P256dh:     base64.RawURLEncoding.EncodeToString(browser.PublicKey().Bytes()),
			Auth:       base64.RawURLEncoding.EncodeToString([]byte("0123456789abcdef")),
			PrivateKey: private,
			Payload:    []byte("secret news"),
		})
		if err != nil || isGone != wantGone {
			t.Fatalf("status %d: got gone %v, err %v", status, isGone, err)
		}
		if !strings.Contains(authorization, public) {
			t.Errorf("not signed with our key: %q", authorization)
		}
		if len(body) == 0 || strings.Contains(string(body), "secret news") {
			t.Error("the message must arrive, and encrypted")
		}
	}
}

func TestIsEndpoint(t *testing.T) {
	for link, want := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":              true,
		"https://web.push.apple.com/abc":                       true,
		"https://updates.push.services.mozilla.com/wpush/v2/a": true,
		"http://fcm.googleapis.com/fcm/send/abc":               false,
		"https://evilpush.apple.com.example.test/abc":          false,
		"https://notfcm.googleapis.com.test":                   false,
		"https://localhost/abc":                                false,
		"https://fcm.googleapis.com:8443/abc":                  false,
	} {
		if got := IsEndpoint(link); got != want {
			t.Errorf("%s: got %v", link, got)
		}
	}
}
