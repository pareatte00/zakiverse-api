package image

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

const png = "\x89PNG\r\n\x1a\n rest"

func TestCheck(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(png)) }))
	defer plain.Close()
	mux := http.NewServeMux()
	serve := func(path, contentType, body string) {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", contentType)
			_, _ = w.Write([]byte(body))
		})
	}
	serve("/ok.png", "image/png", png)
	serve("/untyped", "application/octet-stream", png)
	serve("/ok.svg", "image/svg+xml; charset=utf-8", "<svg/>")
	serve("/page", "text/html", "<html>login</html>")
	serve("/page.png", "image/png", "<html>login</html>")
	serve("/empty.png", "image/png", "")
	mux.Handle("/moved", http.RedirectHandler("/ok.png", http.StatusFound))
	mux.Handle("/downgrade", http.RedirectHandler(plain.URL, http.StatusFound))
	mux.Handle("/loop", http.RedirectHandler("/loop", http.StatusFound))
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()

	c := newClient(srv.Client().Transport)
	for link, want := range map[string]bool{
		srv.URL + "/ok.png":          true,
		srv.URL + "/untyped":         true,
		srv.URL + "/ok.svg":          true,
		srv.URL + "/moved":           true,
		srv.URL + "/page":            false,
		srv.URL + "/page.png":        false,
		srv.URL + "/empty.png":       false,
		srv.URL + "/missing":         false,
		srv.URL + "/downgrade":       false,
		srv.URL + "/loop":            false,
		plain.URL:                    false,
		"i.png":                      false,
		"":                           false,
		"data:image/png;base64,AAAA": false,
	} {
		if err := c.Check(context.Background(), link); (err == nil) != want {
			t.Errorf("%q: %v, want ok=%v", link, err, want)
		}
	}

	if err := New().Check(context.Background(), srv.URL+"/ok.png"); err == nil {
		t.Error("the real client reached a loopback address")
	}
}

func TestIsPublic(t *testing.T) {
	for addr, want := range map[string]bool{
		"1.1.1.1": true, "2606:4700::1111": true,
		"127.0.0.1": false, "10.0.0.1": false, "192.168.1.1": false, "172.16.0.1": false,
		"169.254.169.254": false, "100.64.0.1": false, "0.0.0.0": false, "::1": false,
		"fd00::1": false, "fe80::1": false, "::ffff:127.0.0.1": false, "64:ff9b::a00:1": false,
	} {
		if got := isPublic(netip.MustParseAddr(addr)); got != want {
			t.Errorf("%s: public=%v, want %v", addr, got, want)
		}
	}
}
