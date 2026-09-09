package openapisdk

import (
	"context"
	"errors"
)

const sharedAccountsPath = "/open-api/v1/shared-account"

// SharedAccountsAPI exposes shared-account endpoints.
type SharedAccountsAPI struct {
	client *Client
}

// Create creates and initially funds a shared account.
func (a *SharedAccountsAPI) Create(ctx context.Context, request CreateSharedAccountRequest) (*SharedAccountIDResponse, error) {
	if request.CardBinID == 0 && request.CardPoolID == 0 {
		return nil, errors.New("at least one of cardBinId or cardPoolId must be provided")
	}
	result := new(SharedAccountIDResponse)
	if err := a.client.post(ctx, sharedAccountsPath+"/create", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// List returns shared accounts for the current member.
func (a *SharedAccountsAPI) List(ctx context.Context, request SharedAccountPageRequest) (*PageResultEx[SharedAccountResponse, any], error) {
	result := new(PageResultEx[SharedAccountResponse, any])
	if err := a.client.post(ctx, sharedAccountsPath+"/list", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Increase deposits funds into a shared account.
func (a *SharedAccountsAPI) Increase(ctx context.Context, request SharedAccountBalanceRequest) (*SharedAccountTransactionIDResponse, error) {
	result := new(SharedAccountTransactionIDResponse)
	if err := a.client.post(ctx, sharedAccountsPath+"/increase", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Decrease withdraws funds from a shared account.
func (a *SharedAccountsAPI) Decrease(ctx context.Context, request SharedAccountBalanceRequest) (*SharedAccountTransactionIDResponse, error) {
	result := new(SharedAccountTransactionIDResponse)
	if err := a.client.post(ctx, sharedAccountsPath+"/decrease", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Cancel cancels a shared account after server-side verification.
func (a *SharedAccountsAPI) Cancel(ctx context.Context, request SharedAccountCancelRequest) (bool, error) {
	var result bool
	if err := a.client.post(ctx, sharedAccountsPath+"/cancel", request, nil, true, &result); err != nil {
		return false, err
	}
	return result, nil
}

// Details returns one shared account.
func (a *SharedAccountsAPI) Details(ctx context.Context, request SharedAccountGetRequest) (*SharedAccountResponse, error) {
	result := new(SharedAccountResponse)
	if err := a.client.post(ctx, sharedAccountsPath+"/details", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Transactions returns shared-account transactions.
func (a *SharedAccountsAPI) Transactions(ctx context.Context, request SharedAccountTransactionsRequest) (*PageResultEx[SharedAccountTransactionResponse, any], error) {
	result := new(PageResultEx[SharedAccountTransactionResponse, any])
	if err := a.client.post(ctx, sharedAccountsPath+"/transactions", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}
