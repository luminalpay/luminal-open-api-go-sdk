package openapisdk_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	openapisdk "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

func TestLocalDateTimeAcceptsSandboxTimestampForms(t *testing.T) {
	cases := []struct {
		name string
		json string
		want openapisdk.LocalDateTime
	}{
		{name: "epoch milliseconds", json: `{"value":1712345678000}`, want: "2024-04-05T19:34:38"},
		{name: "string", json: `{"value":"2026-07-21T12:34:56Z"}`, want: "2026-07-21T12:34:56Z"},
		{name: "null", json: `{"value":null}`, want: ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var got struct {
				Value openapisdk.LocalDateTime `json:"value"`
			}
			if err := json.Unmarshal([]byte(testCase.json), &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if got.Value != testCase.want {
				t.Fatalf("LocalDateTime = %q, want %q", got.Value, testCase.want)
			}
		})
	}
}

func TestSensitiveModelsDoNotExposeSecretsInStringForms(t *testing.T) {
	tests := []struct {
		name   string
		value  any
		secret []string
	}{
		{
			name:   "oauth token",
			value:  openapisdk.OAuth2Token{AccessToken: "access-secret", RefreshToken: "refresh-secret"},
			secret: []string{"access-secret", "refresh-secret"},
		},
		{
			name:   "refresh request",
			value:  openapisdk.RefreshTokenRequest{RefreshToken: "refresh-secret"},
			secret: []string{"refresh-secret"},
		},
		{
			name:   "card cvv",
			value:  openapisdk.CardCvvResponse{CardNo: "card-secret", CVV: "cvv-secret", ExpiryDate: "expiry-secret"},
			secret: []string{"card-secret", "cvv-secret", "expiry-secret"},
		},
		{
			name:   "webhook event",
			value:  openapisdk.NewWebhookEvent(openapisdk.WebhookEventTypeCardStatus, "event-1", []byte("raw-secret"), "signature-secret", "payload-secret"),
			secret: []string{"raw-secret", "signature-secret", "payload-secret"},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			for _, formatted := range []string{fmt.Sprint(testCase.value), fmt.Sprintf("%#v", testCase.value)} {
				for _, secret := range testCase.secret {
					if strings.Contains(formatted, secret) {
						t.Fatalf("formatted value %q contains secret %q", formatted, secret)
					}
				}
			}
		})
	}
}
