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

func TestCardsAPIRefreshLimit(t *testing.T) {
	request := CardIDRequest{MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/limit/refresh",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"memberCardId":12,"totalLimit":1000,"balance":900}`,
	})
	result, err := client.WithBearerToken("access").Cards().RefreshLimit(context.Background(), request)
	if err != nil {
		t.Fatalf("RefreshLimit: %v", err)
	}
	if result.MemberCardID != 12 || result.Balance != Decimal("900") {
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

func TestCardsAPIIssueSupportsRechargeFields(t *testing.T) {
	request := IssueCardRequest{
		ApplyCount:     1,
		CardBinID:      2,
		CardGroupID:    3,
		CardName:       "Recharge",
		CardType:       CardTypeRecharge,
		DailyLimit:     Decimal("50.00"),
		MonthLimit:     Decimal("500.00"),
		RechargeAmount: Decimal("100.00"),
		CardHolderID:   801,
	}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/issue",
		authorization: "Bearer access",
		signature:     "signature",
		body:          canonicalTestBody(t, request),
		responseData:  "503",
	})

	result, err := client.WithBearerToken("access").Cards().Issue(context.Background(), request, "signature")
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	if result != 503 {
		t.Fatalf("result = %d, want 503", result)
	}
}

func TestCardsAPIModifyLimitOmitsLegacyCardType(t *testing.T) {
	request := CardLimitUpdateRequest{
		MemberCardID: 12,
		CardType:     "RECHARGE",
		DailyLimit:   Decimal("10"),
		MonthLimit:   Decimal("100"),
	}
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

func TestCardsAPIModifyLimitAsync(t *testing.T) {
	request := CardLimitUpdateRequest{MemberCardID: 12, DailyLimit: Decimal("10"), MonthLimit: Decimal("100")}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/limit/modify/operation-record",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "701",
	})

	result, err := client.WithBearerToken("access").Cards().ModifyLimitAsync(context.Background(), request)
	if err != nil {
		t.Fatalf("ModifyLimitAsync: %v", err)
	}
	if result != 701 {
		t.Fatalf("result = %d, want 701", result)
	}
}

func TestCardsAPIRechargeAndWithdraw(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		request  any
		response string
		call     func(*CardsAPI, context.Context) (int64, error)
	}{
		{
			name:     "recharge",
			path:     "/open-api/v1/cards/recharge",
			request:  MemberCardRechargeRequest{MemberCardID: 12, Amount: Decimal("25.00"), Remark: "funding"},
			response: "601",
			call: func(api *CardsAPI, ctx context.Context) (int64, error) {
				return api.Recharge(ctx, MemberCardRechargeRequest{MemberCardID: 12, Amount: Decimal("25.00"), Remark: "funding"})
			},
		},
		{
			name:     "withdraw",
			path:     "/open-api/v1/cards/withdraw",
			request:  MemberCardWithdrawRequest{MemberCardID: 12, Amount: Decimal("10.00"), Remark: "withdrawal"},
			response: "602",
			call: func(api *CardsAPI, ctx context.Context) (int64, error) {
				return api.Withdraw(ctx, MemberCardWithdrawRequest{MemberCardID: 12, Amount: Decimal("10.00"), Remark: "withdrawal"})
			},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			client := newEndpointClient(t, endpointExpectation{
				path:          testCase.path,
				authorization: "Bearer access",
				body:          canonicalTestBody(t, testCase.request),
				responseData:  testCase.response,
			})
			result, err := testCase.call(client.WithBearerToken("access").Cards(), context.Background())
			if err != nil {
				t.Fatalf("%s: %v", testCase.name, err)
			}
			if result == 0 {
				t.Fatalf("%s result = 0", testCase.name)
			}
		})
	}
}

func TestCardsAPIOperationRecords(t *testing.T) {
	request := NewRechargeCardOperationRecordRequest(601)
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/operation-record",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"memberCardOperationRecordId":601,"memberCardId":12,"cardType":"RECHARGE","operationType":"RECHARGE","amount":25,"balance":75,"status":"SUCCESS","message":"completed","createTime":1788171330000,"updateTime":1788171390000}],"extra":null}`,
	})

	result, err := client.WithBearerToken("access").Cards().OperationRecord(context.Background(), request)
	if err != nil {
		t.Fatalf("OperationRecord: %v", err)
	}
	if result == nil || result.MemberCardOperationRecordID != 601 || result.Status != "SUCCESS" || result.Balance != Decimal("75") {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPIOperationRecordsCanFilterByCard(t *testing.T) {
	request := RechargeCardOperationRecordRequest{PageNo: 2, PageSize: 20, MemberCardID: 12}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/operation-record",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"memberCardOperationRecordId":701,"operationType":"MODIFY_LIMITS","status":"PROCESSING"}],"extra":null}`,
	})

	result, err := client.WithBearerToken("access").Cards().OperationRecords(context.Background(), request)
	if err != nil {
		t.Fatalf("OperationRecords: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].OperationType != "MODIFY_LIMITS" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardsAPIOperationRecordsRejectsEmptyFilter(t *testing.T) {
	client, err := NewClient("http://127.0.0.1")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err := client.Cards().OperationRecords(context.Background(), RechargeCardOperationRecordRequest{}); err == nil {
		t.Fatal("OperationRecords error = nil, want empty-filter error")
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
