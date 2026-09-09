package openapisdk_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	openapisdk "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

func TestCardPoolSharedAccountAPIFlow(t *testing.T) {
	var requests []struct {
		path          string
		authorization string
		body          string
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		requests = append(requests, struct {
			path          string
			authorization string
			body          string
		}{path: request.URL.Path, authorization: request.Header.Get("Authorization"), body: string(body)})
		w.Header().Set("Content-Type", "application/json")
		var response string
		switch request.URL.Path {
		case "/open-api/v1/cards/pools":
			response = `{"code":0,"msg":"success","data":[{"cardPoolId":9001,"poolName":"Main Pool","availableCount":1,"sharedAccountCount":0,"cardBins":["4416"],"canApplyAccount":1,"canApply":0}]}`
		case "/open-api/v1/cards/bins":
			response = `{"code":0,"msg":"success","data":{"total":1,"list":[{"cardBinId":1001,"cardPoolId":9001,"poolName":"Main Pool","cardBin":"4416","cardType":"SHARED"}],"extra":null}}`
		case "/open-api/v1/shared-account/create":
			response = `{"code":0,"msg":"success","data":{"memberSharedAccountId":2001}}`
		case "/open-api/v1/shared-account/list":
			response = `{"code":0,"msg":"success","data":{"total":1,"list":[{"memberSharedAccountId":2001,"accountName":"Main","cardBinId":1001,"cardPoolId":9001,"poolName":"Main Pool"}],"extra":null}}`
		default:
			response = `{"code":404,"msg":"not found","data":null}`
			w.WriteHeader(http.StatusNotFound)
		}
		_, _ = fmt.Fprint(w, response)
	}))
	t.Cleanup(server.Close)

	client, err := openapisdk.NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client = client.WithBearerToken("access")

	pools, err := client.CardPools().List(context.Background(), openapisdk.CardPoolRequest{})
	if err != nil {
		t.Fatalf("CardPools.List: %v", err)
	}
	if len(pools) != 1 || pools[0].CardPoolID != 9001 || pools[0].PoolName != "Main Pool" {
		t.Fatalf("pools = %#v", pools)
	}

	bins, err := client.Cards().Bins(context.Background(), openapisdk.CardBinsRequest{
		PageNo: 1, PageSize: 20, CardPoolID: pools[0].CardPoolID, CardType: openapisdk.CardTypeShared,
	})
	if err != nil {
		t.Fatalf("Cards.Bins: %v", err)
	}
	if len(bins.List) != 1 || bins.List[0].CardBinID != 1001 || bins.List[0].CardPoolID != 9001 || bins.List[0].PoolName != "Main Pool" {
		t.Fatalf("bins = %#v", bins)
	}

	created, err := client.SharedAccounts().Create(context.Background(), openapisdk.CreateSharedAccountRequest{
		CardPoolID: pools[0].CardPoolID, RechargeAmount: openapisdk.Decimal("100.00"), AccountName: "Main",
	})
	if err != nil {
		t.Fatalf("SharedAccounts.Create: %v", err)
	}
	if created.MemberSharedAccountID != 2001 {
		t.Fatalf("created = %#v", created)
	}

	accounts, err := client.SharedAccounts().List(context.Background(), openapisdk.SharedAccountPageRequest{
		PageNo: 1, PageSize: 20, CardPoolID: pools[0].CardPoolID,
	})
	if err != nil {
		t.Fatalf("SharedAccounts.List: %v", err)
	}
	if len(accounts.List) != 1 || accounts.List[0].CardPoolID != 9001 || accounts.List[0].PoolName != "Main Pool" {
		t.Fatalf("accounts = %#v", accounts)
	}

	if len(requests) != 4 {
		t.Fatalf("request count = %d, want 4", len(requests))
	}
	if requests[0].path != "/open-api/v1/cards/pools" || requests[0].authorization != "Bearer access" || strings.Contains(requests[0].body, "cardBinId") {
		t.Fatalf("pool request = %#v", requests[0])
	}
	if requests[1].path != "/open-api/v1/cards/bins" || !strings.Contains(requests[1].body, `"cardPoolId":9001`) {
		t.Fatalf("BIN request = %#v", requests[1])
	}
	if requests[2].path != "/open-api/v1/shared-account/create" ||
		!strings.Contains(requests[2].body, `"cardPoolId":9001`) || strings.Contains(requests[2].body, `"cardBinId"`) {
		t.Fatalf("create request = %#v", requests[2])
	}
	if requests[3].path != "/open-api/v1/shared-account/list" || !strings.Contains(requests[3].body, `"cardPoolId":9001`) {
		t.Fatalf("list request = %#v", requests[3])
	}
}
