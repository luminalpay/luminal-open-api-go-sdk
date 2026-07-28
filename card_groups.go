package openapisdk

import "context"

const cardGroupsPath = "/open-api/v1/cards/group"

// CardGroupsAPI exposes card-group endpoints.
type CardGroupsAPI struct {
	client *Client
}

// List returns card groups for the current member.
func (a *CardGroupsAPI) List(ctx context.Context, request CardGroupRequest) (*PageResultEx[CardGroupResponse, any], error) {
	result := new(PageResultEx[CardGroupResponse, any])
	if err := a.client.post(ctx, cardGroupsPath, request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Create creates a card group.
func (a *CardGroupsAPI) Create(ctx context.Context, request CardGroupCreateRequest) (*CardGroupResponse, error) {
	result := new(CardGroupResponse)
	if err := a.client.post(ctx, cardGroupsPath+"/create", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Update renames a card group.
func (a *CardGroupsAPI) Update(ctx context.Context, request CardGroupUpdateRequest) (bool, error) {
	var result bool
	if err := a.client.post(ctx, cardGroupsPath+"/update", request, nil, true, &result); err != nil {
		return false, err
	}
	return result, nil
}

// Delete deletes a card group.
func (a *CardGroupsAPI) Delete(ctx context.Context, request CardGroupDeleteRequest) (bool, error) {
	var result bool
	if err := a.client.post(ctx, cardGroupsPath+"/delete", request, nil, true, &result); err != nil {
		return false, err
	}
	return result, nil
}
