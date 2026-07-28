package openapisdk

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
)

const authPath = "/open-api/v1/auth"

// AuthAPI exposes authorization endpoints.
type AuthAPI struct {
	client *Client
}

// GetToken obtains an OAuth2 token with HTTP Basic app credentials.
func (a *AuthAPI) GetToken(ctx context.Context, appID, appSecret string) (*OAuth2Token, error) {
	if strings.TrimSpace(appID) == "" || strings.TrimSpace(appSecret) == "" {
		return nil, errors.New("appID and appSecret must not be blank")
	}
	credentials := base64.StdEncoding.EncodeToString([]byte(appID + ":" + appSecret))
	result := new(OAuth2Token)
	err := a.client.post(ctx, authPath+"/token", nil, map[string]string{
		"Authorization": "Basic " + credentials,
	}, false, result)
	if err != nil {
		return nil, err
	}
	a.client.storeToken(result)
	return result, nil
}

// RefreshToken exchanges a refresh token for a new OAuth2 token.
func (a *AuthAPI) RefreshToken(ctx context.Context, refreshToken string) (*OAuth2Token, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, errors.New("refreshToken must not be blank")
	}
	result := new(OAuth2Token)
	err := a.client.post(ctx, authPath+"/refresh-token", &RefreshTokenRequest{
		RefreshToken: refreshToken,
	}, nil, true, result)
	if err != nil {
		return nil, err
	}
	a.client.storeToken(result)
	return result, nil
}

// Logout invalidates the configured bearer token.
func (a *AuthAPI) Logout(ctx context.Context) (bool, error) {
	var result bool
	if err := a.client.post(ctx, authPath+"/logout", nil, nil, true, &result); err != nil {
		return false, err
	}
	return result, nil
}
