package openapisdk_test

import (
	"context"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"testing"
)

func TestAccountsAPIList(t *testing.T) {
	request := WalletInfoRequest{PageNo: 1, PageSize: 20, Currency: "USDT"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/accounts",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"walletNo":"wallet-1","balance":12.50,"currency":"USDT"}]}`,
	})
	result, err := client.WithBearerToken("access").Accounts().List(context.Background(), request)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].WalletNo != "wallet-1" {
		t.Fatalf("result = %#v", result)
	}
}
