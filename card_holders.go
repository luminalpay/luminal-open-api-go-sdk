package openapisdk

import (
	"context"
	"strconv"
)

const cardHoldersPath = "/open-api/v1/card-holders"

// CardHoldersAPI exposes cardholder management endpoints.
type CardHoldersAPI struct {
	client *Client
}

// Add creates a cardholder and returns its identifier.
func (a *CardHoldersAPI) Add(ctx context.Context, request CardHolderCreateRequest) (int64, error) {
	var result int64
	if err := a.client.post(ctx, cardHoldersPath+"/add", request, nil, true, &result); err != nil {
		return 0, err
	}
	return result, nil
}

// Countries returns the active countries and regions supported for cardholder information.
func (a *CardHoldersAPI) Countries(ctx context.Context) ([]CardHolderCountryResponse, error) {
	result := make([]CardHolderCountryResponse, 0)
	if err := a.client.get(ctx, cardHoldersPath+"/countries", nil, true, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Modify updates all editable fields of a cardholder.
func (a *CardHoldersAPI) Modify(ctx context.Context, request CardHolderModifyRequest) error {
	return a.client.post(ctx, cardHoldersPath+"/modify", request, nil, true, nil)
}

// Detail returns cardholder details by identifier.
func (a *CardHoldersAPI) Detail(ctx context.Context, cardHolderID int64) (*CardHolderDetailResponse, error) {
	result := new(CardHolderDetailResponse)
	if err := a.client.post(ctx, cardHoldersPath+"/info/"+strconv.FormatInt(cardHolderID, 10), map[string]any{}, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Page returns cardholders owned by the current member.
func (a *CardHoldersAPI) Page(ctx context.Context, request CardHolderPageRequest) (*PageResult[CardHolderPageResponse], error) {
	result := new(PageResult[CardHolderPageResponse])
	if err := a.client.post(ctx, cardHoldersPath+"/page", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// AssociatedCards returns cards associated with a cardholder.
func (a *CardHoldersAPI) AssociatedCards(ctx context.Context, request CardHolderCardPageRequest) (*PageResult[CardHolderCardResponse], error) {
	result := new(PageResult[CardHolderCardResponse])
	if err := a.client.post(ctx, cardHoldersPath+"/card/page", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}
