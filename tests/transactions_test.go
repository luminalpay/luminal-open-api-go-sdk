package openapisdk_test

import (
	"context"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"testing"
)

func TestTransactionsAPIList(t *testing.T) {
	request := WalletTransactionRequest{PageNo: 1, PageSize: 10, Type: 2, OrderNo: "ORD-20260701-01"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/transactions/list",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"transactionNo":101,"amount":1.25,"currency":"USDT"}]}`,
	})
	result, err := client.WithBearerToken("access").Transactions().List(context.Background(), request)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].TransactionNo != 101 {
		t.Fatalf("result = %#v", result)
	}
}
