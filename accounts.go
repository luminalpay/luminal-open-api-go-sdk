package openapisdk

import "context"

const accountsPath = "/open-api/v1/accounts"

// AccountsAPI exposes wallet-account endpoints.
type AccountsAPI struct {
	client *Client
}

// List returns wallet accounts for the current member.
func (a *AccountsAPI) List(ctx context.Context, request WalletInfoRequest) (*PageResultEx[WalletInfoResponse, any], error) {
	result := new(PageResultEx[WalletInfoResponse, any])
	if err := a.client.post(ctx, accountsPath, request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}
