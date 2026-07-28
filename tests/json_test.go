package openapisdk_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCanonicalJSONAppliesLongSerializationRule(t *testing.T) {
	const maxJavaScriptSafeInteger int64 = 9_007_199_254_740_991

	type payload struct {
		Inside   int64            `json:"inside"`
		Boundary int64            `json:"boundary"`
		Extremes []int64          `json:"extremes"`
		Negative map[string]int64 `json:"negative"`
	}

	got, err := CanonicalJSON(payload{
		Inside:   maxJavaScriptSafeInteger - 1,
		Boundary: maxJavaScriptSafeInteger,
		Extremes: []int64{math.MaxInt64, math.MinInt64},
		Negative: map[string]int64{
			"inside":   -maxJavaScriptSafeInteger + 1,
			"boundary": -maxJavaScriptSafeInteger,
		},
	})
	if err != nil {
		t.Fatalf("CanonicalJSON: %v", err)
	}

	want := []byte(`{"boundary":"9007199254740991","extremes":["9223372036854775807","-9223372036854775808"],"inside":9007199254740990,"negative":{"boundary":"-9007199254740991","inside":-9007199254740990}}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("CanonicalJSON = %s, want %s", got, want)
	}
}

func TestCanonicalSignatureJSONKeepsLongValuesAsNumbers(t *testing.T) {
	request := IssueCardRequest{
		ApplyCount:            1,
		CardBinID:             22346703,
		CardGroupID:           2079834760988901378,
		MemberSharedAccountID: 2079834737173729280,
	}

	got, err := CanonicalSignatureJSON(request)
	if err != nil {
		t.Fatalf("CanonicalSignatureJSON: %v", err)
	}
	want := []byte(`{"applyCount":1,"cardBinId":22346703,"cardGroupId":2079834760988901378,"memberSharedAccountId":2079834737173729280}`)
	if !bytes.Equal(got, want) {
		t.Fatalf("CanonicalSignatureJSON = %s, want %s", got, want)
	}
}

func TestDecodeEnvelopeAcceptsQuotedInt64(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"total":1,"list":[{"transactionNo":"2064991632710991874","memberNo":100,"walletNo":100,"amount":100}]}}`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	result, err := client.WithBearerToken("token").Transactions().List(context.Background(), WalletTransactionRequest{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.List[0].TransactionNo != 2064991632710991874 {
		t.Fatalf("TransactionNo = %d", result.List[0].TransactionNo)
	}
	if result.List[0].MemberNo != 100 {
		t.Fatalf("MemberNo = %d", result.List[0].MemberNo)
	}
}

func TestDecodeEnvelopeRejectsInvalidQuotedInt64(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"total":1,"list":[{"transactionNo":"not-a-number"}]}}`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, err = client.WithBearerToken("token").Transactions().List(context.Background(), WalletTransactionRequest{})
	if err == nil {
		t.Fatal("List error = nil, want error")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
}

func TestWebhookPayloadAcceptsQuotedInt64(t *testing.T) {
	privateKey := generateWebhookKey(t)
	body := []byte(`{"sharedAccountOperationRecordId":"2064991632710991874","memberNo":100,"memberSharedAccountId":"9","status":"SUCCESS"}`)
	signature, err := Sign(body, privateKey)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	event, err := ParseWebhook(string(WebhookEventTypeSharedAccountOpenStatus), "event-1", body, signature, &privateKey.PublicKey)
	if err != nil {
		t.Fatalf("ParseWebhook: %v", err)
	}

	value, ok := event.Payload.(SharedAccountOpenStatusWebhook)
	if !ok {
		t.Fatalf("payload type = %T, want SharedAccountOpenStatusWebhook", event.Payload)
	}
	if value.SharedAccountOperationRecordID != 2064991632710991874 {
		t.Fatalf("SharedAccountOperationRecordID = %d", value.SharedAccountOperationRecordID)
	}
	if value.MemberNo != 100 || value.MemberSharedAccountID != 9 {
		t.Fatalf("payload IDs = %d, %d", value.MemberNo, value.MemberSharedAccountID)
	}
}

func TestRequestUsesLongSerializationRule(t *testing.T) {
	const maxJavaScriptSafeInteger int64 = 9_007_199_254_740_991
	testCases := []struct {
		name      string
		cardBinID int64
		wantBody  string
	}{
		{name: "inside safe range", cardBinID: maxJavaScriptSafeInteger - 1, wantBody: `{"cardBinId":9007199254740990,"rechargeAmount":100}`},
		{name: "boundary", cardBinID: maxJavaScriptSafeInteger, wantBody: `{"cardBinId":"9007199254740991","rechargeAmount":100}`},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("read request body: %v", err)
				}
				if string(body) != testCase.wantBody {
					t.Errorf("body = %s, want %s", body, testCase.wantBody)
				}
				_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"memberSharedAccountId":100}}`))
			}))
			t.Cleanup(server.Close)

			client, err := NewClient(server.URL)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			result, err := client.WithBearerToken("token").SharedAccounts().Create(context.Background(), CreateSharedAccountRequest{
				CardBinID:      testCase.cardBinID,
				RechargeAmount: Decimal("100"),
			})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			if result.MemberSharedAccountID != 100 {
				t.Fatalf("MemberSharedAccountID = %d", result.MemberSharedAccountID)
			}
		})
	}
}

func TestDecodeEnvelopePreservesLargeNumbersInAny(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"msg":"ok","data":{"total":1,"list":[],"extra":{"id":9007199254740993}}}`))
	}))
	t.Cleanup(server.Close)

	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	result, err := client.WithBearerToken("token").Cards().Bins(context.Background(), CardBinsRequest{})
	if err != nil {
		t.Fatalf("Bins: %v", err)
	}
	extra, ok := result.Extra.(map[string]any)
	if !ok {
		t.Fatalf("Extra type = %T, want map[string]any", result.Extra)
	}
	number, ok := extra["id"].(json.Number)
	if !ok {
		t.Fatalf("extra id type = %T, want json.Number", extra["id"])
	}
	if got, want := number.String(), "9007199254740993"; got != want {
		t.Fatalf("extra id = %s, want %s", got, want)
	}
}

func TestDecodeEnvelopeAcceptsNullData(t *testing.T) {
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/bins",
		authorization: "Bearer token",
		body:          []byte(`{}`),
		responseData:  "null",
	})

	result, err := client.WithBearerToken("token").Cards().Bins(context.Background(), CardBinsRequest{})
	if err != nil {
		t.Fatalf("Bins: %v", err)
	}
	if result.Total != 0 || result.List != nil || result.Extra != nil {
		t.Fatalf("result = %#v, want zero value after data:null", result)
	}
}
func TestNullableInt64DistinguishesMissingNullAndZero(t *testing.T) {
	type payload struct {
		Value NullableInt64 `json:"value"`
	}
	cases := []struct {
		name    string
		body    string
		missing bool
		null    bool
		value   int64
	}{
		{name: "missing", body: `{}`, missing: true},
		{name: "null", body: `{"value":null}`, null: true},
		{name: "zero", body: `{"value":0}`, value: 0},
		{name: "quoted zero", body: `{"value":"0"}`, value: 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var got payload
			if err := json.Unmarshal([]byte(testCase.body), &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			if got.Value.IsMissing() != testCase.missing || got.Value.IsNull() != testCase.null {
				t.Fatalf("state = %#v, want missing=%t null=%t", got.Value, testCase.missing, testCase.null)
			}
			if !got.Value.IsMissing() && !got.Value.IsNull() && got.Value.Value != testCase.value {
				t.Fatalf("value = %d, want %d", got.Value.Value, testCase.value)
			}
		})
	}
}

func TestLocalDateTimeDecodesEpochMillisLikeJava(t *testing.T) {
	var payload struct {
		CreateTime LocalDateTime `json:"createTime"`
	}
	if err := json.Unmarshal([]byte(`{"createTime":1704067200000}`), &payload); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if got, want := payload.CreateTime, LocalDateTime("2024-01-01T00:00"); got != want {
		t.Fatalf("CreateTime = %q, want %q", got, want)
	}
}
