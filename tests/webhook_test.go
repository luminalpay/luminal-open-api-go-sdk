package openapisdk_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"testing"

	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

const sandboxWebhookPublicKeyPEM = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAxD4ii20YBI2JwPIfXaXy
PHA1aL1p545F9zvQRPUXvvepkkgI4Pxh1eS4qTx17OVstFGamh5mjeI+3Lu2du7
DNIwM1p2Dl12OkEH2RtGi4H4jcRf9wNJCXCMt6b3bwEW3osYqW8HDusDMYYjBvA
aWw9Vv2/uvVNDz39ntVca7T54Hjml5tsP/fpYERO3vvB9yAlmfIISOD5Ggf335i
dL6m/ALAs1bAdiGxKIoHb6sMb76Iw18clbDlLDaPqyeUXNR9YKZuZvts+AOlp9f
IMSJAuW8HmSm03fxBMyfKPsFu8AoeS74yM1QdEkOrgFB+dNoREyV0p0YXPZ3vDl
dZnUIXQIDAQAB
-----END PUBLIC KEY-----`

func TestLoadsSandboxWebhookPublicKey(t *testing.T) {
	publicKey, err := ReadPublicKey(sandboxWebhookPublicKeyPEM)
	if err != nil {
		t.Fatalf("ReadPublicKey: %v", err)
	}
	if publicKey.Size() != 256 || publicKey.E != 65537 {
		t.Fatalf("public key = %d bytes, exponent %d", publicKey.Size(), publicKey.E)
	}
}

func TestParseWebhookSupportsEveryEventType(t *testing.T) {
	privateKey := generateWebhookKey(t)
	cases := []struct {
		name      string
		eventType WebhookEventType
		body      string
		check     func(t *testing.T, payload any)
	}{
		{
			name:      "card transactions",
			eventType: WebhookEventTypeCardTransactions,
			body:      `{"memberCardId":"12","orderNo":"order-1","tradeAmount":10.25,"direction":"TRANSFER_IN"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(TransactionWebhook)
				if !ok || value.MemberCardID != "12" || value.OrderNo != "order-1" || value.Direction != "TRANSFER_IN" {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "card status",
			eventType: WebhookEventTypeCardStatus,
			body:      `{"memberCardId":"12","cardStatus":"ACTIVE","memberNo":"member-1"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(CardStatusWebhook)
				if !ok || value.MemberCardID != "12" || value.CardStatus != "ACTIVE" {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "card open status",
			eventType: WebhookEventTypeCardOpenStatus,
			body:      `{"cardApplyTaskId":88,"memberId":7,"list":[{"memberCardId":12,"cardStatus":"ACTIVE"}]}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(CardOpenStatusWebhook)
				if !ok || value.CardApplyTaskID != 88 || len(value.List) != 1 || value.List[0].MemberCardID != 12 {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "shared account open status",
			eventType: WebhookEventTypeSharedAccountOpenStatus,
			body:      `{"sharedAccountOperationRecordId":21,"memberNo":7,"memberSharedAccountId":9,"status":"SUCCESS"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(SharedAccountOpenStatusWebhook)
				if !ok || value.MemberSharedAccountID != 9 || value.Status != "SUCCESS" {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "shared account fund transactions",
			eventType: WebhookEventTypeSharedAccountFundTransactions,
			body:      `{"sharedAccountTransactionId":"tx-2","memberSharedAccountId":"9","status":"SUCCESS"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(TransactionWebhook)
				if !ok || value.SharedAccountTransactionID != "tx-2" || value.MemberSharedAccountID != "9" {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rawBody := []byte(testCase.body)
			signature, err := Sign(rawBody, privateKey)
			if err != nil {
				t.Fatalf("Sign: %v", err)
			}
			event, err := ParseWebhook(string(testCase.eventType), "event-1", rawBody, signature, &privateKey.PublicKey)
			if err != nil {
				t.Fatalf("ParseWebhook: %v", err)
			}
			if event.Type != testCase.eventType || event.EventID != "event-1" || event.RawBodyUTF8() != testCase.body {
				t.Fatalf("event = %#v", event)
			}
			testCase.check(t, event.Payload)
			copyOfBody := event.RawBodyCopy()
			copyOfBody[0] = 'X'
			if event.RawBody[0] == 'X' {
				t.Fatal("RawBodyCopy is not defensive")
			}
		})
	}
}

func TestParseWebhookWithPEMAndTextVerification(t *testing.T) {
	privateKey := generateWebhookKey(t)
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})
	body := `{"memberCardId":"12","cardStatus":"ACTIVE"}`
	signature, err := Sign([]byte(body), privateKey)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if !VerifyWebhookText(body, signature, &privateKey.PublicKey) {
		t.Fatal("VerifyWebhookText = false, want true")
	}
	event, err := ParseWebhookWithPublicKeyPEM(string(WebhookEventTypeCardStatus), "event-2", []byte(body), signature, string(publicPEM))
	if err != nil {
		t.Fatalf("ParseWebhookWithPublicKeyPEM: %v", err)
	}
	if _, ok := event.Payload.(CardStatusWebhook); !ok {
		t.Fatalf("payload type = %T", event.Payload)
	}
}

func TestParseWebhookRejectsInvalidInput(t *testing.T) {
	privateKey := generateWebhookKey(t)
	body := []byte(`{"memberCardId":"12"}`)
	signature, err := Sign(body, privateKey)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	cases := []struct {
		name      string
		event     string
		eventID   string
		body      []byte
		signature string
	}{
		{name: "tampered body", event: "CARD_STATUS", eventID: "event-1", body: []byte(`{"memberCardId":"13"}`), signature: signature},
		{name: "invalid signature", event: "CARD_STATUS", eventID: "event-1", body: body, signature: "not-base64"},
		{name: "unknown event", event: "UNKNOWN", eventID: "event-1", body: body, signature: signature},
		{name: "missing event", event: "", eventID: "event-1", body: body, signature: signature},
		{name: "missing event id", event: "CARD_STATUS", eventID: "", body: body, signature: signature},
		{name: "missing signature", event: "CARD_STATUS", eventID: "event-1", body: body, signature: ""},
		{name: "invalid JSON", event: "CARD_STATUS", eventID: "event-1", body: []byte(`{"memberCardId":`), signature: ""},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			caseSignature := testCase.signature
			if testCase.name == "invalid JSON" {
				caseSignature, err = Sign(testCase.body, privateKey)
				if err != nil {
					t.Fatalf("Sign invalid JSON: %v", err)
				}
			}
			_, parseErr := ParseWebhook(testCase.event, testCase.eventID, testCase.body, caseSignature, &privateKey.PublicKey)
			var verificationErr *WebhookVerificationError
			if !errors.As(parseErr, &verificationErr) {
				t.Fatalf("error = %v, want WebhookVerificationError", parseErr)
			}
		})
	}
}

func generateWebhookKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return privateKey
}

func TestParseWebhookDoesNotPersistReplayState(t *testing.T) {
	privateKey := generateWebhookKey(t)
	body := []byte(`{"memberCardId":"12","cardStatus":"ACTIVE"}`)
	signature, err := Sign(body, privateKey)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	for i := 0; i < 2; i++ {
		if _, err := ParseWebhook(string(WebhookEventTypeCardStatus), "event-1", body, signature, &privateKey.PublicKey); err != nil {
			t.Fatalf("ParseWebhook attempt %d: %v", i+1, err)
		}
	}
}
