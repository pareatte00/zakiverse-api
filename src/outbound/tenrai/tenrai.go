// Package tenrai reads anime and characters from a MyAnimeList data API in the
// Jikan v4 format.
package tenrai

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/util/http"
)

const timeout = 15 * time.Second

type Client struct {
	client *http.Client
}

func New(conf config.ConfigConstant) *Client {
	return &Client{
		client: http.MustNew(conf.Outbound.Tenrai.BaseUrl),
	}
}

func (o *Client) Disconnect() {
	o.client.Disconnect()
}

// get reads path into out; found is false when the API answers 404.
func (o *Client) get(ctx context.Context, path string, query url.Values, out any) (found bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := o.client.Get(ctx, out, http.RequestParam{
		Path:   path,
		Query:  query,
		Header: map[string]string{"User-Agent": "AnimeLookup/1.0"},
	})
	if resp != nil && resp.StatusCode == 404 {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// The http client leaves out untouched when the body is not JSON.
	if !strings.Contains(resp.Headers.Get("Content-Type"), "application/json") {
		return false, errors.New("answer is not JSON")
	}
	return true, nil
}

type images struct {
	Jpg struct {
		ImageUrl      string `json:"image_url"`
		LargeImageUrl string `json:"large_image_url"`
	} `json:"jpg"`
}

// url returns the largest picture, or "" for MyAnimeList's "no picture" one.
func (i images) url() string {
	link := i.Jpg.LargeImageUrl
	if link == "" {
		link = i.Jpg.ImageUrl
	}
	if strings.Contains(link, "questionmark") || strings.Contains(link, "apple-touch-icon") {
		return ""
	}
	return link
}

// displayName turns "Lamperouge, Lelouch" into "Lelouch Lamperouge".
func displayName(name string) string {
	last, first, ok := strings.Cut(name, ", ")
	if !ok {
		return name
	}
	return first + " " + last
}
