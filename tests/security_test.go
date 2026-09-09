package openapisdk_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

func TestClientRejectsOversizedResponseByDefault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, strings.Repeat("x", int(DefaultMaxResponseBodyBytes)+1))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.WithBearerToken("token").Auth().Logout(context.Background())
	if err == nil {
		t.Fatal("Logout error = nil, want oversized-response error")
	}
	if !errors.Is(err, ErrResponseBodyTooLarge) {
		t.Fatalf("error = %v, want ErrResponseBodyTooLarge", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if len(apiErr.Body) != int(DefaultMaxResponseBodyBytes) {
		t.Fatalf("APIError.Body length = %d, want retained limited body", len(apiErr.Body))
	}
}

func TestClientCanConfigureResponseLimitAndErrorBodyRetention(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "123456789")
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client, err = client.WithMaxResponseBodyBytes(8)
	if err != nil {
		t.Fatalf("WithMaxResponseBodyBytes: %v", err)
	}
	_, err = client.WithErrorBody(true).WithBearerToken("token").Auth().Logout(context.Background())
	if err == nil {
		t.Fatal("Logout error = nil, want oversized-response error")
	}
	if !errors.Is(err, ErrResponseBodyTooLarge) {
		t.Fatalf("error = %v, want ErrResponseBodyTooLarge", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if got, want := string(apiErr.Body), "12345678"; got != want {
		t.Fatalf("APIError.Body = %q, want %q", got, want)
	}
}

func TestClientRetainsErrorBodyByDefaultAndCanDisableIt(t *testing.T) {
	const failedResponse = `{"code":1001,"msg":"failed","data":{"cvv":"secret"}}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, failedResponse)
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.WithBearerToken("token").Auth().Logout(context.Background())
	if err == nil {
		t.Fatal("Logout error = nil, want business error")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if !strings.Contains(string(apiErr.Body), `"cvv":"secret"`) {
		t.Fatalf("APIError.Body = %q, want retained response body", apiErr.Body)
	}

	_, err = client.WithErrorBody(false).WithBearerToken("token").Auth().Logout(context.Background())
	if err == nil {
		t.Fatal("Logout error = nil, want business error")
	}
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if len(apiErr.Body) != 0 {
		t.Fatalf("APIError.Body length = %d, want 0 when disabled", len(apiErr.Body))
	}
}

func TestClientRejectsRedirectsByDefault(t *testing.T) {
	var targetCalls int
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetCalls++
		_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":true}`)
	}))
	t.Cleanup(target.Close)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	t.Cleanup(redirect.Close)

	client, err := NewClient(redirect.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.WithBearerToken("token").Auth().Logout(context.Background())
	if err == nil {
		t.Fatal("Logout error = nil, want redirect error")
	}
	if targetCalls != 0 {
		t.Fatalf("redirect target calls = %d, want 0", targetCalls)
	}
}

func TestClientNormalizesLanguageLikeJavaSDK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Accept-Language"), "en"; got != want {
			t.Fatalf("Accept-Language = %q, want %q", got, want)
		}
		_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":true}`)
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client, err = client.WithLanguage("fr-FR")
	if err != nil {
		t.Fatalf("WithLanguage: %v", err)
	}
	if _, err = client.WithBearerToken("token").Auth().Logout(context.Background()); err != nil {
		t.Fatalf("Logout: %v", err)
	}
}

func TestClientRejectsBaseURLQueryAndFragment(t *testing.T) {
	for _, baseURL := range []string{"https://example.com/api?tenant=1", "https://example.com/api#fragment"} {
		t.Run(baseURL, func(t *testing.T) {
			if _, err := NewClient(baseURL); err == nil {
				t.Fatal("NewClient error = nil, want validation error")
			}
		})
	}
}

func TestClientTreatsOnlyHTTP200AsSuccess(t *testing.T) {
	for _, status := range []int{http.StatusCreated, http.StatusNoContent} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				if status != http.StatusNoContent {
					_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":true}`)
				}
			}))
			t.Cleanup(server.Close)

			client, err := NewClient(server.URL)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			_, err = client.WithBearerToken("token").Auth().Logout(context.Background())
			if err == nil {
				t.Fatalf("Logout error = nil, want HTTP %d error", status)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error type = %T, want *APIError", err)
			}
			if apiErr.HTTPStatus != status {
				t.Fatalf("HTTPStatus = %d, want %d", apiErr.HTTPStatus, status)
			}
		})
	}
}

func TestClientHTTPLoggingIsEnabledByDefault(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":true}`)
	}))
	t.Cleanup(server.Close)

	logger, logs := newZapSlogLogger(t)
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client = client.WithLogger(logger).WithBearerToken("secret-token")
	if _, err = client.Auth().Logout(context.Background()); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if text := observedLogText(logs); !strings.Contains(text, "openapi request") || !strings.Contains(text, "openapi response") {
		t.Fatalf("default HTTP logs = %q, want request and response", text)
	}
}

func TestClientHTTPLoggingRedactsSensitiveHeadersAndJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/open-api/v1/auth/refresh-token":
			_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":{"accessToken":"response-access-secret","refreshToken":"response-refresh-secret","appSecret":"response-app-secret","verifyCode":"response-otp-secret","nested":{"cvv":"response-cvv-secret","cardNo":"response-card-secret","cardNumber":"response-card-number-secret"}}}`)
		case "/open-api/v1/cards/issue":
			_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":1}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	logger, logs := newZapSlogLogger(t)
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client = client.
		WithLogger(logger).
		WithHTTPLoggingEnabled(true).
		WithBearerToken("bearer-secret")
	if _, err = client.Auth().RefreshToken(context.Background(), "request-refresh-secret"); err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if _, err = client.Cards().Issue(context.Background(), IssueCardRequest{CardBinID: 1}, "signature-secret"); err != nil {
		t.Fatalf("Issue: %v", err)
	}

	text := observedLogText(logs)
	for _, secret := range []string{
		"bearer-secret", "request-refresh-secret", "response-access-secret", "response-refresh-secret",
		"response-app-secret", "response-otp-secret", "response-cvv-secret", "response-card-secret", "response-card-number-secret",
		"signature-secret",
	} {
		if strings.Contains(text, secret) {
			t.Fatalf("HTTP logs contain secret %q: %s", secret, text)
		}
	}
	if !strings.Contains(text, "<redacted>") {
		t.Fatalf("HTTP logs = %q, want redaction marker", text)
	}
}

func TestClientHTTPLoggingDoesNotPrintNonJSONBodies(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, "not-json")
	}))
	t.Cleanup(server.Close)

	logger, logs := newZapSlogLogger(t)
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client = client.
		WithLogger(logger).
		WithHTTPLoggingEnabled(true).
		WithBearerToken("token")
	_, _ = client.Auth().Logout(context.Background())

	text := observedLogText(logs)
	if strings.Contains(text, "not-json") || !strings.Contains(text, "<non-json 8 bytes>") {
		t.Fatalf("HTTP logs = %q, want only non-JSON length marker", text)
	}
}

func TestParseWebhookRejectsOversizedBody(t *testing.T) {
	privateKey := generateWebhookKey(t)
	body := []byte(`{"memberCardId":"12","status":"SUCCESS"}`)
	signature, err := Sign(body, privateKey)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	_, err = ParseWebhookWithMaxBodyBytes(string(WebhookEventTypeCardStatus), "event-1", body, signature, &privateKey.PublicKey, len(body)-1)
	if err == nil {
		t.Fatal("ParseWebhookWithMaxBodyBytes error = nil, want oversized-body error")
	}
	if !errors.Is(err, ErrWebhookBodyTooLarge) {
		t.Fatalf("error = %v, want ErrWebhookBodyTooLarge", err)
	}
}
