package openapisdk

import "context"

const transactionsPath = "/open-api/v1/transactions"

// TransactionsAPI exposes wallet-transaction endpoints.
type TransactionsAPI struct {
	client *Client
}

// List returns wallet transactions for the current member, with optional type,
// order-number, time, and card filters.
func (a *TransactionsAPI) List(ctx context.Context, request WalletTransactionRequest) (*PageResult[WalletTransactionResponse], error) {
	result := new(PageResult[WalletTransactionResponse])
	if err := a.client.post(ctx, transactionsPath+"/list", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}
