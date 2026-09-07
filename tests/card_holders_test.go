package openapisdk_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	. "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
)

type cardHolderEndpointExpectation struct {
	method       string
	path         string
	body         []byte
	responseData string
}

func newCardHolderEndpointClient(t *testing.T, expectation cardHolderEndpointExpectation) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != expectation.method {
			t.Errorf("method = %s, want %s", request.Method, expectation.method)
		}
		if request.URL.Path != expectation.path {
			t.Errorf("path = %s, want %s", request.URL.Path, expectation.path)
		}
		if got := request.Header.Get("Authorization"); got != "Bearer access" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer access")
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		if !bytes.Equal(body, expectation.body) {
			t.Errorf("body = %s, want %s", body, expectation.body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"code":0,"msg":"ok","data":%s}`, expectation.responseData)
	}))
	t.Cleanup(server.Close)
	client, err := NewClient(server.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client.WithBearerToken("access")
}

func TestCardHoldersCountriesUsesGET(t *testing.T) {
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodGet,
		path:         "/open-api/v1/card-holders/countries",
		responseData: `[{"countryId":244,"countryName":"Hong Kong","areaCode":"852","phoneMaxLength":8}]`,
	})

	result, err := client.CardHolders().Countries(context.Background())
	if err != nil {
		t.Fatalf("Countries: %v", err)
	}
	if len(result) != 1 || result[0].CountryID != 244 || result[0].AreaCode != "852" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardHoldersAdd(t *testing.T) {
	request := CardHolderCreateRequest{
		LastName:  "Smith",
		FirstName: "John",
		BirthDate: LocalDate("1990-01-15"),
		Mail:      "john.smith@example.com",
		CountryID: 100000000000000001,
	}
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodPost,
		path:         "/open-api/v1/card-holders/add",
		body:         canonicalTestBody(t, request),
		responseData: "801",
	})

	result, err := client.CardHolders().Add(context.Background(), request)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if result != 801 {
		t.Fatalf("result = %d, want 801", result)
	}
}

func TestCardHoldersModify(t *testing.T) {
	request := CardHolderModifyRequest{CardHolderID: 801, AddressLine2: "Suite 12"}
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodPost,
		path:         "/open-api/v1/card-holders/modify",
		body:         canonicalTestBody(t, request),
		responseData: "null",
	})

	if err := client.CardHolders().Modify(context.Background(), request); err != nil {
		t.Fatalf("Modify: %v", err)
	}
}

func TestCardHoldersDetail(t *testing.T) {
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodPost,
		path:         "/open-api/v1/card-holders/info/801",
		body:         []byte(`{}`),
		responseData: `{"cardHolderId":801,"lastName":"Smith","birthDate":"1990-01-15","createTime":1788220800000}`,
	})

	result, err := client.CardHolders().Detail(context.Background(), 801)
	if err != nil {
		t.Fatalf("Detail: %v", err)
	}
	if result.CardHolderID != 801 || result.BirthDate != LocalDate("1990-01-15") || result.CreateTime == "" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardHoldersDetailDecodesJavaLocalDateArray(t *testing.T) {
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodPost,
		path:         "/open-api/v1/card-holders/info/801",
		body:         []byte(`{}`),
		responseData: `{"cardHolderId":"801","lastName":"Sdk","birthDate":[1990,1,15]}`,
	})

	result, err := client.CardHolders().Detail(context.Background(), 801)
	if err != nil {
		t.Fatalf("Detail: %v", err)
	}
	if result.BirthDate != LocalDate("1990-01-15") {
		t.Fatalf("BirthDate = %q, want %q", result.BirthDate, LocalDate("1990-01-15"))
	}
}

func TestCardHoldersPage(t *testing.T) {
	request := CardHolderPageRequest{
		PageNo:       1,
		PageSize:     20,
		CardHolderID: 801,
		CreateTime:   []int64{1788134400000, 1788220800000},
	}
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodPost,
		path:         "/open-api/v1/card-holders/page",
		body:         canonicalTestBody(t, request),
		responseData: `{"total":1,"list":[{"cardHolderId":801,"fullName":"John Smith","createTime":1788220800000}]}`,
	})

	result, err := client.CardHolders().Page(context.Background(), request)
	if err != nil {
		t.Fatalf("Page: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].FullName != "John Smith" {
		t.Fatalf("result = %#v", result)
	}
}

func TestCardHoldersAssociatedCards(t *testing.T) {
	request := CardHolderCardPageRequest{PageNo: 1, PageSize: 20, CardHolderID: 801, MemberCardID: 901}
	client := newCardHolderEndpointClient(t, cardHolderEndpointExpectation{
		method:       http.MethodPost,
		path:         "/open-api/v1/card-holders/card/page",
		body:         canonicalTestBody(t, request),
		responseData: `{"total":1,"list":[{"memberCardId":901,"maskCardNo":"515783******1234","openTime":1788220800000}]}`,
	})

	result, err := client.CardHolders().AssociatedCards(context.Background(), request)
	if err != nil {
		t.Fatalf("AssociatedCards: %v", err)
	}
	if result.Total != 1 || len(result.List) != 1 || result.List[0].MemberCardID != 901 {
		t.Fatalf("result = %#v", result)
	}
}
