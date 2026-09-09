package openapisdk

import "context"

const cardPoolsPath = "/open-api/v1/cards/pools"

// CardPoolsAPI exposes card-pool endpoints.
type CardPoolsAPI struct {
	client *Client
}

// List returns card pools available to the current member.
func (a *CardPoolsAPI) List(ctx context.Context, request CardPoolRequest) ([]CardPoolResponse, error) {
	result := make([]CardPoolResponse, 0)
	if err := a.client.post(ctx, cardPoolsPath, request, nil, true, &result); err != nil {
		return nil, err
	}
	return result, nil
}
