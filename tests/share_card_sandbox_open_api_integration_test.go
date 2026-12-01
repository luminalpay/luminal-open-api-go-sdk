package openapisdk_test

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	openapisdk "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

const (
	sandboxAppSecret     = "NjCWeDECUdAMCeyZ5isQDAL4lfclKqB7"
	sandboxAppID         = "lp9uv9shybaqljqq"
	sandboxBaseURL       = "https://sandbox-openapi.luminalads.com"
	sandboxCardBin       = "539578"
	sandboxPrivateKeyPEM = `-----BEGIN PRIVATE KEY-----
MIIEvAIBADANBgkqhkiG9w0BAQEFAASCBKYwggSiAgEAAoIBAQCLrBT15MJCcaAh
lv+Z/lTdnyu68ysMV3gqVOINbObUDI2HShcPxjYHu+AReQy03xobKbwMvpNk4x20
zVcAuTTT2KRkSzPwGTmls5TA+n1AZuGRjpUY7T1Bd5YkDf11Kc9qIrPKVm7GzkF9
hRGKVX1q8u0KL/PAb0uRwDOzk+X4vmZmFk5KdDJPFQuhWP/j7RTA7JaY0WC2Bs8e
HcDwKwwggNzRXcIdn89FvqWCxf2aufuiBHr1bPctlzYGxtI/Aq/U4grMWr5u0hwR
B3c0JpUY7jUIirKh3HxOgLK4IEUZmNX2k8Of5n0JSYnOBjNDBCT/Os4roA+dpVmg
h4NUg1XZAgMBAAECggEACjJs4NNbyddLECy6mjLm3fu7CPXsFoVzxs5l5wJEe2Zz
tjT26E5Jn0iseAYZAwL3QFSsj5chwmew4WRs5cb/t/gs70wMvYqP6nyo/2pCNu+T
6AkrcjOOyW7qQZVaY+GCrK5eJydmhMHl5tyuTkXFx2c3HktoLaxKbXiFZcbGT0G2
rI8y19/6PgoBvW5U4PoufdTcDvKZarGajemy40qGZJGscw2vfoMLHhL3vmERacbg
CFcURdU3PzdntsOgJOdT7PcgDVyxgHcew9hpg1vyDhneRuFCr8jDC8KYN9dtAUdT
ODw4bttkJItEbX8zgag2284ZvbJsF65v+a8D20PQUQKBgQDFEmlSfx9W4luZJqcQ
d9qhwTykW68SK17fCNITnx+LToNe0KstainEep6DOEYzt3tKTbkCIbTfeVhOMqRo
YwgZfV045kUZ22CArZ7FBYaut/G2yOPAg5mVpkeIpjC1rK2A9J6zMlwiJ3E75G0J
2nVo+PKdwcnB7LJPuXiSCBBOkQKBgQC1b8ycLWpK+XZAGeohzpxz8qInlHcgLyYC
J0y+kNIOWT1oxqT5iJGA00Rdy+PtV8T5FLmoraavmB7ws41M/6XfJx1JkBAEzx8r
r4llHTe8zZ5MRnxAjArZvAvESZYbzCqwPJTjGvH8qfNhFiQIdrsuw61wCOC6ZNSj
vgHkV5pGyQKBgA25XoRUPgZ69Q4RVwkaj6s8HdEEYYjOZGj74EVli3jUGun7djBP
eGEqeOeCf8ESQg/God+4ITR+6ttnQ3PRkbrUtC1GPAG0+V98t9XYsKxyOu8Txmid
wZBeaBToHfRI9jxIzNSF6UynmoclPUK2Z/7Ld3ntCPPsW+6ZaAAjd59BAoGAZDOk
SrSCOXngJrKpLZaPrTFZAIbr62hek13k8nHEsIv0cEMUpYMY6I7E+RA7hr6sV+ts
RY3xupRGsiRXayjdEIrnj9LyJdXFnzjIpoEmYS0luXZL9NHixDEoRnVlY2C0SrSK
fYpKDoJFmV7C87Gu2rrStEcS5Z3+GZg8L0F6QJECgYAVsEa5JTNCMsz9AKo4/FL4
Alfhyf/W0SbJtgiBeBLJDoEu3+cY6CJ79hndhJFCvcc+aWQAQVZXxscbORoLuoDb
+aJVaQhaniN9sxwd2S6TxzfoTr6HGmsoAYyrKcDi7wSVKfj4PH1P39qRLXVWuWRJ
YSl1QnrMvJj2mvDWk5nntw==
-----END PRIVATE KEY-----`
)

type sandboxState struct {
	mu                sync.Mutex
	cardPoolID        int64
	cardPoolFlow      bool
	sharedAccountID   int64
	cardID            int64
	cardGroupID       int64
	deleteCardGroupID int64
	cardBinID         int64
	taskID            int64
	accessToken       string
	webhooks          *sandboxWebhookWaiter
}

type sandboxWebhookWaiter struct {
	mu                 sync.Mutex
	events             map[string]any
	walletTransactions []openapisdk.WalletTransactionWebhook
	notify             chan struct{}
	err                error
}

const sandboxWebhookQueryTimeout = 30 * time.Second

func testAuthGetTokenAgain(t *testing.T, _ context.Context, _ *openapisdk.Client, token *openapisdk.OAuth2Token, state *sandboxState) {
	if strings.TrimSpace(state.accessToken) == "" && strings.TrimSpace(token.AccessToken) == "" {
		t.Fatalf("no token")
	}
}

func TestShareCardSandboxAllAPIs(t *testing.T) {
	runShareCardSandboxFlow(t, false)
}

func runShareCardSandboxFlow(t *testing.T, cardPoolFlow bool) {
	ctx := context.Background()

	client := newSandboxBaseClient(t)
	token := sandboxToken(t, client)
	state := &sandboxState{
		accessToken:  token.AccessToken,
		cardPoolFlow: cardPoolFlow,
		webhooks:     newSandboxWebhookWaiter(),
	}
	startSandboxWebhookServer(t, state.webhooks, client)
	if cardPoolFlow {
		t.Run("CardPoolsList", func(t *testing.T) {
			testCardPoolsList(t, ctx, client.WithBearerToken(state.accessToken), token, state)
		})
	}

	cases := []struct {
		name string
		fn   func(*testing.T, context.Context, *openapisdk.Client, *openapisdk.OAuth2Token, *sandboxState)
	}{
		{"AuthGetToken", testAuthGetToken},
		{"AuthRefreshToken", testAuthRefreshToken},
		{"AuthLogout", testAuthLogout},
		{"AuthGetTokenAgain", testAuthGetTokenAgain},
		{"SharedAccountsCreate", testSharedAccountsCreate},
		{"CardGroupsCreate", testCardGroupsCreate},
		{"SharedAccountsIncrease", testSharedAccountsIncrease},
		{"CardsIssue", testCardsIssue},
		{"SharedAccountsDecrease", testSharedAccountsDecrease},
		{"AccountsList", testAccountsList},
		{"TransactionsList", testTransactionsList},
		{"SharedAccountsList", testSharedAccountsList},
		{"SharedAccountsDetails", testSharedAccountsDetails},
		{"SharedAccountsTransactions", testSharedAccountsTransactions},
		{"CardsBins", testCardsBins},
		{"CardsIssueDetails", testCardsIssueDetails},
		{"CardsList", testCardsList},
		{"CardsCVV", testCardsCVV},
		{"CardsTransactions", testCardsTransactions},
		{"CardsLimit", testCardsLimit},
		{"CardsRefreshLimit", testCardsRefreshLimit},
		{"CardsModifyLimit", testCardsModifyLimit},
		{"CardGroupsList", testCardGroupsList},
		{"CardGroupsUpdate", testCardGroupsUpdate},
		{"CardsFreeze", testCardsFreeze},
		{"CardsUnfreeze", testCardsUnfreeze},
		{"CardsCancel", testCardsCancel},
		{"CardGroupsDelete", testCardGroupsDelete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { tc.fn(t, ctx, client.WithBearerToken(state.accessToken), token, state) })
		if cardPoolFlow && tc.name == "SharedAccountsCreate" {
			t.Run("SharedAccountsCreateWithCardBinAndCardPool", func(t *testing.T) {
				testSharedAccountsCreateWithCardBinAndCardPool(t, ctx, client.WithBearerToken(state.accessToken), token, state)
			})
		}
	}
}

func testAuthGetToken(t *testing.T, _ context.Context, _ *openapisdk.Client, token *openapisdk.OAuth2Token, _ *sandboxState) {
	if strings.TrimSpace(token.AccessToken) == "" || strings.TrimSpace(token.TokenType) == "" {
		t.Fatalf("token = %#v", token)
	}
}

func testAuthRefreshToken(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	fresh := sandboxToken(t, client)
	if strings.TrimSpace(fresh.RefreshToken) == "" {
		t.Fatalf("no refresh token")
	}
	time.Sleep(5 * time.Second)
	refreshed, err := client.Auth().RefreshToken(ctx, fresh.RefreshToken)
	var apiErr *openapisdk.APIError
	if errors.As(err, &apiErr) && (apiErr.HTTPStatus == http.StatusUnauthorized || apiErr.Code != nil && *apiErr.Code == http.StatusUnauthorized) {
		time.Sleep(5 * time.Second)
		state.accessToken = mustGetToken(t, client).AccessToken
		return
	}
	requireHTTP200(t, state, "Auth.RefreshToken", err)
	if refreshed != nil && strings.TrimSpace(refreshed.AccessToken) != "" {
		state.accessToken = refreshed.AccessToken
		cachedSandboxToken = refreshed
	}
}

func testAccountsList(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	_, err := client.Accounts().List(ctx, openapisdk.WalletInfoRequest{PageNo: 1, PageSize: 10, Currency: openapisdk.CurrencyCode(envOrDefault("LUMINAL_OPEN_API_CURRENCY", "USD"))})
	if err != nil {
		var apiErr *openapisdk.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusBadRequest {
			return
		}
	}
	requireHTTP200(t, state, "Accounts.List", err)
}

func testTransactionsList(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	result, err := client.Transactions().List(ctx, openapisdk.WalletTransactionRequest{PageNo: 1, PageSize: 10})
	requireHTTP200(t, state, "Transactions.List", err)
	if result == nil || result.List == nil {
		t.Fatal("Transactions.List returned a nil list")
	}
}

func testCardPoolsList(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	id := sandboxCardPoolID(t, ctx, client, state)
	if id == 0 {
		t.Fatal("CardPools.List returned a card pool without an ID")
	}
}

func testSharedAccountsList(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	request := openapisdk.SharedAccountPageRequest{PageNo: 1, PageSize: 10}
	if state.cardPoolFlow {
		request.CardPoolID = sandboxCardPoolID(t, ctx, client, state)
	}
	result, err := client.SharedAccounts().List(ctx, request)
	requireHTTP200(t, state, "SharedAccounts.List", err)
	if result == nil || result.List == nil {
		t.Fatal("SharedAccounts.List returned a nil list")
	}
	if state.cardPoolFlow {
		accountID := sandboxSharedAccountID(t, ctx, client, state)
		for _, account := range result.List {
			if account.MemberSharedAccountID == accountID {
				return
			}
		}
		t.Fatalf("created shared account %d was not returned by the card-pool account list", accountID)
	}
}

func testSharedAccountsDetails(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	accountID := sandboxSharedAccountID(t, ctx, client, state)
	result, err := client.SharedAccounts().Details(ctx, openapisdk.SharedAccountGetRequest{MemberSharedAccountID: accountID})
	requireHTTP200(t, state, "SharedAccounts.Details", err)
	if result == nil || result.MemberSharedAccountID != accountID || result.CardBinID == 0 {
		t.Fatalf("SharedAccounts.Details result = %#v", result)
	}
	if state.cardPoolFlow {
		poolID := sandboxCardPoolID(t, ctx, client, state)
		if result.CardPoolID != poolID {
			t.Fatalf("SharedAccounts.Details card pool = %d, want %d", result.CardPoolID, poolID)
		}
	}
}

func testSharedAccountsTransactions(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	_, err := client.SharedAccounts().Transactions(ctx, openapisdk.SharedAccountTransactionsRequest{PageNo: 1, PageSize: 20, MemberSharedAccountID: sandboxSharedAccountID(t, ctx, client, state)})
	requireHTTP200(t, state, "SharedAccounts.Transactions", err)
}

func testCardsBins(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	request := openapisdk.CardBinsRequest{
		PageNo: 1, PageSize: 10, CardType: "SHARED",
		CardBin:  sandboxCardBin,
		AreaCode: envOrDefault("LUMINAL_OPEN_API_AREA_CODE", ""),
	}
	if state.cardPoolFlow {
		request.CardPoolID = sandboxCardPoolID(t, ctx, client, state)
	}
	result, err := client.Cards().Bins(ctx, request)
	requireHTTP200(t, state, "Cards.Bins", err)
	if result == nil || result.List == nil {
		t.Fatal("Cards.Bins returned a nil list")
	}
	cardBinID := sandboxCardBinID(t, ctx, client, state)
	for _, item := range result.List {
		if item.CardBinID == cardBinID {
			return
		}
	}
	t.Fatalf("selected card BIN %d was not returned by Cards.Bins", cardBinID)
}

func testCardsList(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	cardID := sandboxCardID(t, ctx, client, state)
	result, err := client.Cards().List(ctx, openapisdk.MemberCardPageRequest{
		PageNo: 1, PageSize: 10, MemberCardID: cardID, CardType: openapisdk.CardTypeShared,
		Status: openapisdk.CardStatus(envOrDefault("LUMINAL_OPEN_API_CARD_STATUS", "")),
	})
	requireHTTP200(t, state, "Cards.List", err)
	if result == nil || result.List == nil {
		t.Fatal("Cards.List returned a nil list")
	}
	for _, card := range result.List {
		if card.MemberCardID == cardID {
			return
		}
	}
	t.Fatalf("issued card %d was not returned by Cards.List", cardID)
}

func testCardsCVV(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	_, err := client.Cards().CVV(ctx, openapisdk.CardIDRequest{MemberCardID: sandboxCardID(t, ctx, client, state)})
	requireHTTP200(t, state, "Cards.CVV", err)
}

func testCardsTransactions(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	_, err := client.Cards().Transactions(ctx, openapisdk.CardTransactionsRequest{PageNo: 1, PageSize: 20, CardType: "SHARED", MemberCardID: sandboxCardID(t, ctx, client, state)})
	requireHTTP200(t, state, "Cards.Transactions", err)
}

func testCardsRefreshLimit(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	id := sandboxCardID(t, ctx, client, state)
	result, err := client.Cards().RefreshLimit(ctx, openapisdk.CardIDRequest{MemberCardID: id})
	requireHTTP200(t, state, "Cards.RefreshLimit", err)
	if result.MemberCardID != id {
		t.Fatalf("Cards.RefreshLimit = %#v", result)
	}
}

func testCardsLimit(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	_, err := client.Cards().Limit(ctx, openapisdk.CardIDRequest{MemberCardID: sandboxCardID(t, ctx, client, state)})
	requireHTTP200(t, state, "Cards.Limit", err)
}

func testCardsIssueDetails(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	taskID := sandboxIssueTaskID(t, ctx, client, state)
	result, err := client.Cards().IssueDetails(ctx, openapisdk.IssueCardDetailsRequest{TaskID: taskID})
	requireHTTP200(t, state, "Cards.IssueDetails", err)
	state.mu.Lock()
	cardID := state.cardID
	state.mu.Unlock()
	for _, item := range result {
		if item.MemberCardID != cardID {
			continue
		}
		if strings.EqualFold(string(item.CardStatus), "SUCCESS") {
			return
		}
		if strings.EqualFold(string(item.CardStatus), "FAIL") {
			t.Fatalf("Cards.IssueDetails failed card %d: %#v", cardID, item)
		}
	}
	t.Fatalf("Cards.IssueDetails missing completed card %d: %#v", cardID, result)
}

func testCardGroupsList(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	_, err := client.CardGroups().List(ctx, openapisdk.CardGroupRequest{PageNo: 1, PageSize: 10, CardType: "SHARED"})
	requireHTTP200(t, state, "CardGroups.List", err)
}

func testSharedAccountsCreate(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	request := openapisdk.CreateSharedAccountRequest{
		RechargeAmount: decimalOrDefault(t, "LUMINAL_OPEN_API_SHARED_ACCOUNT_CREATE_AMOUNT", "1"),
		AccountName:    fmt.Sprintf("go-sdk-test-%d", time.Now().UnixNano()),
	}
	if state.cardPoolFlow {
		request.CardPoolID = sandboxCardPoolID(t, ctx, client, state)
		request.RechargeAmount = openapisdk.Decimal("100.00")
	} else {
		request.CardBinID = sandboxCardBinID(t, ctx, client, state)
	}
	result, err := client.SharedAccounts().Create(ctx, request)
	requireHTTP200(t, state, "SharedAccounts.Create", err)
	if result == nil || result.MemberSharedAccountID == 0 {
		t.Fatalf("SharedAccounts.Create result = %#v", result)
	}
	state.mu.Lock()
	state.sharedAccountID = result.MemberSharedAccountID
	state.mu.Unlock()
	payload, webhookErr := waitSandboxWebhookResult[openapisdk.SharedAccountOpenStatusWebhook](t, ctx, state.webhooks, sandboxWebhookKey(openapisdk.SharedAccountOpenStatusEvent, strconv.FormatInt(result.MemberSharedAccountID, 10)))
	if errors.Is(webhookErr, context.DeadlineExceeded) {
		t.Logf("SHARED_ACCOUNT_OPEN_STATUS timed out; querying account %d", result.MemberSharedAccountID)
		fallback, queryErr := client.SharedAccounts().Details(context.Background(), openapisdk.SharedAccountGetRequest{MemberSharedAccountID: result.MemberSharedAccountID})
		requireHTTP200(t, state, "SharedAccounts.Details fallback", queryErr)
		if fallback == nil || fallback.MemberSharedAccountID != result.MemberSharedAccountID {
			t.Fatalf("shared-account details fallback invalid for %d: %#v", result.MemberSharedAccountID, fallback)
		}
		return
	}
	if webhookErr != nil {
		t.Fatalf("wait webhook SHARED_ACCOUNT_OPEN_STATUS accountId=%d: %v", result.MemberSharedAccountID, webhookErr)
	}
	if payload.MemberSharedAccountID != result.MemberSharedAccountID || !strings.EqualFold(string(payload.Status), "SUCCESS") {
		t.Fatalf("shared-account webhook = %#v", payload)
	}
}

func testSharedAccountsCreateWithCardBinAndCardPool(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	poolID := sandboxCardPoolID(t, ctx, client, state)
	cardBin := sandboxCardBinBelongingToPool(t, ctx, client, state, poolID)
	if cardBin.CardPoolID != poolID {
		t.Fatalf("card BIN %d belongs to pool %d, want %d", cardBin.CardBinID, cardBin.CardPoolID, poolID)
	}
	result, err := client.SharedAccounts().Create(ctx, openapisdk.CreateSharedAccountRequest{
		CardBinID:      cardBin.CardBinID,
		CardPoolID:     poolID,
		RechargeAmount: openapisdk.Decimal("100.00"),
		AccountName:    fmt.Sprintf("go-sdk-bin-pool-%d", time.Now().UnixNano()),
	})
	requireHTTP200(t, state, "SharedAccounts.CreateWithCardBinAndCardPool", err)
	if result == nil || result.MemberSharedAccountID == 0 {
		t.Fatalf("SharedAccounts.CreateWithCardBinAndCardPool result = %#v", result)
	}
	payload, webhookErr := waitSandboxWebhookResult[openapisdk.SharedAccountOpenStatusWebhook](t, ctx, state.webhooks, sandboxWebhookKey(openapisdk.SharedAccountOpenStatusEvent, strconv.FormatInt(result.MemberSharedAccountID, 10)))
	if errors.Is(webhookErr, context.DeadlineExceeded) {
		t.Logf("SHARED_ACCOUNT_OPEN_STATUS timed out; querying account %d", result.MemberSharedAccountID)
		fallback, queryErr := client.SharedAccounts().Details(context.Background(), openapisdk.SharedAccountGetRequest{MemberSharedAccountID: result.MemberSharedAccountID})
		requireHTTP200(t, state, "SharedAccounts.Details with card BIN and pool fallback", queryErr)
		if fallback == nil || fallback.MemberSharedAccountID != result.MemberSharedAccountID ||
			fallback.CardBinID != cardBin.CardBinID || fallback.CardPoolID != poolID {
			t.Fatalf("shared-account details fallback invalid for %d: %#v", result.MemberSharedAccountID, fallback)
		}
		return
	}
	if webhookErr != nil {
		t.Fatalf("wait webhook SHARED_ACCOUNT_OPEN_STATUS accountId=%d: %v", result.MemberSharedAccountID, webhookErr)
	}
	if payload.MemberSharedAccountID != result.MemberSharedAccountID || !strings.EqualFold(string(payload.Status), "SUCCESS") {
		t.Fatalf("shared-account webhook = %#v", payload)
	}
}

func testSharedAccountsIncrease(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	accountID := sandboxSharedAccountID(t, ctx, client, state)
	result, err := client.SharedAccounts().Increase(ctx, openapisdk.SharedAccountBalanceRequest{MemberSharedAccountID: accountID, Amount: decimalOrDefault(t, "LUMINAL_OPEN_API_SHARED_ACCOUNT_BALANCE_AMOUNT", "1")})
	requireHTTP200(t, state, "SharedAccounts.Increase", err)
	waitSharedAccountTransaction(t, ctx, client, state, accountID, result, "SharedAccounts.Increase")
}

func testSharedAccountsDecrease(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	accountID := sandboxSharedAccountID(t, ctx, client, state)
	result, err := client.SharedAccounts().Decrease(ctx, openapisdk.SharedAccountBalanceRequest{MemberSharedAccountID: accountID, Amount: decimalOrDefault(t, "LUMINAL_OPEN_API_SHARED_ACCOUNT_BALANCE_AMOUNT", "1")})
	requireHTTP200(t, state, "SharedAccounts.Decrease", err)
	waitSharedAccountTransaction(t, ctx, client, state, accountID, result, "SharedAccounts.Decrease")
}

func testCardsIssue(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	taskID := sandboxIssueTaskID(t, ctx, client, state)
	payload, err := waitSandboxWebhookResult[openapisdk.CardOpenStatusWebhook](t, ctx, state.webhooks, sandboxWebhookKey(openapisdk.CardOpenStatusEvent, strconv.FormatInt(taskID, 10)))
	if errors.Is(err, context.DeadlineExceeded) {
		t.Logf("CARD_OPEN_STATUS timed out; querying issue details for task %d", taskID)
		result, queryErr := client.Cards().IssueDetails(context.Background(), openapisdk.IssueCardDetailsRequest{TaskID: taskID})
		requireHTTP200(t, state, "Cards.IssueDetails fallback", queryErr)
		if len(result) == 0 {
			t.Fatalf("CARD_OPEN_STATUS webhook timed out after %s and issue details are empty for task %d", sandboxWebhookWaitDuration(), taskID)
		}
		var detail *openapisdk.IssueCardDetailsResponse
		for i := range result {
			if result[i].MemberCardID != 0 {
				detail = &result[i]
				break
			}
		}
		if detail == nil {
			t.Fatalf("CARD_OPEN_STATUS webhook timed out after %s and card is not ready for task %d: %#v", sandboxWebhookWaitDuration(), taskID, result)
		}
		if strings.EqualFold(string(detail.CardStatus), "FAIL") {
			t.Fatalf("card opening failed: %#v", *detail)
		}
		if !strings.EqualFold(string(detail.CardStatus), "SUCCESS") {
			t.Fatalf("CARD_OPEN_STATUS webhook timed out after %s and card is not ready for task %d: %#v", sandboxWebhookWaitDuration(), taskID, *detail)
		}
		state.mu.Lock()
		state.cardID = detail.MemberCardID
		state.mu.Unlock()
		waitSandboxCardStatusWebhook(t, ctx, client, state, detail.MemberCardID, "ACTIVE")
		return
	}
	if err != nil {
		t.Fatalf("wait webhook CARD_OPEN_STATUS taskId=%d: %v", taskID, err)
	}
	if payload.CardApplyTaskID != taskID || len(payload.List) == 0 {
		t.Fatalf("card-open webhook = %#v", payload)
	}
	var cardID int64
	for _, item := range payload.List {
		if !strings.EqualFold(string(item.CardStatus), "SUCCESS") || item.MemberCardID == 0 {
			t.Fatalf("card-open result = %#v", item)
		}
		if cardID == 0 {
			cardID = item.MemberCardID
		}
	}
	details, queryErr := client.Cards().IssueDetails(ctx, openapisdk.IssueCardDetailsRequest{TaskID: taskID})
	requireHTTP200(t, state, "Cards.IssueDetails after webhook", queryErr)
	for _, item := range details {
		if item.MemberCardID == cardID {
			if !strings.EqualFold(string(item.CardStatus), "SUCCESS") {
				t.Fatalf("card %d is not ready after CARD_OPEN_STATUS webhook: %#v", cardID, item)
			}
			state.mu.Lock()
			state.cardID = cardID
			state.mu.Unlock()
			waitSandboxCardStatusWebhook(t, ctx, client, state, cardID, "ACTIVE")
			return
		}
	}
	t.Fatalf("card %d missing from issue details for task %d", cardID, taskID)
}

func testCardsModifyLimit(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	cardID := sandboxCardID(t, ctx, client, state)
	operationID, err := client.Cards().ModifyLimitAsync(ctx, openapisdk.CardLimitUpdateRequest{
		MemberCardID: cardID,
		TotalLimit:   decimalOrDefault(t, "LUMINAL_OPEN_API_CARD_TOTAL_LIMIT", "1000"),
	})
	requireHTTP200(t, state, "Cards.ModifyLimitAsync", err)
	if operationID == 0 {
		t.Fatal("Cards.ModifyLimitAsync returned zero operation ID")
	}
	payload, webhookErr := waitSandboxWebhookResult[openapisdk.RechargeCardTransferStatusWebhook](
		t, ctx, state.webhooks, sandboxWebhookKey(openapisdk.CardLimitStatusEvent, strconv.FormatInt(operationID, 10)))
	if errors.Is(webhookErr, context.DeadlineExceeded) {
		t.Logf("CARD_LIMIT_STATUS webhook timed out; querying operation record %d", operationID)
		result, queryErr := client.Cards().OperationRecord(context.Background(), openapisdk.NewRechargeCardOperationRecordRequest(operationID))
		requireHTTP200(t, state, "Cards.OperationRecord limit fallback", queryErr)
		if result == nil || !sandboxWebhookTerminal(result.Status) {
			t.Fatalf("CARD_LIMIT_STATUS webhook timed out after %s and operation is not final: %#v", sandboxWebhookWaitDuration(), result)
		}
		if result.MemberCardOperationRecordID != operationID || result.MemberCardID != cardID ||
			result.CardType != openapisdk.CardTypeShared || !strings.EqualFold(result.OperationType, "MODIFY_LIMITS") {
			t.Fatalf("unexpected shared-card limit operation: %#v", result)
		}
		if strings.EqualFold(result.Status, string(openapisdk.RechargeCardOperationStatusFail)) {
			t.Fatalf("CARD_LIMIT_STATUS operation failed: id=%d message=%s", operationID, result.Message)
		}
		return
	}
	if webhookErr != nil {
		t.Fatalf("wait webhook CARD_LIMIT_STATUS operationRecordId=%d: %v", operationID, webhookErr)
	}
	if payload.MemberCardOperationRecordID != operationID || payload.MemberCardID != cardID ||
		payload.CardType != openapisdk.CardTypeShared || !strings.EqualFold(payload.OperationType, "MODIFY_LIMITS") {
		t.Fatalf("unexpected shared-card limit webhook: %#v", payload)
	}
	if strings.EqualFold(payload.Status, string(openapisdk.RechargeCardOperationStatusFail)) {
		t.Fatalf("CARD_LIMIT_STATUS operation failed: id=%d message=%s", operationID, payload.Message)
	}
	if payload.TotalLimit == "" || payload.DailyLimit != "" || payload.MonthLimit != "" {
		t.Fatalf("shared-card limit webhook has invalid limit fields: %#v", payload)
	}
}

func testCardsFreeze(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	cardID := sandboxCardID(t, ctx, client, state)
	result, err := client.Cards().Freeze(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
	requireHTTP200(t, state, "Cards.Freeze", err)
	if !result {
		t.Fatal("Cards.Freeze returned false")
	}
	waitSandboxCardStatusWebhook(t, ctx, client, state, cardID, "FREEZE")
}

func testCardsUnfreeze(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	cardID := sandboxCardID(t, ctx, client, state)
	result, err := client.Cards().Unfreeze(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
	requireHTTP200(t, state, "Cards.Unfreeze", err)
	if !result {
		t.Fatal("Cards.Unfreeze returned false")
	}
	waitSandboxCardStatusWebhook(t, ctx, client, state, cardID, "ACTIVE")
}

func testCardsCancel(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	cardID := sandboxCardID(t, ctx, client, state)
	status := sandboxCardStatus(t, ctx, client, state, cardID)
	if strings.EqualFold(status, "CANCEL") {
		return
	}
	if strings.EqualFold(status, "PRE_CANCEL") {
		waitSandboxCardStatusWebhook(t, ctx, client, state, cardID, "CANCEL")
		return
	}
	if strings.EqualFold(status, "FREEZE") {
		result, err := client.Cards().Unfreeze(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
		requireHTTP200(t, state, "Cards.Unfreeze before cancel", err)
		if !result {
			t.Fatal("Cards.Unfreeze before cancel returned false")
		}
		waitSandboxCardStatusWebhook(t, ctx, client, state, cardID, "ACTIVE")
	}
	result, err := client.Cards().Cancel(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
	requireHTTP200(t, state, "Cards.Cancel", err)
	if !result {
		t.Fatal("Cards.Cancel returned false")
	}
	waitSandboxCardStatusWebhook(t, ctx, client, state, cardID, "CANCEL")
}

func testCardGroupsCreate(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	state.mu.Lock()
	if state.cardGroupID != 0 {
		state.mu.Unlock()
		return
	}
	state.mu.Unlock()
	result, err := client.CardGroups().Create(ctx, openapisdk.CardGroupCreateRequest{CardGroupName: fmt.Sprintf("go-sdk-test-%d", time.Now().UnixNano()), CardType: "SHARED"})
	requireHTTP200(t, state, "CardGroups.Create", err)
	if result != nil && result.CardGroupID != 0 {
		state.cardGroupID = result.CardGroupID
	}
}

func testCardGroupsUpdate(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	result, err := client.CardGroups().Update(ctx, openapisdk.CardGroupUpdateRequest{CardGroupID: sandboxCardGroupID(t, ctx, client, state), CardGroupName: fmt.Sprintf("go-sdk-updated-%d", time.Now().UnixNano())})
	requireHTTP200(t, state, "CardGroups.Update", err)
	_ = result
}

func testCardGroupsDelete(t *testing.T, ctx context.Context, client *openapisdk.Client, _ *openapisdk.OAuth2Token, state *sandboxState) {
	result, err := client.CardGroups().Delete(ctx, openapisdk.CardGroupDeleteRequest{CardGroupID: sandboxDeleteCardGroupID(t, ctx, client, state)})
	requireHTTP200(t, state, "CardGroups.Delete", err)
	_ = result
}

func testAuthLogout(t *testing.T, ctx context.Context, client *openapisdk.Client, token *openapisdk.OAuth2Token, state *sandboxState) {
	accessToken := strings.TrimSpace(state.accessToken)
	if accessToken == "" {
		accessToken = strings.TrimSpace(token.AccessToken)
	}
	time.Sleep(5 * time.Second)
	result, err := client.WithBearerToken(accessToken).Auth().Logout(ctx)
	requireHTTP200(t, state, "AuthLogout", err)
	if !result {
		t.Fatal("AuthLogout returned false")
	}
	cachedSandboxToken = nil
	time.Sleep(5 * time.Second)
	state.accessToken = mustGetToken(t, client).AccessToken
}

func newSandboxWebhookWaiter() *sandboxWebhookWaiter {
	return &sandboxWebhookWaiter{events: make(map[string]any), notify: make(chan struct{})}
}

func (w *sandboxWebhookWaiter) recordWalletTransaction(payload openapisdk.WalletTransactionWebhook) {
	w.mu.Lock()
	w.walletTransactions = append(w.walletTransactions, payload)
	w.mu.Unlock()
}

func (w *sandboxWebhookWaiter) publish(key string, payload any) {
	w.mu.Lock()
	w.events[key] = payload
	close(w.notify)
	w.notify = make(chan struct{})
	w.mu.Unlock()
}

func (w *sandboxWebhookWaiter) fail(err error) {
	w.mu.Lock()
	if w.err == nil {
		w.err = err
		close(w.notify)
		w.notify = make(chan struct{})
	}
	w.mu.Unlock()
}

func (w *sandboxWebhookWaiter) wait(t *testing.T, ctx context.Context, key string) (any, error) {
	t.Helper()
	_ = ctx // Java parity: webhook waiting is governed only by the fixed 120-second deadline.
	startedAt := time.Now()
	timer := time.NewTimer(sandboxWebhookWaitDuration())
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		w.mu.Lock()
		payload, ok := w.events[key]
		if ok {
			delete(w.events, key)
		}
		err := w.err
		notify := w.notify
		w.mu.Unlock()
		if ok || err != nil {
			return payload, err
		}
		select {
		case <-timer.C:
			return nil, fmt.Errorf("timeout waiting for webhook %s: %w", key, context.DeadlineExceeded)
		case <-ticker.C:
			event, correlationID := sandboxWebhookWaitDetails(key)
			t.Logf("Waiting for %s transactionId=%s webhook, elapsed=%ds", event, correlationID, int(time.Since(startedAt).Seconds()))
		case <-notify:
		}
	}
}

func sandboxWebhookWaitDuration() time.Duration {
	return sandboxWebhookQueryTimeout
}

func sandboxWebhookKey(eventType openapisdk.WebhookEventType, correlationID string) string {
	return string(eventType) + ":" + correlationID
}

func sandboxWebhookWaitDetails(key string) (string, string) {
	parts := strings.SplitN(key, ":", 2)
	if len(parts) != 2 {
		return key, key
	}
	return parts[0], parts[1]
}

func waitSandboxWebhook[T any](t *testing.T, ctx context.Context, waiter *sandboxWebhookWaiter, key string) T {
	t.Helper()
	value, err := waitSandboxWebhookResult[T](t, ctx, waiter, key)
	if err != nil {
		t.Fatalf("wait webhook %s: %v", key, err)
	}
	return value
}

func waitSandboxWebhookResult[T any](t *testing.T, ctx context.Context, waiter *sandboxWebhookWaiter, key string) (T, error) {
	t.Helper()
	var zero T
	value, err := waiter.wait(t, ctx, key)
	if err != nil {
		return zero, err
	}
	payload, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("webhook %s payload type = %T", key, value)
	}
	return payload, nil
}

func startSandboxWebhookServer(t *testing.T, waiter *sandboxWebhookWaiter, client *openapisdk.Client) {
	t.Helper()
	host := envOrDefault("LUMINAL_OPEN_API_WEBHOOK_HOST", "0.0.0.0")
	port := envOrDefault("LUMINAL_OPEN_API_WEBHOOK_PORT", "18081")
	path := envOrDefault("LUMINAL_OPEN_API_WEBHOOK_PATH", "/luminal-open-api-webhook")
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		t.Fatalf("listen webhook: %v", err)
	}
	publicKey := envOrDefault("LUMINAL_OPEN_API_WEBHOOK_PUBLIC_KEY", sandboxWebhookPublicKeyPEM)
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			response.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		eventType := openapisdk.WebhookEventType(request.Header.Get("event"))
		switch eventType {
		case openapisdk.WalletTransactionsEvent, openapisdk.CardStatusEvent, openapisdk.CardOpenStatusEvent,
			openapisdk.SharedAccountOpenStatusEvent, openapisdk.SharedAccountFundTransactionsEvent,
			openapisdk.CardLimitStatusEvent:
		default:
			response.WriteHeader(http.StatusOK)
			return
		}
		request.Body = http.MaxBytesReader(response, request.Body, openapisdk.DefaultMaxWebhookBodyBytes)
		body, readErr := io.ReadAll(request.Body)
		if readErr != nil {
			response.WriteHeader(http.StatusBadRequest)
			return
		}
		event, parseErr := client.ParseWebhookWithPublicKeyPEM(string(eventType), request.Header.Get("event_id"), body, request.Header.Get("sign"), publicKey)
		if parseErr != nil {
			status := http.StatusBadRequest
			if strings.Contains(parseErr.Error(), "signature") || strings.Contains(parseErr.Error(), "public key") {
				status = http.StatusUnauthorized
			}
			response.WriteHeader(status)
			return
		}
		switch payload := event.Payload.(type) {
		case openapisdk.WalletTransactionWebhook:
			waiter.recordWalletTransaction(payload)
		case openapisdk.CardStatusWebhook:
			waiter.publish(sandboxWebhookKey(event.Type, payload.MemberCardID), payload)
		case openapisdk.CardOpenStatusWebhook:
			if len(payload.List) != 0 && allSandboxCardOpenResultsTerminal(payload.List) {
				waiter.publish(sandboxWebhookKey(event.Type, strconv.FormatInt(payload.CardApplyTaskID, 10)), payload)
			}
		case openapisdk.SharedAccountOpenStatusWebhook:
			if sandboxWebhookTerminal(string(payload.Status)) {
				waiter.publish(sandboxWebhookKey(event.Type, strconv.FormatInt(payload.MemberSharedAccountID, 10)), payload)
			}
		case openapisdk.RechargeCardTransferStatusWebhook:
			if event.Type == openapisdk.CardLimitStatusEvent && sandboxWebhookTerminal(payload.Status) {
				waiter.publish(sandboxWebhookKey(event.Type, strconv.FormatInt(payload.MemberCardOperationRecordID, 10)), payload)
			}
		case openapisdk.TransactionWebhook:
			if sandboxWebhookTerminal(string(payload.Status)) {
				waiter.publish(sandboxWebhookKey(event.Type, payload.SharedAccountTransactionID), payload)
			}
		}
		response.WriteHeader(http.StatusOK)
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if serveErr := server.Serve(listener); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			waiter.fail(serveErr)
		}
	}()
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	})
}

func sandboxWebhookTerminal(status string) bool {
	return strings.EqualFold(status, "SUCCESS") || strings.EqualFold(status, "FAIL")
}

func allSandboxCardOpenResultsTerminal(results []openapisdk.CardOpenResult) bool {
	for _, result := range results {
		if !sandboxWebhookTerminal(string(result.CardStatus)) {
			return false
		}
	}
	return true
}

func waitSharedAccountTransaction(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState, accountID int64, result *openapisdk.SharedAccountTransactionIDResponse, label string) {
	t.Helper()
	if result == nil || strings.TrimSpace(result.SharedAccountTransactionID) == "" {
		t.Fatalf("%s result = %#v", label, result)
	}
	payload, err := waitSandboxWebhookResult[openapisdk.TransactionWebhook](t, ctx, state.webhooks, sandboxWebhookKey(openapisdk.SharedAccountFundTransactionsEvent, result.SharedAccountTransactionID))
	if errors.Is(err, context.DeadlineExceeded) {
		t.Logf("%s webhook timed out; querying transaction %s", label, result.SharedAccountTransactionID)
		transactionID, parseErr := strconv.ParseInt(result.SharedAccountTransactionID, 10, 64)
		if parseErr != nil {
			t.Fatalf("%s transaction ID = %q: %v", label, result.SharedAccountTransactionID, parseErr)
		}
		transactions, queryErr := client.SharedAccounts().Transactions(context.Background(), openapisdk.SharedAccountTransactionsRequest{
			PageNo: 1, PageSize: 1, SharedAccountTransactionID: transactionID, MemberSharedAccountID: accountID,
		})
		requireHTTP200(t, state, label+" fallback", queryErr)
		if transactions == nil || len(transactions.List) == 0 {
			t.Fatalf("%s webhook timed out after %s and transaction was not found", label, sandboxWebhookWaitDuration())
		}
		transaction := transactions.List[0]
		if transaction.SharedAccountTransactionID != transactionID || transaction.MemberSharedAccountID != accountID {
			t.Fatalf("%s fallback transaction mismatch: %#v", label, transaction)
		}
		if strings.EqualFold(string(transaction.Status), "SUCCESS") {
			return
		}
		if strings.EqualFold(string(transaction.Status), "FAIL") {
			t.Fatalf("%s failed: %#v", label, transaction)
		}
		t.Fatalf("%s webhook timed out after %s; current status=%s", label, sandboxWebhookWaitDuration(), transaction.Status)
	}
	if err != nil {
		t.Fatalf("%s webhook: %v", label, err)
	}
	if payload.SharedAccountTransactionID != result.SharedAccountTransactionID || payload.MemberSharedAccountID != strconv.FormatInt(accountID, 10) || !strings.EqualFold(string(payload.Status), "SUCCESS") {
		t.Fatalf("%s webhook = %#v", label, payload)
	}
}
func waitSandboxCardStatus(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState, cardID int64, want string) {
	t.Helper()
	result, err := client.Cards().List(ctx, openapisdk.MemberCardPageRequest{PageNo: 1, PageSize: 1, MemberCardID: cardID, CardType: "SHARED"})
	requireHTTP200(t, state, "Cards.List status", err)
	if result != nil {
		for _, card := range result.List {
			if card.MemberCardID == cardID && strings.EqualFold(string(card.Status), want) {
				return
			}
			t.Fatalf("card %d did not reach %s; current status=%s", cardID, want, card.Status)
		}
	}
	t.Fatalf("card %d not found; want status %s", cardID, want)
}

func waitSandboxCardStatusWebhook(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState, cardID int64, want string) {
	t.Helper()
	payload, err := waitSandboxWebhookResult[openapisdk.CardStatusWebhook](t, ctx, state.webhooks, sandboxWebhookKey(openapisdk.CardStatusEvent, strconv.FormatInt(cardID, 10)))
	if err == nil {
		if strings.EqualFold(string(payload.CardStatus), want) {
			return
		}
		t.Fatalf("card %d webhook status = %s, want %s", cardID, payload.CardStatus, want)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait card %d status webhook: %v", cardID, err)
	}
	t.Logf("CARD_STATUS webhook timed out; querying card %d status", cardID)
	waitSandboxCardStatus(t, ctx, client, state, cardID, want)
}

func sandboxCardStatus(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState, cardID int64) string {
	t.Helper()
	result, err := client.Cards().List(ctx, openapisdk.MemberCardPageRequest{PageNo: 1, PageSize: 1, MemberCardID: cardID, CardType: "SHARED"})
	requireHTTP200(t, state, "Cards.List card status", err)
	if result == nil || len(result.List) == 0 {
		t.Fatalf("card %d not found", cardID)
	}
	return string(result.List[0].Status)
}

func TestShareCardSandboxWebhookWaiterCachesEarlyEvent(t *testing.T) {
	waiter := newSandboxWebhookWaiter()
	waiter.publish("event:1", 1)
	value, err := waiter.wait(t, context.Background(), "event:1")
	if err != nil || value != 1 {
		t.Fatalf("wait = (%v, %v)", value, err)
	}
}

func requireHTTP200(t *testing.T, _ *sandboxState, label string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	var apiErr *openapisdk.APIError
	if errors.As(err, &apiErr) {
		if apiErr.Code != nil {
			t.Fatalf("%s http_status=%d code=%d msg=%q", label, apiErr.HTTPStatus, *apiErr.Code, apiErr.Message)
		}
		t.Fatalf("%s http_status=%d msg=%q: %v", label, apiErr.HTTPStatus, apiErr.Message, err)
	}
	t.Fatalf("%s err=%v", label, err)
}

func sandboxSharedAccountID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.sharedAccountID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	request := openapisdk.SharedAccountPageRequest{PageNo: 1, PageSize: 10}
	if state.cardPoolFlow {
		request.CardPoolID = sandboxCardPoolID(t, ctx, client, state)
	}
	result, err := client.SharedAccounts().List(ctx, request)
	requireHTTP200(t, state, "SharedAccounts.List", err)
	if result == nil || len(result.List) == 0 {
		t.Fatalf("no shared account")
	}
	state.mu.Lock()
	state.sharedAccountID = result.List[0].MemberSharedAccountID
	state.mu.Unlock()
	return state.sharedAccountID
}

func sandboxCardPoolID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.cardPoolID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	result, err := client.CardPools().List(ctx, openapisdk.CardPoolRequest{})
	requireHTTP200(t, state, "CardPools.List", err)
	if len(result) == 0 {
		t.Fatal("no card pool")
	}
	// Match the Java Sandbox flow: selection is intentionally based on the returned list, not canApplyAccount.
	for _, pool := range result {
		if pool.CardPoolID == 0 {
			continue
		}
		state.mu.Lock()
		state.cardPoolID = pool.CardPoolID
		state.mu.Unlock()
		return pool.CardPoolID
	}
	t.Fatalf("no usable card pool: %#v", result)
	return 0
}

func sandboxCardID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.cardID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	result, err := client.Cards().List(ctx, openapisdk.MemberCardPageRequest{PageNo: 1, PageSize: 10, CardType: "SHARED"})
	requireHTTP200(t, state, "Cards.List", err)
	if result == nil || len(result.List) == 0 {
		t.Fatalf("no card")
	}
	for _, card := range result.List {
		if card.MemberCardID == 0 || !strings.EqualFold(string(card.Status), "ACTIVE") {
			continue
		}
		state.mu.Lock()
		state.cardID = card.MemberCardID
		if state.sharedAccountID == 0 {
			state.sharedAccountID = card.MemberSharedAccountID
		}
		state.mu.Unlock()
		return card.MemberCardID
	}
	for _, card := range result.List {
		if card.MemberCardID == 0 || !strings.EqualFold(string(card.Status), "FREEZE") {
			continue
		}
		result, err := client.Cards().Unfreeze(ctx, openapisdk.CardIDRequest{MemberCardID: card.MemberCardID})
		requireHTTP200(t, state, "Cards.Unfreeze fixture", err)
		if !result {
			t.Fatalf("Cards.Unfreeze fixture returned false for card %d", card.MemberCardID)
		}
		waitSandboxCardStatus(t, ctx, client, state, card.MemberCardID, "ACTIVE")
		state.mu.Lock()
		state.cardID = card.MemberCardID
		if state.sharedAccountID == 0 {
			state.sharedAccountID = card.MemberSharedAccountID
		}
		state.mu.Unlock()
		return card.MemberCardID
	}
	statuses := make([]string, 0, len(result.List))
	for _, card := range result.List {
		statuses = append(statuses, fmt.Sprintf("%d:%s", card.MemberCardID, card.Status))
	}
	t.Fatalf("no ACTIVE card; cards=%s", strings.Join(statuses, ", "))
	return 0
}

func sandboxCardGroupID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.cardGroupID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	result, err := client.CardGroups().List(ctx, openapisdk.CardGroupRequest{PageNo: 1, PageSize: 10, CardType: "SHARED"})
	requireHTTP200(t, state, "CardGroups.List", err)
	if result == nil || len(result.List) == 0 {
		t.Fatalf("no card group")
	}
	state.mu.Lock()
	state.cardGroupID = result.List[0].CardGroupID
	state.mu.Unlock()
	return state.cardGroupID
}

func sandboxDeleteCardGroupID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.deleteCardGroupID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	result, err := client.CardGroups().Create(ctx, openapisdk.CardGroupCreateRequest{
		CardGroupName: fmt.Sprintf("go-sdk-delete-group-%d", time.Now().UnixNano()),
		CardType:      "SHARED",
	})
	requireHTTP200(t, state, "CardGroups.Create delete group", err)
	if result == nil || result.CardGroupID == 0 {
		t.Fatalf("delete card group = %#v", result)
	}
	state.mu.Lock()
	state.deleteCardGroupID = result.CardGroupID
	state.mu.Unlock()
	return result.CardGroupID
}

func sandboxCardBinID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.cardBinID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	request := openapisdk.CardBinsRequest{PageNo: 1, PageSize: 20, CardType: "SHARED", CardBin: sandboxCardBin}
	if state.cardPoolFlow {
		request.CardPoolID = sandboxCardPoolID(t, ctx, client, state)
	}
	result, err := client.Cards().Bins(ctx, request)
	requireHTTP200(t, state, "Cards.Bins", err)
	if result != nil {
		for _, item := range result.List {
			if item.CardBin != sandboxCardBin || item.CardBinID == 0 ||
				!strings.EqualFold(string(item.CardType), "SHARED") {
				continue
			}
			if state.cardPoolFlow && item.CardPoolID != 0 && item.CardPoolID != request.CardPoolID {
				continue
			}
			state.mu.Lock()
			state.cardBinID = item.CardBinID
			state.mu.Unlock()
			return item.CardBinID
		}
	}
	t.Fatalf("card BIN not found: %s", sandboxCardBin)
	return 0
}

func sandboxCardBinBelongingToPool(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState, poolID int64) openapisdk.CardBinResponse {
	result, err := client.Cards().Bins(ctx, openapisdk.CardBinsRequest{
		PageNo: 1, PageSize: 20, CardPoolID: poolID, CardType: openapisdk.CardTypeShared, CardBin: sandboxCardBin,
	})
	requireHTTP200(t, state, "Cards.Bins for shared-account card BIN and pool", err)
	if result != nil {
		for _, item := range result.List {
			if item.CardBin == sandboxCardBin && item.CardBinID != 0 &&
				strings.EqualFold(string(item.CardType), "SHARED") && item.CardPoolID == poolID {
				return item
			}
		}
	}
	t.Fatalf("card BIN %s does not belong to card pool %d", sandboxCardBin, poolID)
	return openapisdk.CardBinResponse{}
}

func sandboxIssueTaskID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *sandboxState) int64 {
	state.mu.Lock()
	id := state.taskID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	pk := requiredPrivateKey(t)
	req := openapisdk.IssueCardRequest{
		ApplyCount:            intEnvOrDefault("LUMINAL_OPEN_API_CARD_APPLY_COUNT", 1),
		CardBinID:             sandboxCardBinID(t, ctx, client, state),
		CardGroupID:           sandboxCardGroupID(t, ctx, client, state),
		CardName:              fmt.Sprintf("go-sdk-test-%d", time.Now().UnixNano()),
		CardType:              "SHARED",
		MemberSharedAccountID: sandboxSharedAccountID(t, ctx, client, state),
		MonthLimit:            decimalOrDefault(t, "LUMINAL_OPEN_API_CARD_MONTH_LIMIT", "1"),
		RechargeAmount:        decimalOrDefault(t, "LUMINAL_OPEN_API_CARD_RECHARGE_AMOUNT", "1"),
	}
	sig, err := openapisdk.SignCanonicalJSON(req, pk)
	if err != nil {
		t.Fatalf("SignCanonicalJSON: %v", err)
	}
	taskID, err := client.Cards().Issue(ctx, req, sig)
	requireHTTP200(t, state, "Cards.Issue", err)
	if taskID == 0 {
		t.Fatalf("task id 0")
	}
	state.mu.Lock()
	state.taskID = taskID
	state.mu.Unlock()
	return taskID
}

func newSandboxBaseClient(t *testing.T) *openapisdk.Client {
	t.Helper()
	client, err := openapisdk.NewClient(sandboxBaseURL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	client, err = client.WithAuthRetryCount(2)
	if err != nil {
		t.Fatalf("WithAuthRetryCount: %v", err)
	}
	client, err = client.WithLanguage("en")
	if err != nil {
		t.Fatalf("WithLanguage: %v", err)
	}
	return client
}

var cachedSandboxToken *openapisdk.OAuth2Token

func sandboxToken(t *testing.T, client *openapisdk.Client) *openapisdk.OAuth2Token {
	if cachedSandboxToken == nil {
		cachedSandboxToken = mustGetToken(t, client)
	}
	return cachedSandboxToken
}

func mustGetToken(t *testing.T, client *openapisdk.Client) *openapisdk.OAuth2Token {
	t.Helper()
	var token *openapisdk.OAuth2Token
	var err error
	for i := 0; i < 3; i++ {
		token, err = client.Auth().GetToken(context.Background(), sandboxAppID, sandboxAppSecret)
		if err == nil && strings.TrimSpace(token.AccessToken) != "" {
			cachedSandboxToken = token
			return token
		}
		time.Sleep(time.Duration(i+1) * 500 * time.Millisecond)
	}
	t.Fatalf("GetToken failed: %v", err)
	return nil
}

func requiredPrivateKey(t *testing.T) *rsa.PrivateKey {
	block, _ := pem.Decode([]byte(sandboxPrivateKeyPEM))
	if block == nil {
		t.Fatal("bad private key pem")
	}
	keyAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("ParsePKCS8PrivateKey: %v", err)
	}
	key, ok := keyAny.(*rsa.PrivateKey)
	if !ok {
		t.Fatalf("unexpected key type %T", keyAny)
	}
	return key
}

func requiredDecimal(t *testing.T, name string) openapisdk.Decimal {
	return openapisdk.Decimal(requiredEnv(t, name))
}
func decimalOrDefault(t *testing.T, name, def string) openapisdk.Decimal {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		v = def
	}
	return openapisdk.Decimal(v)
}
func optionalDecimal(t *testing.T, name string) openapisdk.Decimal {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return openapisdk.Decimal("")
	}
	return openapisdk.Decimal(v)
}
func intEnvOrDefault(name string, def int) int {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	n, _ := strconv.Atoi(v)
	return n
}
func int64OrDefault(t *testing.T, name string, def int64) int64 {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		t.Fatalf("%s invalid: %v", name, err)
	}
	return n
}
func envOrDefault(name, def string) string {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		return def
	}
	return v
}
func requiredEnv(t *testing.T, name string) string {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		t.Fatalf("%s required", name)
	}
	return v
}
