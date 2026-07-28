package openapisdk_test

import (
	"context"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"testing"
)

func TestCardsAPIBins(t *testing.T) {
	request := CardBinsRequest{PageNo: 1, PageSize: 10, AreaCode: "US"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/bins",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"cardBinId":7,"cardBin":"411111"}]}`,
	})
	result, err := client.WithBearerToken("access").Cards().Bins(context.Background(), request)
	if err != nil {
		t.Fatalf("Bins: %v", err)
	}
	if result.Total != 1 || result.List[0].CardBinID != 7 {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPIIssue(t *testing.T) {
	request := IssueCardRequest{ApplyCount: 1, CardBinID: 2_011_314_055_960_203_265, MemberSharedAccountID: 9, CardName: "Demo"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/issue",
		authorization: "Bearer access",
		signature:     "signature",
		body:          canonicalTestBody(t, request),
		responseData:  "123",
	})
	result, err := client.WithBearerToken("access").Cards().Issue(context.Background(), request, "signature")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if result != 123 {
		t.Fatalf("result = %d", result)
	}
}

func TestCardsAPIList(t *testing.T) {
	request := MemberCardPageRequest{PageNo: 1, PageSize: 10, Status: "ACTIVE"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/list",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"memberCardId":12,"status":"ACTIVE"}]}`,
	})
	result, err := client.WithBearerToken("access").Cards().List(context.Background(), request)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != 1 || result.List[0].MemberCardID != 12 {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPICVV(t *testing.T) {
	request := CardIDRequest{MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/cvv",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"memberCardId":12,"cardNo":"4111111111111111","cvv":"123"}`,
	})
	result, err := client.WithBearerToken("access").Cards().CVV(context.Background(), request)
	if err != nil {
		t.Fatalf("CVV: %v", err)
	}
	if result.MemberCardID != 12 || result.CVV != "123" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPITransactions(t *testing.T) {
	request := CardTransactionsRequest{PageNo: 1, PageSize: 10, MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/transactions",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"memberCardId":12,"orderNo":"order-1"}]}`,
	})
	result, err := client.WithBearerToken("access").Cards().Transactions(context.Background(), request)
	if err != nil {
		t.Fatalf("Transactions: %v", err)
	}
	if result.Total != 1 || result.List[0].OrderNo != "order-1" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPILimit(t *testing.T) {
	request := CardIDRequest{MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/limit",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"memberCardId":12,"totalLimit":1000,"balance":900}`,
	})
	result, err := client.WithBearerToken("access").Cards().Limit(context.Background(), request)
	if err != nil {
		t.Fatalf("Limit: %v", err)
	}
	if result.MemberCardID != 12 || result.TotalLimit != Decimal("1000") {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPIModifyLimit(t *testing.T) {
	request := CardLimitUpdateRequest{MemberCardID: 12, TotalLimit: Decimal("2000")}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/limit/modify",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})
	result, err := client.WithBearerToken("access").Cards().ModifyLimit(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("ModifyLimit = %v, err = %v", result, err)
	}
}

func TestCardsAPIFreeze(t *testing.T) {
	request := CardIDRequest{MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/freeze",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})
	result, err := client.WithBearerToken("access").Cards().Freeze(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("Freeze = %v, err = %v", result, err)
	}
}

func TestCardsAPIUnfreeze(t *testing.T) {
	request := CardIDRequest{MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/unfreeze",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})
	result, err := client.WithBearerToken("access").Cards().Unfreeze(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("Unfreeze = %v, err = %v", result, err)
	}
}

func TestCardsAPICancel(t *testing.T) {
	request := CardIDRequest{MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/cancel",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})
	result, err := client.WithBearerToken("access").Cards().Cancel(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("Cancel = %v, err = %v", result, err)
	}
}

func TestCardsAPIIssueDetails(t *testing.T) {
	request := IssueCardDetailsRequest{TaskID: 88}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/issue/detail",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `[{"memberCardId":12,"cardStatus":"ACTIVE"}]`,
	})
	result, err := client.WithBearerToken("access").Cards().IssueDetails(context.Background(), request)
	if err != nil {
		t.Fatalf("IssueDetails: %v", err)
	}
	if len(result) != 1 || result[0].MemberCardID != 12 {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPIRejectsInvalidBasicParameters(t *testing.T) {
	client, err := NewClient("http://127.0.0.1")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.Cards().Issue(context.Background(), IssueCardRequest{}, " "); err == nil {
		t.Fatal("Issue error = nil, want blank signature error")
	}
	if _, err := client.Cards().Bins(context.Background(), CardBinsRequest{PageNo: -1}); err == nil {
		t.Fatal("Bins error = nil, want invalid page error")
	}
}
