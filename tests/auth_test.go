package openapisdk_test

import (
	"context"
	"encoding/base64"
	"fmt"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthAPIGetToken(t *testing.T) {
	auth := "Basic " + base64.StdEncoding.EncodeToString([]byte("app-id:app-secret"))
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/auth/token",
		authorization: auth,
		responseData:  `{"accessToken":"access","refreshToken":"refresh","tokenType":"Bearer"}`,
	})
	token, err := client.Auth().GetToken(context.Background(), "app-id", "app-secret")
	if err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if token.AccessToken != "access" || token.RefreshToken != "refresh" {
		t.Fatalf("token = %#v", token)
	}
}

func TestAuthAPIRefreshToken(t *testing.T) {
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/auth/refresh-token",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, RefreshTokenRequest{RefreshToken: "refresh"}),
		responseData:  `{"accessToken":"new-access"}`,
	})
	token, err := client.WithBearerToken("access").Auth().RefreshToken(context.Background(), "refresh")
	if err != nil {
		t.Fatalf("RefreshToken: %v", err)
	}
	if token.AccessToken != "new-access" {
		t.Fatalf("access token = %q", token.AccessToken)
	}
}

func TestAuthAPILogout(t *testing.T) {
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/auth/logout",
		authorization: "Bearer access",
		responseData:  "true",
	})
	loggedOut, err := client.WithBearerToken("access").Auth().Logout(context.Background())
	if err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if !loggedOut {
		t.Fatal("Logout = false, want true")
	}
}

func TestAuthAPIRejectsWhitespaceCredentials(t *testing.T) {
	client, err := NewClient("http://127.0.0.1")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.Auth().GetToken(context.Background(), " ", "secret"); err == nil {
		t.Fatal("GetToken error = nil, want blank credential error")
	}
	if _, err := client.Auth().RefreshToken(context.Background(), "\t"); err == nil {
		t.Fatal("RefreshToken error = nil, want blank token error")
	}
}

func TestClientRefreshesTokenWhenItNeedsRefresh(t *testing.T) {
	var tokenCalls, refreshCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/open-api/v1/auth/token":
			tokenCalls++
			accessToken := "initial"
			expiresTime := time.Now().Add(time.Second).Unix()
			if tokenCalls > 1 {
				accessToken = "refreshed"
				expiresTime = time.Now().Add(time.Hour).Unix()
			}
			_, _ = fmt.Fprintf(w, `{"code":0,"msg":"ok","data":{"accessToken":%q,"refreshToken":"refresh","expiresTime":%d}}`, accessToken, expiresTime)
		case "/open-api/v1/auth/refresh-token":
			refreshCalls++
			_, _ = fmt.Fprintf(w, `{"code":0,"msg":"ok","data":{"accessToken":"refreshed","refreshToken":"refresh","expiresTime":%d}}`, time.Now().Add(time.Hour).UnixMilli())
		case "/open-api/v1/auth/logout":
			want := "Bearer initial"
			if tokenCalls > 1 {
				want = "Bearer refreshed"
			}
			if got := r.Header.Get("Authorization"); got != want {
				t.Errorf("Authorization = %q, want %q", got, want)
			}
			_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client = client.WithAppCredentials("app-id", "app-secret")
	if _, err = client.Auth().Logout(context.Background()); err != nil {
		t.Fatalf("first Logout: %v", err)
	}
	time.Sleep(600 * time.Millisecond)
	if _, err = client.Auth().Logout(context.Background()); err != nil {
		t.Fatalf("second Logout: %v", err)
	}
	if tokenCalls != 2 {
		t.Fatalf("token calls = %d, want 2", tokenCalls)
	}
	if refreshCalls != 0 {
		t.Fatalf("refresh calls = %d, want 0", refreshCalls)
	}
}

func TestClientSharesCookiesAcrossAuthRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/open-api/v1/auth/token":
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "sandbox", Path: "/", HttpOnly: true})
			_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":{"accessToken":"access"}}`)
		case "/open-api/v1/auth/logout":
			cookie, err := r.Cookie("session")
			if err != nil || cookie.Value != "sandbox" {
				t.Errorf("session cookie = %#v, err = %v", cookie, err)
			}
			_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err = client.Auth().GetToken(context.Background(), "app-id", "app-secret"); err != nil {
		t.Fatalf("GetToken: %v", err)
	}
	if _, err = client.Auth().Logout(context.Background()); err != nil {
		t.Fatalf("Logout: %v", err)
	}
}

func TestClientRetriesUnauthorizedWithOriginalBody(t *testing.T) {
	for _, businessUnauthorized := range []bool{false, true} {
		name := "http"
		if businessUnauthorized {
			name = "business"
		}
		t.Run(name, func(t *testing.T) {
			request := CardBinsRequest{PageNo: 1, PageSize: 10, AreaCode: "US"}
			wantBody := string(canonicalTestBody(t, request))
			var tokenCalls, endpointCalls int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/open-api/v1/auth/token":
					tokenCalls++
					_, _ = fmt.Fprintf(w, `{"code":0,"msg":"ok","data":{"accessToken":"access-%d"}}`, tokenCalls)
				case "/open-api/v1/cards/bins":
					endpointCalls++
					body, err := io.ReadAll(r.Body)
					if err != nil {
						t.Errorf("read body: %v", err)
					}
					if string(body) != wantBody {
						t.Errorf("body = %s, want %s", body, wantBody)
					}
					if got, want := r.Header.Get("Authorization"), fmt.Sprintf("Bearer access-%d", tokenCalls); got != want {
						t.Errorf("Authorization = %q, want %q", got, want)
					}
					if endpointCalls == 1 {
						if businessUnauthorized {
							_, _ = fmt.Fprint(w, `{"code":401,"msg":"unauthorized","data":null}`)
						} else {
							w.WriteHeader(http.StatusUnauthorized)
						}
						return
					}
					_, _ = fmt.Fprint(w, `{"code":0,"msg":"ok","data":{"total":0,"list":[]}}`)
				default:
					http.NotFound(w, r)
				}
			}))
			t.Cleanup(server.Close)

			client, err := NewClient(server.URL)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			configuredClient, configErr := client.WithAppCredentials("app-id", "app-secret").WithAuthRetryCount(1)
			if configErr != nil {
				t.Fatalf("WithAuthRetryCount: %v", configErr)
			}
			if _, err = configuredClient.Cards().Bins(context.Background(), request); err != nil {
				t.Fatalf("Bins: %v", err)
			}
			if tokenCalls != 3 || endpointCalls != 2 {
				t.Fatalf("calls = token:%d endpoint:%d, want token:3 endpoint:2", tokenCalls, endpointCalls)
			}
		})
	}
}
