package client

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestDoRequestSendsAppKeyInHeaderOnly(t *testing.T) {
	const secretKey = "fd-test-app-key-secret-value"

	var gotHeader string
	var gotRawQuery string
	var gotPath string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("Fd-App-Key")
		gotRawQuery = r.URL.RawQuery
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":{"items":[]}}`))
	}))
	defer srv.Close()

	c := NewClient(secretKey, "test", WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))

	_, err := c.doRequest(t.Context(), http.MethodPost, "/team/list", map[string]any{"p": 1})
	if err != nil {
		t.Fatalf("doRequest returned unexpected error: %v", err)
	}

	if gotHeader != secretKey {
		t.Errorf("Fd-App-Key header = %q, want %q", gotHeader, secretKey)
	}
	if gotRawQuery != "" {
		t.Errorf("request URL query = %q, want empty (app_key must not be sent in query string)", gotRawQuery)
	}
	if gotPath != "/team/list" {
		t.Errorf("request path = %q, want %q", gotPath, "/team/list")
	}
}

func TestDoRequestRedactsTransportErrorURLs(t *testing.T) {
	const (
		secretKey   = "fd-super-secret-app-key"
		secretQuery = "token=very-sensitive-query-token"
		secretPass  = "super-secret-password"
	)

	t.Run("dial failure", func(t *testing.T) {
		// Reserve and immediately close a local listener so dialing fails deterministically.
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("failed to open listener: %v", err)
		}
		addr := ln.Addr().String()
		_ = ln.Close()

		baseURL := "http://user:" + secretPass + "@" + addr
		c := NewClient(secretKey, "test", WithBaseURL(baseURL))

		_, err = c.doRequest(t.Context(), http.MethodPost, "/team/list?"+secretQuery, nil)
		if err == nil {
			t.Fatal("expected dial error, got nil")
		}
		msg := err.Error()
		for _, leaked := range []string{secretKey, secretQuery, "very-sensitive-query-token", secretPass} {
			if strings.Contains(msg, leaked) {
				t.Errorf("dial error leaked %q in %q", leaked, msg)
			}
		}
		if !strings.Contains(msg, "http://"+addr+"/team/list") {
			t.Errorf("dial error should preserve sanitized host and path, got %q", msg)
		}
	})

	t.Run("timeout", func(t *testing.T) {
		unblock := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-unblock:
			case <-r.Context().Done():
			}
		}))
		defer func() {
			close(unblock)
			srv.Close()
		}()

		httpClient := srv.Client()
		httpClient.Timeout = 30 * time.Millisecond

		c := NewClient(secretKey, "test", WithBaseURL(srv.URL), WithHTTPClient(httpClient))

		_, err := c.doRequest(t.Context(), http.MethodPost, "/team/list?"+secretQuery, nil)
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			var netErr net.Error
			if !errors.As(err, &netErr) || !netErr.Timeout() {
				t.Errorf("expected timeout error, got %v", err)
			}
		}
		msg := err.Error()
		for _, leaked := range []string{secretKey, secretQuery, "very-sensitive-query-token"} {
			if strings.Contains(msg, leaked) {
				t.Errorf("timeout error leaked %q in %q", leaked, msg)
			}
		}
	})

	t.Run("redirect error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/redirected?app_key="+secretKey+"&"+secretQuery, http.StatusFound)
		}))
		defer srv.Close()

		redirectErr := errors.New("redirects disabled")
		httpClient := srv.Client()
		httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
			return redirectErr
		}

		c := NewClient(secretKey, "test", WithBaseURL(srv.URL), WithHTTPClient(httpClient))

		_, err := c.doRequest(t.Context(), http.MethodGet, "/team/list", nil)
		if err == nil {
			t.Fatal("expected redirect error, got nil")
		}
		if !errors.Is(err, redirectErr) {
			t.Errorf("expected wrapped redirect error, got %v", err)
		}
		msg := err.Error()
		for _, leaked := range []string{secretKey, secretQuery, "very-sensitive-query-token"} {
			if strings.Contains(msg, leaked) {
				t.Errorf("redirect error leaked %q in %q", leaked, msg)
			}
		}
	})

	t.Run("malformed URL", func(t *testing.T) {
		baseURL := "http://user:" + secretPass + "@example.com:badport"
		c := NewClient(secretKey, "test", WithBaseURL(baseURL))

		_, err := c.doRequest(t.Context(), http.MethodPost, "/team/list?"+secretQuery, nil)
		if err == nil {
			t.Fatal("expected parse error, got nil")
		}
		msg := err.Error()
		for _, leaked := range []string{secretKey, secretQuery, "very-sensitive-query-token", secretPass} {
			if strings.Contains(msg, leaked) {
				t.Errorf("parse error leaked %q in %q", leaked, msg)
			}
		}
	})

	t.Run("does not mutate original url.Error", func(t *testing.T) {
		origURL := "https://user:" + secretPass + "@api.flashcat.cloud/team/list?app_key=" + secretKey
		orig := &url.Error{
			Op:  "Post",
			URL: origURL,
			Err: errors.New("connection reset"),
		}

		sanitized := sanitizeURLError(orig)
		if orig.URL != origURL {
			t.Errorf("sanitizeURLError mutated original url.Error: got %q, want %q", orig.URL, origURL)
		}
		if sanitized == nil {
			t.Fatal("expected non-nil sanitized error")
		}
		msg := sanitized.Error()
		for _, leaked := range []string{secretKey, secretPass} {
			if strings.Contains(msg, leaked) {
				t.Errorf("sanitized error leaked %q in %q", leaked, msg)
			}
		}
		if !strings.Contains(msg, "https://api.flashcat.cloud/team/list") {
			t.Errorf("sanitized error missing clean URL, got %q", msg)
		}
	})
}
