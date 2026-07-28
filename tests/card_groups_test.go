package openapisdk_test

import (
	"context"
	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
	"testing"
)

func TestCardGroupsAPIList(t *testing.T) {
	request := CardGroupRequest{PageNo: 1, PageSize: 10, CardType: "SHARED"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/group",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"total":1,"list":[{"cardGroupId":4,"cardGroupName":"Ops"}]}`,
	})
	result, err := client.WithBearerToken("access").CardGroups().List(context.Background(), request)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if result.Total != 1 || result.List[0].CardGroupID != 4 {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardGroupsAPICreate(t *testing.T) {
	request := CardGroupCreateRequest{CardGroupName: "Ops", CardType: "SHARED"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/group/create",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  `{"cardGroupId":4,"cardGroupName":"Ops"}`,
	})
	result, err := client.WithBearerToken("access").CardGroups().Create(context.Background(), request)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if result.CardGroupID != 4 || result.CardGroupName != "Ops" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardGroupsAPIUpdate(t *testing.T) {
	request := CardGroupUpdateRequest{CardGroupID: 4, CardGroupName: "Operations"}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/group/update",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})
	result, err := client.WithBearerToken("access").CardGroups().Update(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("Update = %v, err = %v", result, err)
	}
}

func TestCardGroupsAPIDelete(t *testing.T) {
	request := CardGroupDeleteRequest{CardGroupID: 4}
	client := newEndpointClient(t, endpointExpectation{
		path:          "/open-api/v1/cards/group/delete",
		authorization: "Bearer access",
		body:          canonicalTestBody(t, request),
		responseData:  "true",
	})
	result, err := client.WithBearerToken("access").CardGroups().Delete(context.Background(), request)
	if err != nil || !result {
		t.Fatalf("Delete = %v, err = %v", result, err)
	}
}
