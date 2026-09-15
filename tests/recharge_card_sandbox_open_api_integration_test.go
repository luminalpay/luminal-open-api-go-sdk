package openapisdk_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	openapisdk "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

const (
	rechargeSandboxBaseURL        = "https://sandbox-openapi.luminalads.com"
	rechargeSandboxAppID          = "lpsha6pj5mwsb7tz"
	rechargeSandboxAppSecret      = "P11g59PXY33JjqL4CRJ2Oz3nfsjsWRKe"
	rechargeSandboxCardBin        = "578391"
	rechargeSandboxWebhookPort    = "18082"
	rechargeSandboxWebhookPath    = "/luminal-open-api-webhook"
	rechargeSandboxCardType       = openapisdk.CardTypeRecharge
	rechargeSandboxLimitOpType    = "MODIFY_LIMITS"
	rechargeSandboxDefaultTimeout = 30 * time.Second
)

type rechargeSandboxState struct {
	mu                     sync.Mutex
	accessToken            string
	cardHolderID           int64
	issueCardHolderID      int64
	cardHolderCountries    []openapisdk.CardHolderCountryResponse
	cardBin                openapisdk.CardBinResponse
	cardBinLoaded          bool
	cardGroupID            int64
	issueTaskID            int64
	memberCardID           int64
	limitOperationRecordID int64
	rechargeOperationID    int64
	withdrawOperationID    int64
	webhooks               *rechargeSandboxWebhookWaiter
}

type rechargeSandboxWebhookWaiter struct {
	mu                 sync.Mutex
	events             map[string]any
	walletTransactions []openapisdk.WalletTransactionWebhook
	notify             chan struct{}
	err                error
}

// TestRechargeCardSandboxAllAPIs mirrors RechargeCardSandboxOpenApiIntegrationTest.java.
// It is deliberately independent from the shared-card integration flow.
func TestRechargeCardSandboxAllAPIs(t *testing.T) {
	ctx := context.Background()
	client := newRechargeSandboxBaseClient(t)
	state := &rechargeSandboxState{webhooks: newRechargeSandboxWebhookWaiter()}
	startRechargeSandboxWebhookServer(t, state.webhooks, client)

	cases := []struct {
		name string
		fn   func(*testing.T, context.Context, *openapisdk.Client, *rechargeSandboxState)
	}{
		{"GetTokenFromSandbox", rechargeTestGetToken},
		{"ListRechargeCardBinsFromSandbox", rechargeTestListCardBins},
		{"ListCardholderCountriesFromSandbox", rechargeTestListCardholderCountries},
		{"CreateCardholderRejectsBlankPhoneFromSandbox", rechargeTestCreateCardholderRejectsBlankPhone},
		{"CreateAndQueryCardholderFromSandbox", rechargeTestCreateAndQueryCardholder},
		{"ModifyCardholderFromSandbox", rechargeTestModifyCardholder},
		{"ModifyCardholderRejectsBlankPhoneFromSandbox", rechargeTestModifyCardholderRejectsBlankPhone},
		{"ReuseExistingCardholderForRechargeCardIssueFromSandbox", rechargeTestReuseCardholder},
		{"CreateRechargeCardGroupFromSandbox", rechargeTestCreateCardGroup},
		{"IssueRechargeCardFromSandbox", rechargeTestIssueCard},
		{"WaitForRechargeCardOpenFromSandbox", rechargeTestWaitForCardOpen},
		{"ListRechargeCardsFromSandbox", rechargeTestListCards},
		{"ListCardsAssociatedWithCardholderFromSandbox", rechargeTestListAssociatedCards},
		{"GetRechargeCardCvvFromSandbox", rechargeTestGetCVV},
		{"GetRechargeCardLimitFromSandbox", rechargeTestGetLimit},
		{"ModifyRechargeCardLimitFromSandbox", rechargeTestModifyLimit},
		{"RechargeCardFromSandbox", rechargeTestRecharge},
		{"QueryRechargeOperationRecordFromSandbox", rechargeTestQueryRecharge},
		{"WithdrawCardFromSandbox", rechargeTestWithdraw},
		{"QueryWithdrawOperationRecordFromSandbox", rechargeTestQueryWithdraw},
		{"ListRechargeCardTransactionsFromSandbox", rechargeTestListTransactions},
		{"FreezeRechargeCardFromSandbox", rechargeTestFreeze},
		{"UnfreezeRechargeCardFromSandbox", rechargeTestUnfreeze},
		{"CancelRechargeCardFromSandbox", rechargeTestCancel},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { tc.fn(t, ctx, client, state) })
	}
}

func rechargeTestGetToken(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	token, err := client.Auth().GetToken(ctx, rechargeSandboxAppIDValue(), rechargeSandboxAppSecretValue())
	rechargeRequireHTTP200(t, "Auth.GetToken", err)
	if token == nil || strings.TrimSpace(token.AccessToken) == "" {
		t.Fatalf("Auth.GetToken result = %#v", token)
	}
	state.mu.Lock()
	state.accessToken = token.AccessToken
	state.mu.Unlock()
}

func rechargeTestListCardBins(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	bin := rechargeFirstCardBin(t, ctx, client, state)
	if bin.CardBinID == 0 || bin.CardBin != rechargeSandboxCardBinValue() {
		t.Fatalf("recharge card BIN = %#v", bin)
	}
}

func rechargeTestCreateCardGroup(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	if rechargeCardGroupID(t, ctx, client, state) == 0 {
		t.Fatal("recharge card group ID is zero")
	}
}

func rechargeTestListCardholderCountries(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	country := rechargeSelectedCardHolderCountry(t, ctx, client, state)
	if country.CountryID == 0 || strings.TrimSpace(country.AreaCode) == "" || country.PhoneMaxLength <= 0 {
		t.Fatalf("cardholder country = %#v", country)
	}
}

func rechargeTestCreateCardholderRejectsBlankPhone(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	profile := rechargeCardHolderProfile(t, ctx, client, state, "Invalid blank local phone")
	profile.Phone = ""
	_, err := client.CardHolders().Add(ctx, profile)
	rechargeRequireAPIError(t, "CardHolders.Add blank phone", err, http.StatusOK, 400)
}

func rechargeTestCreateAndQueryCardholder(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	id := rechargeCardHolderID(t, ctx, client, state)
	detail, err := client.CardHolders().Detail(ctx, id)
	rechargeRequireHTTP200(t, "CardHolders.Detail", err)
	if detail == nil || detail.CardHolderID != id || detail.LastName != "Sdk" {
		t.Fatalf("CardHolders.Detail = %#v", detail)
	}
	page, err := client.CardHolders().Page(ctx, openapisdk.CardHolderPageRequest{PageNo: 1, PageSize: 20, CardHolderID: id})
	rechargeRequireHTTP200(t, "CardHolders.Page", err)
	found := false
	if page != nil {
		for _, item := range page.List {
			if item.CardHolderID == id {
				found = true
				break
			}
		}
	}
	if !found {
		t.Fatalf("CardHolders.Page does not contain cardholder %d: %#v", id, page)
	}
}

func rechargeTestModifyCardholder(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	id := rechargeCardHolderID(t, ctx, client, state)
	before, err := client.CardHolders().Detail(ctx, id)
	rechargeRequireHTTP200(t, "CardHolders.Detail before modify", err)
	if before == nil {
		t.Fatalf("cardholder %d detail is nil", id)
	}
	updatedAddress := fmt.Sprintf("SDK address updated %d", time.Now().UnixNano())
	modified := false
	defer func() {
		if !modified {
			return
		}
		restoreErr := client.CardHolders().Modify(ctx, rechargeCardHolderModifyRequest(before, before.Phone, before.AddressLine2))
		if restoreErr != nil {
			t.Errorf("restore cardholder %d: %v", id, restoreErr)
			return
		}
		state.mu.Lock()
		state.cardHolderID = id
		state.mu.Unlock()
	}()

	err = client.CardHolders().Modify(ctx, rechargeCardHolderModifyRequest(before, before.Phone, updatedAddress))
	rechargeRequireHTTP200(t, "CardHolders.Modify", err)
	modified = true
	after, err := client.CardHolders().Detail(ctx, id)
	rechargeRequireHTTP200(t, "CardHolders.Detail after modify", err)
	if after == nil || after.AddressLine2 != updatedAddress {
		t.Fatalf("modified cardholder = %#v", after)
	}
}

func rechargeTestModifyCardholderRejectsBlankPhone(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	id := rechargeCardHolderID(t, ctx, client, state)
	before, err := client.CardHolders().Detail(ctx, id)
	rechargeRequireHTTP200(t, "CardHolders.Detail before invalid modify", err)
	if before == nil {
		t.Fatalf("cardholder %d detail is nil", id)
	}
	err = client.CardHolders().Modify(ctx, rechargeCardHolderModifyRequest(before, "", before.AddressLine2))
	rechargeRequireAPIError(t, "CardHolders.Modify blank phone", err, http.StatusOK, 400)
	after, err := client.CardHolders().Detail(ctx, id)
	rechargeRequireHTTP200(t, "CardHolders.Detail after invalid modify", err)
	if after == nil || after.CountryID != before.CountryID || after.AreaCode != before.AreaCode || after.Phone != before.Phone || after.AddressLine2 != before.AddressLine2 {
		t.Fatalf("cardholder changed after invalid modify: before=%#v after=%#v", before, after)
	}
}

func rechargeTestReuseCardholder(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	bin := rechargeFirstCardBin(t, ctx, client, state)
	if bin.CustomCardholder != 1 {
		t.Logf("recharge-card BIN %s does not support explicit cardholders", bin.CardBin)
		return
	}
	existing := rechargeExistingCardHolder(t, ctx, client, state)
	expected := int64(0)
	if existing != nil {
		expected = existing.CardHolderID
	} else {
		expected = rechargeCardHolderID(t, ctx, client, state)
	}
	if rechargeCardHolderIDForIssue(t, ctx, client, state) != expected {
		t.Fatalf("cardholder selected for issue does not match existing cardholder")
	}
}

func rechargeTestIssueCard(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	if rechargeIssueTaskID(t, ctx, client, state) == 0 {
		t.Fatal("recharge card issue task ID is zero")
	}
}

func rechargeTestWaitForCardOpen(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	cardID := rechargeCardID(t, ctx, client, state)
	if cardID == 0 {
		t.Fatal("recharge card ID is zero")
	}
	rechargeWaitCardStatus(t, ctx, client, state, cardID, string(openapisdk.CardStatusActive))
}

func rechargeTestListCards(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	cardID := rechargeCardID(t, ctx, client, state)
	result, err := client.Cards().List(ctx, openapisdk.MemberCardPageRequest{
		PageNo: 1, PageSize: 20, MemberCardID: cardID, CardType: rechargeSandboxCardType,
		CardGroups: []int64{rechargeCardGroupID(t, ctx, client, state)},
	})
	rechargeRequireHTTP200(t, "Cards.List recharge", err)
	if result == nil || !rechargeHasCard(result.List, cardID) {
		t.Fatalf("Cards.List does not contain recharge card %d: %#v", cardID, result)
	}
}

func rechargeTestListAssociatedCards(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	bin := rechargeFirstCardBin(t, ctx, client, state)
	if bin.CustomCardholder != 1 {
		t.Logf("recharge-card BIN %s does not support cardholder association", bin.CardBin)
		return
	}
	result, err := client.CardHolders().AssociatedCards(ctx, openapisdk.CardHolderCardPageRequest{
		PageNo: 1, PageSize: 20, CardHolderID: rechargeCardHolderIDForIssue(t, ctx, client, state), MemberCardID: rechargeCardID(t, ctx, client, state),
	})
	rechargeRequireHTTP200(t, "CardHolders.AssociatedCards", err)
	if result == nil || !rechargeHasAssociatedCard(result.List, rechargeCardID(t, ctx, client, state)) {
		t.Fatalf("CardHolders.AssociatedCards does not contain the issued card: %#v", result)
	}
}

func rechargeTestGetCVV(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	result, err := client.Cards().CVV(ctx, openapisdk.CardIDRequest{MemberCardID: rechargeCardID(t, ctx, client, state)})
	rechargeRequireHTTP200(t, "Cards.CVV recharge", err)
	if result == nil {
		t.Fatal("Cards.CVV returned nil")
	}
}

func rechargeTestGetLimit(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	result, err := client.Cards().Limit(ctx, openapisdk.CardIDRequest{MemberCardID: rechargeCardID(t, ctx, client, state)})
	rechargeRequireHTTP200(t, "Cards.Limit recharge", err)
	if result == nil {
		t.Fatal("Cards.Limit returned nil")
	}
}

func rechargeTestModifyLimit(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	bin := rechargeFirstCardBin(t, ctx, client, state)
	if bin.CanLimit != 1 {
		t.Logf("recharge-card BIN %s does not support limit modification", bin.CardBin)
		return
	}
	operationID, err := client.Cards().ModifyLimitAsync(ctx, openapisdk.CardLimitUpdateRequest{
		MemberCardID: rechargeCardID(t, ctx, client, state),
		CardType:     string(rechargeSandboxCardType),
		DailyLimit:   decimalOrDefault(t, "LUMINAL_OPEN_API_RECHARGE_DAILY_LIMIT", "100.00"),
		MonthLimit:   decimalOrDefault(t, "LUMINAL_OPEN_API_RECHARGE_MONTH_LIMIT", "1000.00"),
	})
	rechargeRequireHTTP200(t, "Cards.ModifyLimitAsync recharge", err)
	if operationID == 0 {
		t.Fatal("Cards.ModifyLimitAsync returned zero operation ID")
	}
	state.mu.Lock()
	state.limitOperationRecordID = operationID
	state.mu.Unlock()
	result := rechargeAwaitOperation(t, ctx, client, state, operationID, rechargeSandboxLimitOpType)
	if result.Status != string(openapisdk.RechargeCardOperationStatusSuccess) {
		t.Fatalf("limit operation = %#v", result)
	}
}

func rechargeTestRecharge(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	operationID, err := client.Cards().Recharge(ctx, openapisdk.MemberCardRechargeRequest{
		MemberCardID: rechargeCardID(t, ctx, client, state),
		Amount:       decimalOrDefault(t, "LUMINAL_OPEN_API_RECHARGE_AMOUNT", "10.00"),
		Remark:       "go-sdk Sandbox recharge",
	})
	rechargeRequireHTTP200(t, "Cards.Recharge", err)
	if operationID == 0 {
		t.Fatal("Cards.Recharge returned zero operation ID")
	}
	state.mu.Lock()
	state.rechargeOperationID = operationID
	state.mu.Unlock()
	result := rechargeAwaitOperation(t, ctx, client, state, operationID, string(openapisdk.RechargeCardOperationTypeRecharge))
	if result.Status != string(openapisdk.RechargeCardOperationStatusSuccess) {
		t.Fatalf("recharge operation = %#v", result)
	}
}

func rechargeTestQueryRecharge(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	state.mu.Lock()
	operationID := state.rechargeOperationID
	state.mu.Unlock()
	if operationID == 0 {
		t.Fatal("recharge operation has not run")
	}
	result, err := client.Cards().OperationRecord(ctx, openapisdk.NewRechargeCardOperationRecordRequest(operationID))
	rechargeRequireHTTP200(t, "Cards.OperationRecord recharge", err)
	if result == nil || !strings.EqualFold(result.OperationType, string(openapisdk.RechargeCardOperationTypeRecharge)) || !strings.EqualFold(result.Status, string(openapisdk.RechargeCardOperationStatusSuccess)) {
		t.Fatalf("recharge operation record = %#v", result)
	}
}

func rechargeTestWithdraw(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	operationID, err := client.Cards().Withdraw(ctx, openapisdk.MemberCardWithdrawRequest{
		MemberCardID: rechargeCardID(t, ctx, client, state),
		Amount:       decimalOrDefault(t, "LUMINAL_OPEN_API_WITHDRAW_AMOUNT", "19.90"),
		Remark:       "go-sdk Sandbox withdrawal",
	})
	rechargeRequireHTTP200(t, "Cards.Withdraw", err)
	if operationID == 0 {
		t.Fatal("Cards.Withdraw returned zero operation ID")
	}
	state.mu.Lock()
	state.withdrawOperationID = operationID
	state.mu.Unlock()
	result := rechargeAwaitOperation(t, ctx, client, state, operationID, string(openapisdk.RechargeCardOperationTypeWithdraw))
	if result.Status != string(openapisdk.RechargeCardOperationStatusSuccess) {
		t.Fatalf("withdraw operation = %#v", result)
	}
}

func rechargeTestQueryWithdraw(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	state.mu.Lock()
	operationID := state.withdrawOperationID
	state.mu.Unlock()
	if operationID == 0 {
		t.Fatal("withdraw operation has not run")
	}
	result, err := client.Cards().OperationRecord(ctx, openapisdk.NewRechargeCardOperationRecordRequest(operationID))
	rechargeRequireHTTP200(t, "Cards.OperationRecord withdraw", err)
	if result == nil || !strings.EqualFold(result.OperationType, string(openapisdk.RechargeCardOperationTypeWithdraw)) || !strings.EqualFold(result.Status, string(openapisdk.RechargeCardOperationStatusSuccess)) {
		t.Fatalf("withdraw operation record = %#v", result)
	}
}

func rechargeTestListTransactions(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	cardID := rechargeCardID(t, ctx, client, state)
	result, err := client.Cards().Transactions(ctx, openapisdk.CardTransactionsRequest{
		PageNo: 1, PageSize: 20, CardType: rechargeSandboxCardType, MemberCardID: cardID,
	})
	rechargeRequireHTTP200(t, "Cards.Transactions recharge", err)
	if result == nil || result.List == nil {
		t.Fatalf("Cards.Transactions result = %#v", result)
	}
	if payload, ok := rechargeGetWebhook(state.webhooks, rechargeWebhookKey(openapisdk.CardTransactionsEvent, strconv.FormatInt(cardID, 10))); ok {
		transaction, valid := payload.(openapisdk.TransactionWebhook)
		if !valid || transaction.CardType != rechargeSandboxCardType || transaction.MemberCardID != strconv.FormatInt(cardID, 10) {
			t.Fatalf("recharge transaction webhook = %#v", payload)
		}
	}
	for _, transaction := range result.List {
		key := rechargeWebhookKey(openapisdk.CardSettleStatusEvent, strconv.FormatInt(transaction.MemberCardTransactionID, 10))
		if payload, ok := rechargeGetWebhook(state.webhooks, key); ok {
			settlement, valid := payload.(openapisdk.TransactionWebhook)
			if !valid || settlement.CardType != rechargeSandboxCardType || settlement.MemberCardID != strconv.FormatInt(cardID, 10) {
				t.Fatalf("recharge settlement webhook = %#v", payload)
			}
		}
	}
}

func rechargeTestFreeze(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	cardID := rechargeCardID(t, ctx, client, state)
	state.webhooks.remove(rechargeWebhookKey(openapisdk.CardStatusEvent, strconv.FormatInt(cardID, 10)))
	result, err := client.Cards().Freeze(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
	rechargeRequireHTTP200(t, "Cards.Freeze recharge", err)
	if !result {
		t.Fatal("Cards.Freeze returned false")
	}
	rechargeWaitCardStatusWebhook(t, ctx, client, state, cardID, string(openapisdk.CardStatusFreeze))
}

func rechargeTestUnfreeze(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	cardID := rechargeCardID(t, ctx, client, state)
	state.webhooks.remove(rechargeWebhookKey(openapisdk.CardStatusEvent, strconv.FormatInt(cardID, 10)))
	result, err := client.Cards().Unfreeze(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
	rechargeRequireHTTP200(t, "Cards.Unfreeze recharge", err)
	if !result {
		t.Fatal("Cards.Unfreeze returned false")
	}
	rechargeWaitCardStatusWebhook(t, ctx, client, state, cardID, string(openapisdk.CardStatusActive))
}

func rechargeTestCancel(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) {
	cardID := rechargeCardID(t, ctx, client, state)
	status := rechargeCardStatus(t, ctx, client, state, cardID)
	if strings.EqualFold(status, string(openapisdk.CardStatusCancel)) {
		return
	}
	if strings.EqualFold(status, string(openapisdk.CardStatusPreCancel)) {
		rechargeWaitCardStatusWebhook(t, ctx, client, state, cardID, string(openapisdk.CardStatusCancel))
		return
	}
	if strings.EqualFold(status, string(openapisdk.CardStatusFreeze)) {
		result, err := client.Cards().Unfreeze(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
		rechargeRequireHTTP200(t, "Cards.Unfreeze before cancel", err)
		if !result {
			t.Fatal("Cards.Unfreeze before cancel returned false")
		}
		rechargeWaitCardStatusWebhook(t, ctx, client, state, cardID, string(openapisdk.CardStatusActive))
	}
	state.webhooks.remove(rechargeWebhookKey(openapisdk.CardStatusEvent, strconv.FormatInt(cardID, 10)))
	result, err := client.Cards().Cancel(ctx, openapisdk.CardIDRequest{MemberCardID: cardID})
	rechargeRequireHTTP200(t, "Cards.Cancel recharge", err)
	if !result {
		t.Fatal("Cards.Cancel returned false")
	}
	rechargeWaitCardStatusWebhook(t, ctx, client, state, cardID, string(openapisdk.CardStatusCancel))
}

func rechargeFirstCardBin(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) openapisdk.CardBinResponse {
	state.mu.Lock()
	if state.cardBinLoaded {
		bin := state.cardBin
		state.mu.Unlock()
		return bin
	}
	state.mu.Unlock()

	expectedBin := rechargeSandboxCardBinValue()
	result, err := client.Cards().Bins(ctx, openapisdk.CardBinsRequest{PageNo: 1, PageSize: 50, CardType: rechargeSandboxCardType, CardBin: expectedBin})
	rechargeRequireHTTP200(t, "Cards.Bins recharge", err)
	if result != nil {
		for _, bin := range result.List {
			if bin.CardBin == expectedBin && bin.CardBinID != 0 {
				state.mu.Lock()
				state.cardBin = bin
				state.cardBinLoaded = true
				state.mu.Unlock()
				return bin
			}
		}
	}
	t.Fatalf("recharge-card BIN not found: %s", expectedBin)
	return openapisdk.CardBinResponse{}
}

func rechargeCardGroupID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) int64 {
	state.mu.Lock()
	id := state.cardGroupID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	result, err := client.CardGroups().Create(ctx, openapisdk.CardGroupCreateRequest{
		CardGroupName: fmt.Sprintf("go-sdk-sandbox-recharge-group-%d", time.Now().UnixNano()),
		CardType:      rechargeSandboxCardType,
	})
	rechargeRequireHTTP200(t, "CardGroups.Create recharge", err)
	if result == nil || result.CardGroupID == 0 {
		t.Fatalf("CardGroups.Create recharge = %#v", result)
	}
	state.mu.Lock()
	state.cardGroupID = result.CardGroupID
	state.mu.Unlock()
	return result.CardGroupID
}

func rechargeIssueTaskID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) int64 {
	state.mu.Lock()
	id := state.issueTaskID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	bin := rechargeFirstCardBin(t, ctx, client, state)
	req := openapisdk.IssueCardRequest{
		ApplyCount:     1,
		CardBinID:      bin.CardBinID,
		CardGroupID:    rechargeCardGroupID(t, ctx, client, state),
		CardName:       fmt.Sprintf("go-sdk-sandbox-recharge-card-%d", time.Now().UnixNano()),
		CardType:       rechargeSandboxCardType,
		DailyLimit:     decimalOrDefault(t, "LUMINAL_OPEN_API_RECHARGE_DAILY_LIMIT", "100.00"),
		MonthLimit:     decimalOrDefault(t, "LUMINAL_OPEN_API_RECHARGE_MONTH_LIMIT", "1000.00"),
		RechargeAmount: decimalOrDefault(t, "LUMINAL_OPEN_API_RECHARGE_ISSUE_AMOUNT", "10.00"),
	}
	if bin.CustomCardholder == 1 {
		req.CardHolderID = rechargeCardHolderIDForIssue(t, ctx, client, state)
	}
	taskID, err := client.Cards().IssueWithPrivateKey(ctx, req, requiredPrivateKey(t))
	rechargeRequireHTTP200(t, "Cards.Issue recharge", err)
	if taskID == 0 {
		t.Fatal("Cards.Issue recharge returned zero task ID")
	}
	state.mu.Lock()
	state.issueTaskID = taskID
	state.mu.Unlock()
	return taskID
}

func rechargeCardID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) int64 {
	state.mu.Lock()
	if state.memberCardID != 0 {
		id := state.memberCardID
		state.mu.Unlock()
		return id
	}
	taskID := state.issueTaskID
	state.mu.Unlock()
	if taskID == 0 {
		taskID = rechargeIssueTaskID(t, ctx, client, state)
	}

	key := rechargeWebhookKey(openapisdk.CardOpenStatusEvent, strconv.FormatInt(taskID, 10))
	payload, err := rechargeWaitWebhook[openapisdk.CardOpenStatusWebhook](t, state.webhooks, key)
	if errors.Is(err, context.DeadlineExceeded) {
		t.Logf("CARD_OPEN_STATUS timed out; querying issue details for task %d", taskID)
		return rechargeCardIDFromIssueDetails(t, ctx, client, state, taskID, err)
	}
	if err != nil {
		t.Fatalf("wait webhook CARD_OPEN_STATUS taskId=%d: %v", taskID, err)
	}
	if payload.CardApplyTaskID != taskID || len(payload.List) == 0 {
		t.Fatalf("CARD_OPEN_STATUS webhook = %#v", payload)
	}
	for _, item := range payload.List {
		if item.MemberCardID == 0 {
			continue
		}
		if !strings.EqualFold(string(item.CardStatus), string(openapisdk.CardStatusActive)) && !strings.EqualFold(string(item.CardStatus), "SUCCESS") {
			t.Fatalf("recharge card opening failed: %#v", item)
		}
		state.mu.Lock()
		state.memberCardID = item.MemberCardID
		state.mu.Unlock()
		return item.MemberCardID
	}
	t.Fatalf("CARD_OPEN_STATUS webhook contains no recharge card: %#v", payload)
	return 0
}

func rechargeCardIDFromIssueDetails(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState, taskID int64, timeout error) int64 {
	details, err := client.Cards().IssueDetails(ctx, openapisdk.IssueCardDetailsRequest{TaskID: taskID})
	rechargeRequireHTTP200(t, "Cards.IssueDetails recharge fallback", err)
	for _, detail := range details {
		if detail.MemberCardID == 0 || strings.EqualFold(string(detail.CardStatus), string(openapisdk.CardStatusApplying)) {
			continue
		}
		if strings.EqualFold(string(detail.CardStatus), "FAIL") || strings.Contains(strings.ToUpper(string(detail.CardStatus)), "CANCEL") {
			t.Fatalf("recharge card opening failed: %#v", detail)
		}
		state.mu.Lock()
		state.memberCardID = detail.MemberCardID
		state.mu.Unlock()
		return detail.MemberCardID
	}
	t.Fatalf("CARD_OPEN_STATUS webhook timed out after %s and recharge card is not ready for task %d: %v", rechargeSandboxWebhookWaitDuration(), taskID, timeout)
	return 0
}

func rechargeAwaitOperation(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState, operationID int64, expectedType string) *openapisdk.RechargeCardOperationRecordResponse {
	key := rechargeWebhookKey(rechargeOperationEvent(expectedType), strconv.FormatInt(operationID, 10))
	payload, err := rechargeWaitWebhook[openapisdk.RechargeCardTransferStatusWebhook](t, state.webhooks, key)
	if errors.Is(err, context.DeadlineExceeded) {
		t.Logf("%s webhook timed out; querying operation record %d", expectedType, operationID)
		result, queryErr := client.Cards().OperationRecord(ctx, openapisdk.NewRechargeCardOperationRecordRequest(operationID))
		rechargeRequireHTTP200(t, expectedType+" operation fallback", queryErr)
		if result == nil || !rechargeIsFinalOperation(result.Status) {
			t.Fatalf("%s webhook timed out after %s and operation is not final: %#v", expectedType, rechargeSandboxWebhookWaitDuration(), result)
		}
		rechargeValidateOperation(t, state, operationID, result.MemberCardOperationRecordID, expectedType, result.MemberCardID, result.CardType, result.OperationType, result.Status, result.Message)
		return result
	}
	if err != nil {
		t.Fatalf("wait webhook %s operationRecordId=%d: %v", expectedType, operationID, err)
	}
	rechargeValidateOperation(t, state, operationID, payload.MemberCardOperationRecordID, expectedType, payload.MemberCardID, payload.CardType, payload.OperationType, payload.Status, payload.Message)
	if strings.EqualFold(expectedType, rechargeSandboxLimitOpType) {
		if payload.TotalLimit == "" || payload.DailyLimit == "" || payload.MonthLimit == "" {
			t.Fatalf("recharge-card limit webhook is missing limit fields: %#v", payload)
		}
	}
	return &openapisdk.RechargeCardOperationRecordResponse{
		MemberCardOperationRecordID: payload.MemberCardOperationRecordID,
		MemberCardID:                payload.MemberCardID,
		CardType:                    payload.CardType,
		OperationType:               payload.OperationType,
		Amount:                      payload.Amount,
		CurrencyCode:                payload.CurrencyCode,
		Balance:                     payload.Balance,
		Status:                      payload.Status,
		Message:                     payload.Message,
	}
}

func rechargeValidateOperation(t *testing.T, state *rechargeSandboxState, expectedID, actualID int64, expectedType string, cardID int64, cardType openapisdk.CardType, actualType, status, message string) {
	state.mu.Lock()
	expectedCardID := state.memberCardID
	state.mu.Unlock()
	if actualID != expectedID || cardID != expectedCardID || cardType != rechargeSandboxCardType || !strings.EqualFold(actualType, expectedType) {
		t.Fatalf("unexpected %s operation: operationID=%d actualID=%d cardID=%d cardType=%s operationType=%s", expectedType, expectedID, actualID, cardID, cardType, actualType)
	}
	if strings.EqualFold(status, string(openapisdk.RechargeCardOperationStatusFail)) {
		t.Fatalf("%s operation failed: id=%d message=%s", expectedType, expectedID, message)
	}
	if !rechargeIsFinalOperation(status) {
		t.Fatalf("%s operation is not final: id=%d status=%s", expectedType, expectedID, status)
	}
}

func rechargeOperationEvent(operationType string) openapisdk.WebhookEventType {
	switch strings.ToUpper(operationType) {
	case string(openapisdk.RechargeCardOperationTypeRecharge):
		return openapisdk.CardRechargeStatusEvent
	case string(openapisdk.RechargeCardOperationTypeWithdraw):
		return openapisdk.CardWithdrawStatusEvent
	case rechargeSandboxLimitOpType:
		return openapisdk.CardLimitStatusEvent
	default:
		return openapisdk.CardRechargeStatusEvent
	}
}

func rechargeIsFinalOperation(status string) bool {
	return strings.EqualFold(status, string(openapisdk.RechargeCardOperationStatusSuccess)) || strings.EqualFold(status, string(openapisdk.RechargeCardOperationStatusFail))
}

func rechargeWaitCardStatusWebhook(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState, cardID int64, want string) {
	key := rechargeWebhookKey(openapisdk.CardStatusEvent, strconv.FormatInt(cardID, 10))
	payload, err := rechargeWaitWebhook[openapisdk.CardStatusWebhook](t, state.webhooks, key)
	if err == nil {
		if strings.EqualFold(string(payload.CardStatus), want) {
			return
		}
		t.Fatalf("card %d webhook status=%s, want=%s", cardID, payload.CardStatus, want)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("wait card %d status webhook: %v", cardID, err)
	}
	rechargeWaitCardStatus(t, ctx, client, state, cardID, want)
}

func rechargeWaitCardStatus(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState, cardID int64, want string) {
	deadline := time.Now().Add(rechargeSandboxWebhookWaitDuration())
	for time.Now().Before(deadline) {
		status := rechargeCardStatus(t, ctx, client, state, cardID)
		if strings.EqualFold(status, want) {
			return
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("card %d did not reach status %s", cardID, want)
}

func rechargeCardStatus(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState, cardID int64) string {
	result, err := client.Cards().List(ctx, openapisdk.MemberCardPageRequest{PageNo: 1, PageSize: 1, MemberCardID: cardID, CardType: rechargeSandboxCardType})
	rechargeRequireHTTP200(t, "Cards.List recharge status", err)
	if result == nil || len(result.List) == 0 {
		t.Fatalf("recharge card %d not found", cardID)
	}
	return string(result.List[0].Status)
}

func rechargeCardHolderID(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) int64 {
	state.mu.Lock()
	id := state.cardHolderID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	id, err := client.CardHolders().Add(ctx, rechargeCardHolderProfile(t, ctx, client, state, "Created by Go SDK Sandbox test"))
	rechargeRequireHTTP200(t, "CardHolders.Add", err)
	if id == 0 {
		t.Fatal("CardHolders.Add returned zero ID")
	}
	state.mu.Lock()
	state.cardHolderID = id
	state.mu.Unlock()
	return id
}

func rechargeCardHolderIDForIssue(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) int64 {
	state.mu.Lock()
	id := state.issueCardHolderID
	state.mu.Unlock()
	if id != 0 {
		return id
	}
	existing := rechargeExistingCardHolder(t, ctx, client, state)
	if existing != nil && existing.CardHolderID != 0 {
		id = existing.CardHolderID
	} else {
		id = rechargeCardHolderID(t, ctx, client, state)
	}
	state.mu.Lock()
	state.issueCardHolderID = id
	state.mu.Unlock()
	return id
}

func rechargeExistingCardHolder(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) *openapisdk.CardHolderDetailResponse {
	page, err := client.CardHolders().Page(ctx, openapisdk.CardHolderPageRequest{PageNo: 1, PageSize: 1})
	rechargeRequireHTTP200(t, "CardHolders.Page existing", err)
	if page == nil || len(page.List) == 0 || page.List[0].CardHolderID == 0 {
		return nil
	}
	detail, err := client.CardHolders().Detail(ctx, page.List[0].CardHolderID)
	rechargeRequireHTTP200(t, "CardHolders.Detail existing", err)
	return detail
}

func rechargeCardHolderProfile(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState, addressLine2 string) openapisdk.CardHolderCreateRequest {
	suffix := time.Now().UnixMilli() % 1_000_000
	template := rechargeExistingCardHolder(t, ctx, client, state)
	country := rechargeSelectedCardHolderCountry(t, ctx, client, state)
	postalCode, region, city, address := "10001", "New York", "New York", "350 Fifth Avenue"
	if template != nil {
		postalCode, region, city, address = template.PostalCode, template.State, template.City, template.AddressLine1
	}
	return openapisdk.CardHolderCreateRequest{
		LastName: "Sdk", FirstName: "Sandbox" + rechargeAlphabeticSuffix(suffix),
		BirthDate: openapisdk.LocalDate("1990-01-15"), Mail: fmt.Sprintf("sdk-sandbox-%d@example.com", suffix),
		Phone: rechargeLocalPhone(country, suffix), AreaCode: country.AreaCode, CountryID: country.CountryID,
		PostalCode: postalCode, State: region, City: city, AddressLine1: address, AddressLine2: addressLine2,
	}
}

func rechargeCardHolderModifyRequest(profile *openapisdk.CardHolderDetailResponse, phone, addressLine2 string) openapisdk.CardHolderModifyRequest {
	return openapisdk.CardHolderModifyRequest{
		CardHolderID: profile.CardHolderID, LastName: profile.LastName, FirstName: profile.FirstName,
		BirthDate: profile.BirthDate, Mail: profile.Mail, Phone: phone, AreaCode: profile.AreaCode,
		CountryID: profile.CountryID, PostalCode: profile.PostalCode, State: profile.State, City: profile.City,
		AddressLine1: profile.AddressLine1, AddressLine2: addressLine2,
	}
}

func rechargeSelectedCardHolderCountry(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) openapisdk.CardHolderCountryResponse {
	countries := rechargeCardHolderCountries(t, ctx, client, state)
	rechargeCountryID := strings.TrimSpace(envOrDefault("LUMINAL_OPEN_API_CARD_HOLDER_COUNTRY_ID", ""))
	areaCode := strings.TrimSpace(envOrDefault("LUMINAL_OPEN_API_CARD_HOLDER_AREA_CODE", ""))
	if rechargeCountryID != "" {
		id, parseErr := strconv.ParseInt(rechargeCountryID, 10, 64)
		if parseErr != nil {
			t.Fatalf("LUMINAL_OPEN_API_CARD_HOLDER_COUNTRY_ID invalid: %v", parseErr)
		}
		for _, country := range countries {
			if country.CountryID == id {
				if areaCode != "" && country.AreaCode != areaCode {
					t.Fatalf("configured cardholder area code %s does not match country %d (%s)", areaCode, id, country.AreaCode)
				}
				return country
			}
		}
		t.Fatalf("configured cardholder country ID is not returned: %d", id)
	}
	if areaCode != "" {
		var matches []openapisdk.CardHolderCountryResponse
		for _, country := range countries {
			if country.AreaCode == areaCode {
				matches = append(matches, country)
			}
		}
		if len(matches) != 1 {
			t.Fatalf("configured cardholder area code must match exactly one country: %s", areaCode)
		}
		return matches[0]
	}
	if existing := rechargeExistingCardHolder(t, ctx, client, state); existing != nil && existing.CountryID != 0 {
		for _, country := range countries {
			if country.CountryID == existing.CountryID {
				return country
			}
		}
	}
	for _, country := range countries {
		if strings.EqualFold(country.CountryCode, "HK") {
			return country
		}
	}
	return countries[0]
}

func rechargeCardHolderCountries(t *testing.T, ctx context.Context, client *openapisdk.Client, state *rechargeSandboxState) []openapisdk.CardHolderCountryResponse {
	state.mu.Lock()
	if len(state.cardHolderCountries) != 0 {
		countries := append([]openapisdk.CardHolderCountryResponse(nil), state.cardHolderCountries...)
		state.mu.Unlock()
		return countries
	}
	state.mu.Unlock()
	result, err := client.CardHolders().Countries(ctx)
	rechargeRequireHTTP200(t, "CardHolders.Countries", err)
	if len(result) == 0 {
		t.Fatal("CardHolders.Countries returned no countries")
	}
	state.mu.Lock()
	state.cardHolderCountries = append([]openapisdk.CardHolderCountryResponse(nil), result...)
	state.mu.Unlock()
	return result
}

func rechargeLocalPhone(country openapisdk.CardHolderCountryResponse, suffix int64) string {
	seed := strconv.FormatInt(suffix%1_000_000, 10)
	phone := "5"
	for len(phone) < country.PhoneMaxLength {
		phone += seed
	}
	return phone[:country.PhoneMaxLength]
}

func rechargeAlphabeticSuffix(value int64) string {
	remaining := value % (26 * 26 * 26)
	var builder strings.Builder
	for i := 0; i < 3; i++ {
		builder.WriteByte(byte('A' + remaining%26))
		remaining /= 26
	}
	return builder.String()
}

func rechargeHasCard(cards []openapisdk.MemberCardResponse, cardID int64) bool {
	for _, card := range cards {
		if card.MemberCardID == cardID {
			return true
		}
	}
	return false
}

func rechargeHasAssociatedCard(cards []openapisdk.CardHolderCardResponse, cardID int64) bool {
	for _, card := range cards {
		if card.MemberCardID == cardID {
			return true
		}
	}
	return false
}

func newRechargeSandboxBaseClient(t *testing.T) *openapisdk.Client {
	t.Helper()
	client, err := openapisdk.NewClient(envOrDefault("LUMINAL_OPEN_API_BASE_URL", rechargeSandboxBaseURL))
	if err != nil {
		t.Fatalf("NewClient recharge: %v", err)
	}
	client = client.WithAppCredentials(rechargeSandboxAppIDValue(), rechargeSandboxAppSecretValue())
	client, err = client.WithAuthRetryCount(2)
	if err != nil {
		t.Fatalf("WithAuthRetryCount recharge: %v", err)
	}
	client, err = client.WithLanguage("en")
	if err != nil {
		t.Fatalf("WithLanguage recharge: %v", err)
	}
	return client
}

func rechargeSandboxAppIDValue() string {
	return envOrDefault("LUMINAL_OPEN_API_APP_ID", rechargeSandboxAppID)
}

func rechargeSandboxAppSecretValue() string {
	return envOrDefault("LUMINAL_OPEN_API_APP_SECRET", rechargeSandboxAppSecret)
}

func rechargeSandboxCardBinValue() string {
	return envOrDefault("LUMINAL_OPEN_API_RECHARGE_CARD_BIN", rechargeSandboxCardBin)
}

func newRechargeSandboxWebhookWaiter() *rechargeSandboxWebhookWaiter {
	return &rechargeSandboxWebhookWaiter{events: make(map[string]any), notify: make(chan struct{})}
}

func (w *rechargeSandboxWebhookWaiter) recordWalletTransaction(payload openapisdk.WalletTransactionWebhook) {
	w.mu.Lock()
	w.walletTransactions = append(w.walletTransactions, payload)
	w.mu.Unlock()
}

func (w *rechargeSandboxWebhookWaiter) publish(key string, payload any) {
	w.mu.Lock()
	w.events[key] = payload
	close(w.notify)
	w.notify = make(chan struct{})
	w.mu.Unlock()
}

func (w *rechargeSandboxWebhookWaiter) remove(key string) {
	w.mu.Lock()
	delete(w.events, key)
	w.mu.Unlock()
}

func (w *rechargeSandboxWebhookWaiter) fail(err error) {
	w.mu.Lock()
	if w.err == nil {
		w.err = err
		close(w.notify)
		w.notify = make(chan struct{})
	}
	w.mu.Unlock()
}

func (w *rechargeSandboxWebhookWaiter) wait(t *testing.T, key string) (any, error) {
	t.Helper()
	timer := time.NewTimer(rechargeSandboxWebhookWaitDuration())
	defer timer.Stop()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	startedAt := time.Now()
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
			event, correlationID := rechargeWebhookWaitDetails(key)
			t.Logf("Waiting for %s transactionId=%s webhook, elapsed=%ds", event, correlationID, int(time.Since(startedAt).Seconds()))
		case <-notify:
		}
	}
}

func rechargeSandboxWebhookWaitDuration() time.Duration {
	seconds := intEnvOrDefault("LUMINAL_OPEN_API_WEBHOOK_TIMEOUT_SECONDS", int(rechargeSandboxDefaultTimeout/time.Second))
	if seconds <= 0 {
		return rechargeSandboxDefaultTimeout
	}
	return time.Duration(seconds) * time.Second
}

func rechargeWebhookKey(eventType openapisdk.WebhookEventType, correlationID string) string {
	return string(eventType) + ":" + correlationID
}

func rechargeWebhookWaitDetails(key string) (string, string) {
	parts := strings.SplitN(key, ":", 2)
	if len(parts) != 2 {
		return key, key
	}
	return parts[0], parts[1]
}

func rechargeWaitWebhook[T any](t *testing.T, waiter *rechargeSandboxWebhookWaiter, key string) (T, error) {
	var zero T
	value, err := waiter.wait(t, key)
	if err != nil {
		return zero, err
	}
	payload, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("webhook %s payload type = %T", key, value)
	}
	return payload, nil
}

func rechargeGetWebhook(waiter *rechargeSandboxWebhookWaiter, key string) (any, bool) {
	waiter.mu.Lock()
	payload, ok := waiter.events[key]
	if ok {
		delete(waiter.events, key)
	}
	waiter.mu.Unlock()
	return payload, ok
}

func startRechargeSandboxWebhookServer(t *testing.T, waiter *rechargeSandboxWebhookWaiter, client *openapisdk.Client) {
	t.Helper()
	host := envOrDefault("LUMINAL_OPEN_API_RECHARGE_WEBHOOK_HOST", "0.0.0.0")
	port := envOrDefault("LUMINAL_OPEN_API_RECHARGE_WEBHOOK_PORT", rechargeSandboxWebhookPort)
	path := envOrDefault("LUMINAL_OPEN_API_RECHARGE_WEBHOOK_PATH", rechargeSandboxWebhookPath)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		t.Fatalf("listen recharge webhook: %v", err)
	}
	publicKey := envOrDefault("LUMINAL_OPEN_API_WEBHOOK_PUBLIC_KEY", sandboxWebhookPublicKeyPEM)
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			response.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		eventType := openapisdk.WebhookEventType(request.Header.Get("event"))
		if !rechargeWebhookEvent(eventType) {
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
			if strings.Contains(strings.ToLower(parseErr.Error()), "signature") || strings.Contains(strings.ToLower(parseErr.Error()), "public key") {
				status = http.StatusUnauthorized
			}
			response.WriteHeader(status)
			return
		}
		recordRechargeWebhook(waiter, event.Type, event.Payload)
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

func rechargeWebhookEvent(eventType openapisdk.WebhookEventType) bool {
	switch eventType {
	case openapisdk.CardOpenStatusEvent, openapisdk.CardStatusEvent, openapisdk.CardRechargeStatusEvent,
		openapisdk.CardWithdrawStatusEvent, openapisdk.CardLimitStatusEvent, openapisdk.CardTransactionsEvent,
		openapisdk.CardSettleStatusEvent, openapisdk.WalletTransactionsEvent:
		return true
	default:
		return false
	}
}

func recordRechargeWebhook(waiter *rechargeSandboxWebhookWaiter, eventType openapisdk.WebhookEventType, payload any) {
	switch value := payload.(type) {
	case openapisdk.CardOpenStatusWebhook:
		if len(value.List) == 0 || !rechargeCardOpenResultsTerminal(value.List) {
			return
		}
		waiter.publish(rechargeWebhookKey(eventType, strconv.FormatInt(value.CardApplyTaskID, 10)), value)
	case openapisdk.CardStatusWebhook:
		waiter.publish(rechargeWebhookKey(eventType, value.MemberCardID), value)
	case openapisdk.RechargeCardTransferStatusWebhook:
		if rechargeOperationFinal(value.Status) {
			waiter.publish(rechargeWebhookKey(eventType, strconv.FormatInt(value.MemberCardOperationRecordID, 10)), value)
		}
	case openapisdk.TransactionWebhook:
		if eventType == openapisdk.CardTransactionsEvent {
			waiter.publish(rechargeWebhookKey(eventType, value.MemberCardID), value)
		} else if eventType == openapisdk.CardSettleStatusEvent {
			waiter.publish(rechargeWebhookKey(eventType, value.MemberCardTransactionID), value)
		}
	case openapisdk.WalletTransactionWebhook:
		waiter.recordWalletTransaction(value)
	}
}

func rechargeCardOpenResultsTerminal(results []openapisdk.CardOpenResult) bool {
	for _, result := range results {
		status := string(result.CardStatus)
		if !strings.EqualFold(status, "SUCCESS") && !strings.EqualFold(status, "FAIL") {
			return false
		}
	}
	return true
}

func rechargeOperationFinal(status string) bool {
	return strings.EqualFold(status, string(openapisdk.RechargeCardOperationStatusSuccess)) || strings.EqualFold(status, string(openapisdk.RechargeCardOperationStatusFail))
}

func rechargeRequireHTTP200(t *testing.T, label string, err error) {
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

func rechargeRequireAPIError(t *testing.T, label string, err error, httpStatus, apiCode int) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected API error", label)
	}
	var apiErr *openapisdk.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("%s: expected APIError, got %T: %v", label, err, err)
	}
	if apiErr.HTTPStatus != httpStatus || apiErr.Code == nil || *apiErr.Code != apiCode {
		t.Fatalf("%s: http_status=%d code=%v, want http_status=%d code=%d", label, apiErr.HTTPStatus, apiErr.Code, httpStatus, apiCode)
	}
}
