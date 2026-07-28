package openapisdk

import (
	"context"
	"crypto/rsa"
	"errors"
	"strings"
)

const cardsPath = "/open-api/v1/cards"

// CardsAPI exposes card endpoints.
type CardsAPI struct {
	client *Client
}

// Bins returns available card BIN products.
func (a *CardsAPI) Bins(ctx context.Context, request CardBinsRequest) (*PageResultEx[CardBinResponse, any], error) {
	result := new(PageResultEx[CardBinResponse, any])
	if err := a.client.post(ctx, cardsPath+"/bins", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Issue submits a card-issuance request with a precomputed Base64 signature.
func (a *CardsAPI) Issue(ctx context.Context, request IssueCardRequest, signature string) (int64, error) {
	if strings.TrimSpace(signature) == "" {
		return 0, errors.New("signature must not be blank")
	}
	body, err := CanonicalJSON(request)
	if err != nil {
		return 0, err
	}
	var result int64
	if err := a.client.postSerialized(ctx, cardsPath+"/issue", body, map[string]string{"sign": signature}, true, &result); err != nil {
		return 0, err
	}
	return result, nil
}

// IssueWithPrivateKey signs the canonical request body with SHA256withRSA, then submits it.
func (a *CardsAPI) IssueWithPrivateKey(ctx context.Context, request IssueCardRequest, privateKey *rsa.PrivateKey) (int64, error) {
	body, err := CanonicalJSON(request)
	if err != nil {
		return 0, err
	}
	signatureBody, err := CanonicalSignatureJSON(request)
	if err != nil {
		return 0, err
	}
	signature, err := Sign(signatureBody, privateKey)
	if err != nil {
		return 0, err
	}
	var result int64
	if err := a.client.postSerialized(ctx, cardsPath+"/issue", body, map[string]string{"sign": signature}, true, &result); err != nil {
		return 0, err
	}
	return result, nil
}

// List returns issued cards for the current member.
func (a *CardsAPI) List(ctx context.Context, request MemberCardPageRequest) (*PageResultEx[MemberCardResponse, any], error) {
	result := new(PageResultEx[MemberCardResponse, any])
	if err := a.client.post(ctx, cardsPath+"/list", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// CVV returns sensitive card number, CVV, and expiry data. Do not log the result.
func (a *CardsAPI) CVV(ctx context.Context, request CardIDRequest) (*CardCvvResponse, error) {
	result := new(CardCvvResponse)
	if err := a.client.post(ctx, cardsPath+"/cvv", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Transactions returns card transaction history.
func (a *CardsAPI) Transactions(ctx context.Context, request CardTransactionsRequest) (*PageResultEx[CardTransactionResponse, any], error) {
	result := new(PageResultEx[CardTransactionResponse, any])
	if err := a.client.post(ctx, cardsPath+"/transactions", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Limit returns the current card limit and balance.
func (a *CardsAPI) Limit(ctx context.Context, request CardIDRequest) (*CardLimitResponse, error) {
	result := new(CardLimitResponse)
	if err := a.client.post(ctx, cardsPath+"/limit", request, nil, true, result); err != nil {
		return nil, err
	}
	return result, nil
}

// ModifyLimit updates a card limit.
func (a *CardsAPI) ModifyLimit(ctx context.Context, request CardLimitUpdateRequest) (bool, error) {
	return a.action(ctx, "/limit/modify", request)
}

// Freeze freezes a card.
func (a *CardsAPI) Freeze(ctx context.Context, request CardIDRequest) (bool, error) {
	return a.action(ctx, "/freeze", request)
}

// Unfreeze unfreezes a card.
func (a *CardsAPI) Unfreeze(ctx context.Context, request CardIDRequest) (bool, error) {
	return a.action(ctx, "/unfreeze", request)
}

// Cancel cancels a card.
func (a *CardsAPI) Cancel(ctx context.Context, request CardIDRequest) (bool, error) {
	return a.action(ctx, "/cancel", request)
}

// IssueDetails returns per-card results for an issuance task.
func (a *CardsAPI) IssueDetails(ctx context.Context, request IssueCardDetailsRequest) ([]IssueCardDetailsResponse, error) {
	result := make([]IssueCardDetailsResponse, 0)
	if err := a.client.post(ctx, cardsPath+"/issue/detail", request, nil, true, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (a *CardsAPI) action(ctx context.Context, path string, request any) (bool, error) {
	var result bool
	if err := a.client.post(ctx, cardsPath+path, request, nil, true, &result); err != nil {
		return false, err
	}
	return result, nil
}
