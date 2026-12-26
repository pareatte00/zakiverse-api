// Package image checks that a link opens as an image. Images are only ever kept
// as links; nothing is downloaded beyond the first bytes.
package image

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	timeout      = 8 * time.Second
	maxRedirects = 5
)

type Client struct {
	client *http.Client
}

func New() *Client {
	return newClient(&http.Transport{
		// No proxy: it would connect for us and skip publicOnly.
		DialContext:         (&net.Dialer{Timeout: timeout, Control: publicOnly}).DialContext,
		TLSHandshakeTimeout: timeout,
		ForceAttemptHTTP2:   true,
	})
}

func newClient(transport http.RoundTripper) *Client {
	return &Client{client: &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return errors.New("too many redirects")
			}
			return requireHTTPS(req.URL)
		},
	}}
}

func (c *Client) Disconnect() {
	c.client.CloseIdleConnections()
}

// Check returns nil when link is an https URL that answers with an image.
func (c *Client) Check(ctx context.Context, link string) error {
	u, err := url.Parse(link)
	if err != nil {
		return err
	}
	if err := requireHTTPS(u); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "image/*")
	// Some image hosts refuse Go's default agent.
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; ImageLinkCheck/1.0)")

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("link answered HTTP %d", resp.StatusCode)
	}
	head, err := io.ReadAll(io.LimitReader(resp.Body, 512))
	if err != nil {
		return err
	}
	if !isImage(head, resp.Header.Get("Content-Type")) {
		return fmt.Errorf("link is not an image: %q", resp.Header.Get("Content-Type"))
	}
	return nil
}

func requireHTTPS(u *url.URL) error {
	// Browsers block http images on an https site.
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return errors.New("not an https link")
	}
	return nil
}

func isImage(head []byte, contentType string) bool {
	if len(head) == 0 {
		return false
	}
	if strings.HasPrefix(http.DetectContentType(head), "image/") {
		return true
	}
	// DetectContentType does not know these two.
	mediaType, _, _ := strings.Cut(strings.ToLower(contentType), ";")
	switch strings.TrimSpace(mediaType) {
	case "image/avif", "image/svg+xml":
		return true
	}
	return false
}

var blocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("2002::/16"),
}

// publicOnly keeps a link from reaching this server or its private network. It
// runs on the resolved address, so a DNS name cannot hide one.
func publicOnly(_, address string, _ syscall.RawConn) error {
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	if !isPublic(ap.Addr()) {
		return errors.New("link points to a private address")
	}
	return nil
}

func isPublic(addr netip.Addr) bool {
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}
	for _, prefix := range blocked {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}
