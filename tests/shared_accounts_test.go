package openapisdk_test

import (
	"context"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"testing"
)

func TestSharedAccountsAPICreate(t *testing.T) {
	request := CreateSharedAccountRequest{CardBinID: 7, RechargeAmount: Decimal("100.00"), AccountName: "Treasury"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/create",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"memberSharedAccountId":9}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().Create(context.Background(), request)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if result.MemberSharedAccountID != 9 {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPICreateSupportsCardPoolWithoutCardBin(t *testing.T) {
	request := CreateSharedAccountRequest{
		CardPoolID:     9001,
		RechargeAmount: Decimal("100.00"),
		AccountName:    "Pool account",
	}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/create",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"memberSharedAccountId":2001}`,
	})

	result, err := client.WithBearerToken("access").SharedAccounts().Create(context.Background(), request)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if result.MemberSharedAccountID != 2001 {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPICreateRequiresAtLeastOneCardSelector(t *testing.T) {
	client, err := NewClient("http://127.0.0.1")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if _, err = client.WithBearerToken("access").SharedAccounts().Create(
		context.Background(), CreateSharedAccountRequest{AccountName: "Invalid"}); err == nil {
		t.Fatal("Create error = nil, want missing-card-selector error")
	}
}

func TestSharedAccountsAPIList(t *testing.T) {
	request := SharedAccountPageRequest{PageNo: 1, PageSize: 10, AccountName: "Treasury"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/list",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"memberSharedAccountId":9,"accountName":"Treasury"}]}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().List(context.Background(), request)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].AccountName != "Treasury" {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPIListSupportsCardPoolFilterAndFields(t *testing.T) {
	request := SharedAccountPageRequest{PageNo: 1, PageSize: 10, CardPoolID: 9001}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/list",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"memberSharedAccountId":2001,"cardPoolId":9001,"poolName":"Main Pool"}]}`,
	})

	result, err := client.WithBearerToken("access").SharedAccounts().List(context.Background(), request)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].CardPoolID != 9001 || result.List[0].PoolName != "Main Pool" {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPIIncrease(t *testing.T) {
	request := SharedAccountBalanceRequest{MemberSharedAccountID: 9, Amount: Decimal("10.00")}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/increase",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"sharedAccountTransactionId":"tx-1"}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().Increase(context.Background(), request)
	if err != nil {
		t.Fatalf("Increase: %v", err)
	}
	if result.SharedAccountTransactionID != "tx-1" {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPIDecrease(t *testing.T) {
	request := SharedAccountBalanceRequest{MemberSharedAccountID: 9, Amount: Decimal("3.00")}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/decrease",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"sharedAccountTransactionId":"tx-2"}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().Decrease(context.Background(), request)
	if err != nil {
		t.Fatalf("Decrease: %v", err)
	}
	if result.SharedAccountTransactionID != "tx-2" {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPICancel(t *testing.T) {
	request := SharedAccountCancelRequest{
		MemberSharedAccountID: 9,
		Remark:                "close account",
		VerifyCode:            "otp-123",
	}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/cancel",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})

	result, err := client.WithBearerToken("access").SharedAccounts().Cancel(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("Cancel = %v, err = %v", result, err)
	}
}

func TestSharedAccountsAPIDetails(t *testing.T) {
	request := SharedAccountGetRequest{MemberSharedAccountID: 9}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/details",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"memberSharedAccountId":9,"accountName":"Treasury"}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().Details(context.Background(), request)
	if err != nil {
		t.Fatalf("Details: %v", err)
	}
	if result.MemberSharedAccountID != 9 || result.AccountName != "Treasury" {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPITransactions(t *testing.T) {
	request := SharedAccountTransactionsRequest{PageNo: 1, PageSize: 10, MemberSharedAccountID: 9}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/transactions",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"sharedAccountTransactionId":22,"description":"deposit"}]}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().Transactions(context.Background(), request)
	if err != nil {
		t.Fatalf("Transactions: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].SharedAccountTransactionID != 22 {
		t.Fatalf("result = %#v", result)
	}
}

func TestSharedAccountsAPITransactionsDecodeSettlementFields(t *testing.T) {
	request := SharedAccountTransactionsRequest{PageNo: 1, PageSize: 10, MemberSharedAccountID: 9}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/transactions",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"sharedAccountTransactionId":22,"status":"SUCCESS","settleStatus":"PENDING","settleTime":"2026-08-29T12:00:00"}]}`,
	})

	result, err := client.WithBearerToken("access").SharedAccounts().Transactions(context.Background(), request)
	if err != nil {
		t.Fatalf("Transactions: %v", err)
	}
	if result.List[0].SettleStatus != SettleStatusPending || result.List[0].SettleTime != LocalDateTime("2026-08-29T12:00:00") {
		t.Fatalf("transaction = %#v", result.List[0])
	}
}

func TestSharedAccountsAPITransactionsSandboxResponse(t *testing.T) {
	request := SharedAccountTransactionsRequest{PageNo: 1, PageSize: 10, MemberSharedAccountID: 2080603973139697664}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/transactions",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"extra":null,"list":[{"accountBalance":"1.00","balance":null,"beforeAccountBalance":"2.00","beforeBalance":null,"cardBin":"22346703","currencyCode":"USD","description":"WITHDRAW","maskCardNo":null,"memberCardId":null,"memberSharedAccountId":"2080603973139697664","merchantCity":null,"merchantCountry":null,"merchantId":null,"merchantMcc":null,"merchantName":null,"orderNo":"2080604487122292736","originalOrderNo":null,"processStatus":"SUCCESS","sharedAccountTransactionId":"2080604494793674753","status":"SUCCESS","tradeActualAmount":"1.00","tradeAmount":null,"tradeCurrencyCode":null,"tradeTime":1784889742000,"tradeType":null,"type":"WITHDRAW"}],"total":1}`,
	})
	result, err := client.WithBearerToken("access").SharedAccounts().Transactions(context.Background(), request)
	if err != nil {
		t.Fatalf("Transactions: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 {
		t.Fatalf("result = %#v", result)
	}
	transaction := result.List[0]
	if transaction.Type != "WITHDRAW" ||
		transaction.SharedAccountTransactionID != 2080604494793674753 ||
		transaction.MemberSharedAccountID != 2080603973139697664 ||
		transaction.AccountBalance != Decimal("1.00") ||
		transaction.BeforeAccountBalance != Decimal("2.00") ||
		transaction.TradeActualAmount != Decimal("1.00") ||
		transaction.TradeTime != LocalDateTime("2026-07-24T10:42:22") {
		t.Fatalf("transaction = %#v", transaction)
	}
}

func TestSharedAccountsAPITransactionsEncodesStringType(t *testing.T) {
	request := SharedAccountTransactionsRequest{
		PageNo:                1,
		PageSize:              10,
		MemberSharedAccountID: 9,
		Type:                  "DEPOSIT",
	}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/shared-account/transactions",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":0,"list":[]}`,
	})
	if _, err := client.WithBearerToken("access").SharedAccounts().Transactions(context.Background(), request); err != nil {
		t.Fatalf("Transactions: %v", err)
	}
}
