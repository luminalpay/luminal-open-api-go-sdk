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
			name:      "wallet transactions",
			eventType: WebhookEventTypeWalletTransactions,
			body:      `{"transactionNo":10001,"memberNo":9,"walletNo":11,"orderNo":"ORD-20260701-01","type":101,"direction":1,"amount":12.34,"fee":0.12,"currency":"USD","beforeBalance":100,"afterBalance":112.22,"status":1,"remark":"deposit","createTime":"2026-07-01T10:15:30","memberCardId":5,"cardNumber":"****1234"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(WalletTransactionWebhook)
				if !ok || value.TransactionNo != 10001 || value.MemberNo != 9 || value.WalletNo != 11 ||
					value.OrderNo != "ORD-20260701-01" || value.Type != WalletTransactionTypeDeposit ||
					value.Direction != WalletTransactionDirectionTransferInto || value.Amount != Decimal("12.34") ||
					value.Fee != Decimal("0.12") || value.Currency != CurrencyCode("USD") ||
					value.BeforeBalance != Decimal("100") || value.AfterBalance != Decimal("112.22") ||
					value.Status != WalletTransactionStatusSuccess || value.Remark != "deposit" ||
					value.CreateTime != LocalDateTime("2026-07-01T10:15:30") || value.MemberCardID != 5 ||
					value.CardNumber != "****1234" {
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

func TestParseWebhookSupportsNewCardOperationEvents(t *testing.T) {
	privateKey := generateWebhookKey(t)
	cases := []struct {
		name      string
		eventType WebhookEventType
		body      string
		check     func(t *testing.T, payload any)
	}{
		{
			name:      "recharge transaction",
			eventType: WebhookEventTypeCardTransactions,
			body:      `{"memberCardTransactionId":"31","memberCardId":"5","cardType":"RECHARGE","status":"SUCCESS","settleStatus":"SETTLED","settleTime":"2026-08-31T11:15:30","currencyCode":"USD"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(TransactionWebhook)
				if !ok || value.MemberCardTransactionID != "31" || value.CardType != CardTypeRecharge || value.SettleStatus != SettleStatusSettled || value.SettleTime != LocalDateTime("2026-08-31T11:15:30") {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "card settlement",
			eventType: WebhookEventTypeCardSettleStatus,
			body:      `{"sharedAccountTransactionId":"21","cardType":"SHARED","memberCardId":"5","status":"SUCCESS","settleStatus":"SETTLED","settleTime":"2026-08-31T11:15:30"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(TransactionWebhook)
				if !ok || value.SharedAccountTransactionID != "21" || value.CardType != CardTypeShared || value.SettleStatus != SettleStatusSettled {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "recharge status",
			eventType: WebhookEventTypeCardRechargeStatus,
			body:      `{"memberCardOperationRecordId":601,"memberCardId":5,"cardType":"RECHARGE","operationType":"RECHARGE","amount":25,"status":"SUCCESS","updateTime":"2026-08-31T10:15:30"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(RechargeCardTransferStatusWebhook)
				if !ok || value.MemberCardOperationRecordID != 601 || value.OperationType != "RECHARGE" || value.Status != "SUCCESS" {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "withdraw status",
			eventType: WebhookEventTypeCardWithdrawStatus,
			body:      `{"memberCardOperationRecordId":602,"memberCardId":5,"cardType":"RECHARGE","operationType":"WITHDRAW","status":"FAIL","message":"declined","updateTime":"2026-08-31T10:15:30"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(RechargeCardTransferStatusWebhook)
				if !ok || value.MemberCardOperationRecordID != 602 || value.OperationType != "WITHDRAW" || value.Message != "declined" {
					t.Fatalf("payload = %#v", payload)
				}
			},
		},
		{
			name:      "limit status",
			eventType: WebhookEventTypeCardLimitStatus,
			body:      `{"memberCardOperationRecordId":603,"memberCardId":5,"cardType":"RECHARGE","operationType":"MODIFY_LIMITS","totalLimit":100,"dailyLimit":50,"monthLimit":500,"status":"SUCCESS","message":"limit updated","updateTime":"2026-09-01T10:15:30"}`,
			check: func(t *testing.T, payload any) {
				value, ok := payload.(RechargeCardTransferStatusWebhook)
				if !ok || value.MemberCardOperationRecordID != 603 || value.OperationType != "MODIFY_LIMITS" ||
					value.TotalLimit != Decimal("100") || value.DailyLimit != Decimal("50") ||
					value.MonthLimit != Decimal("500") || value.Status != "SUCCESS" {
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
			testCase.check(t, event.Payload)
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
