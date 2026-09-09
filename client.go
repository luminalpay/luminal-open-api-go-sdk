package openapisdk

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultRequestTimeout             = 30 * time.Second
	defaultConnectTimeout             = 10 * time.Second
	defaultMaxResponseBodyBytes int64 = 1 << 20
	successCode                       = 0
	unauthorizedCode                  = 401
)

// DefaultMaxResponseBodyBytes limits response memory usage.
const DefaultMaxResponseBodyBytes int64 = defaultMaxResponseBodyBytes

// ErrResponseBodyTooLarge indicates that the server response exceeded the configured limit.
var ErrResponseBodyTooLarge = errors.New("response body exceeds the configured limit")

// Client is a standalone HTTP client for the Luminal Open API.
// It uses only the Go standard library and can be configured with a custom http.Client.
type Client struct {
	baseURL              *url.URL
	httpClient           *http.Client
	bearerToken          string
	appID                string
	appSecret            string
	lang                 string
	authRetryCount       int
	userAgent            string
	maxResponseBodyBytes int64
	includeErrorBody     bool
	httpLoggingEnabled   bool
	logger               *slog.Logger
	tokenMu              sync.Mutex
	token                *OAuth2Token
	tokenFetchedAt       time.Time
	tokenTTL             time.Duration
}

// APIError describes an HTTP, transport, envelope, or business-code failure.
type APIError struct {
	HTTPStatus int
	Code       *int
	Message    string
	Body       []byte
	Err        error
}

func (e *APIError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "Luminal API request failed"
}

func (e *APIError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// NewClient creates a client with the default net/http transport and timeout.
func NewClient(baseURL string) (*Client, error) {
	return NewClientWithHTTPClient(baseURL, &http.Client{
		Timeout:       defaultRequestTimeout,
		CheckRedirect: rejectRedirects,
		Transport:     defaultHTTPTransport(),
	})
}

// NewClientWithHTTPClient creates a client using the supplied HTTP client.
func NewClientWithHTTPClient(baseURL string, httpClient *http.Client) (*Client, error) {
	parsed, err := validateBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultRequestTimeout, CheckRedirect: rejectRedirects, Transport: defaultHTTPTransport()}
	} else {
		clientCopy := *httpClient
		if clientCopy.Timeout <= 0 {
			clientCopy.Timeout = defaultRequestTimeout
		}
		if clientCopy.CheckRedirect == nil {
			clientCopy.CheckRedirect = rejectRedirects
		}
		httpClient = &clientCopy
	}
	if httpClient.Jar == nil {
		jar, err := cookiejar.New(nil)
		if err != nil {
			return nil, fmt.Errorf("create cookie jar: %w", err)
		}
		httpClient.Jar = jar
	}
	return &Client{
		baseURL:              parsed,
		httpClient:           httpClient,
		lang:                 "en",
		authRetryCount:       0,
		userAgent:            "luminal-open-api-go-sdk/1.0",
		maxResponseBodyBytes: defaultMaxResponseBodyBytes,
		includeErrorBody:     true,
		httpLoggingEnabled:   true,
		logger:               slog.Default(),
	}, nil
}

// WithBearerToken returns a client copy configured for protected endpoints.
func (c *Client) WithBearerToken(token string) *Client {
	if c == nil {
		return nil
	}
	copy := c.clone()
	copy.bearerToken = token
	return copy
}

// WithAppCredentials configures automatic token acquisition and refresh.
func (c *Client) WithAppCredentials(appID, appSecret string) *Client {
	if c == nil {
		return nil
	}
	copy := c.clone()
	copy.appID = strings.TrimSpace(appID)
	copy.appSecret = strings.TrimSpace(appSecret)
	return copy
}

// WithLanguage sets Accept-Language for API requests. Default is en.
func (c *Client) WithLanguage(lang string) (*Client, error) {
	if c == nil {
		return nil, errors.New("client is nil")
	}
	lang = strings.ToLower(strings.TrimSpace(lang))
	if lang == "" || lang != "zh" {
		lang = "en"
	}
	copy := c.clone()
	copy.lang = lang
	return copy, nil
}

// WithAuthRetryCount sets retries after unauthorized responses.
func (c *Client) WithAuthRetryCount(retryCount int) (*Client, error) {
	if c == nil {
		return nil, errors.New("client is nil")
	}
	if retryCount < 0 {
		retryCount = 0
	}
	copy := c.clone()
	copy.authRetryCount = retryCount
	return copy, nil
}

// WithHTTPLoggingEnabled enables or disables request/response logging. Default is enabled.
func (c *Client) WithHTTPLoggingEnabled(enabled bool) *Client {
	if c == nil {
		return nil
	}
	copy := c.clone()
	copy.httpLoggingEnabled = enabled
	return copy
}

// WithLogger sets the logger used for request/response printing.
func (c *Client) WithLogger(logger *slog.Logger) *Client {
	if c == nil {
		return nil
	}
	copy := c.clone()
	copy.logger = logger
	return copy
}

// WithMaxResponseBodyBytes returns a client copy with a response body limit.
func (c *Client) WithMaxResponseBodyBytes(limit int64) (*Client, error) {
	if c == nil {
		return nil, errors.New("client is nil")
	}
	if err := validateBodyLimit(limit); err != nil {
		return nil, err
	}
	copy := c.clone()
	copy.maxResponseBodyBytes = limit
	return copy, nil
}

// WithErrorBody returns a client copy that retains response bodies in APIError.
// Enabled by default to match the Java SDK. Set enabled=false to opt out.
func (c *Client) WithErrorBody(enabled bool) *Client {
	if c == nil {
		return nil
	}
	copy := c.clone()
	copy.includeErrorBody = enabled
	return copy
}

func defaultHTTPTransport() http.RoundTripper {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = (&net.Dialer{Timeout: defaultConnectTimeout}).DialContext
	return transport
}

func (c *Client) clone() *Client {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	copy := &Client{
		baseURL:              c.baseURL,
		httpClient:           c.httpClient,
		bearerToken:          c.bearerToken,
		appID:                c.appID,
		appSecret:            c.appSecret,
		lang:                 c.lang,
		authRetryCount:       c.authRetryCount,
		userAgent:            c.userAgent,
		maxResponseBodyBytes: c.maxResponseBodyBytes,
		includeErrorBody:     c.includeErrorBody,
		httpLoggingEnabled:   c.httpLoggingEnabled,
		logger:               c.logger,
		tokenFetchedAt:       c.tokenFetchedAt,
		tokenTTL:             c.tokenTTL,
	}
	if c.token != nil {
		token := *c.token
		copy.token = &token
	}
	return copy
}

// Auth returns authorization operations.
func (c *Client) Auth() *AuthAPI { return &AuthAPI{client: c} }

// Accounts returns wallet-account operations.
func (c *Client) Accounts() *AccountsAPI { return &AccountsAPI{client: c} }

// Transactions returns wallet-transaction operations.
func (c *Client) Transactions() *TransactionsAPI { return &TransactionsAPI{client: c} }

// SharedAccounts returns shared-account operations.
func (c *Client) SharedAccounts() *SharedAccountsAPI { return &SharedAccountsAPI{client: c} }

// CardPools returns card-pool operations.
func (c *Client) CardPools() *CardPoolsAPI { return &CardPoolsAPI{client: c} }

// Cards returns card operations.
func (c *Client) Cards() *CardsAPI { return &CardsAPI{client: c} }

// CardHolders returns cardholder operations.
func (c *Client) CardHolders() *CardHoldersAPI { return &CardHoldersAPI{client: c} }

// CardGroups returns card-group operations.
func (c *Client) CardGroups() *CardGroupsAPI { return &CardGroupsAPI{client: c} }

// CanonicalJSON serializes a value with non-null fields and alphabetically ordered object keys.
// Int64 values outside the JavaScript safe-integer range are emitted as JSON strings.
func CanonicalJSON(value any) ([]byte, error) {
	return canonicalJSON(value, true)
}

// CanonicalSignatureJSON serializes the canonical body used by card-issuance signatures.
// Int64 values are always emitted as JSON numbers to match server-side signature verification.
func CanonicalSignatureJSON(value any) ([]byte, error) {
	return canonicalJSON(value, false)
}

func canonicalJSON(value any, serializeLongAsString bool) ([]byte, error) {
	if value == nil {
		return nil, errors.New("value must not be nil")
	}
	raw, err := marshalJSONWithLongRule(value, serializeLongAsString)
	if err != nil {
		return nil, fmt.Errorf("value cannot be serialized as JSON: %w", err)
	}
	var normalized any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&normalized); err != nil {
		return nil, fmt.Errorf("value cannot be normalized as JSON: %w", err)
	}
	normalized = removeNullFields(normalized)
	return json.Marshal(normalized)
}

func removeNullFields(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if child == nil {
				delete(typed, key)
				continue
			}
			typed[key] = removeNullFields(child)
		}
	case []any:
		for index, child := range typed {
			typed[index] = removeNullFields(child)
		}
	}
	return value
}

func (c *Client) post(ctx context.Context, path string, body any, headers map[string]string, protected bool, out any) error {
	var payload []byte
	var err error
	if body != nil {
		payload, err = CanonicalJSON(body)
		if err != nil {
			return err
		}
	}
	return c.postSerialized(ctx, path, payload, headers, protected, out)
}

func (c *Client) postSerialized(ctx context.Context, path string, payload []byte, headers map[string]string, protected bool, out any) error {
	return c.requestSerialized(ctx, http.MethodPost, path, payload, headers, protected, out)
}

func (c *Client) get(ctx context.Context, path string, headers map[string]string, protected bool, out any) error {
	return c.requestSerialized(ctx, http.MethodGet, path, nil, headers, protected, out)
}

func (c *Client) requestSerialized(ctx context.Context, method, path string, payload []byte, headers map[string]string, protected bool, out any) error {
	if c == nil || c.baseURL == nil || c.httpClient == nil {
		return errors.New("client is nil or not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	endpoint := c.endpoint(path)
	var body io.Reader = http.NoBody
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	if c.lang != "" {
		request.Header.Set("Accept-Language", c.lang)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if c.userAgent != "" {
		request.Header.Set("User-Agent", c.userAgent)
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	for attempt := 0; ; attempt++ {
		if payload != nil {
			request.Body = io.NopCloser(bytes.NewReader(payload))
		} else {
			request.Body = http.NoBody
		}
		if protected {
			token, err := c.bearerTokenFor(ctx)
			if err != nil {
				return err
			}
			request.Header.Set("Authorization", "Bearer "+token)
		}
		if c.httpLoggingEnabled {
			c.logRequest(request.Method, request.URL.String(), request.Header, payload)
		}
		response, err := c.httpClient.Do(request)
		if err != nil {
			return &APIError{Message: "Luminal API request failed", Err: err}
		}
		responseBody, readErr := readResponseBody(response.Body, c.maxResponseBodyBytes)
		_ = response.Body.Close()
		if c.httpLoggingEnabled {
			c.logResponse(request.URL.String(), response.StatusCode, responseBody)
		}
		if readErr != nil {
			return &APIError{HTTPStatus: response.StatusCode, Message: "Luminal API response could not be read", Body: c.errorBody(responseBody), Err: readErr}
		}
		if response.StatusCode != http.StatusOK {
			apiErr := &APIError{HTTPStatus: response.StatusCode, Message: fmt.Sprintf("Luminal API returned HTTP %d", response.StatusCode), Body: c.errorBody(responseBody)}
			if protected && attempt < c.authRetryCount && c.shouldRetryUnauthorized(apiErr) {
				if retryErr := c.refreshAuth(ctx); retryErr == nil {
					continue
				}
			}
			return apiErr
		}
		apiErr := decodeEnvelope(response.StatusCode, responseBody, out, c.includeErrorBody)
		if protected && attempt < c.authRetryCount && c.shouldRetryUnauthorized(apiErr) {
			if retryErr := c.refreshAuth(ctx); retryErr == nil {
				continue
			}
		}
		return apiErr
	}
}

func decodeEnvelope(httpStatus int, responseBody []byte, out any, includeErrorBody bool) error {
	var envelope struct {
		Code *int            `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	decoder := json.NewDecoder(bytes.NewReader(responseBody))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		return &APIError{HTTPStatus: httpStatus, Message: "Luminal API returned invalid JSON", Body: errorBody(responseBody, includeErrorBody), Err: err}
	}
	if envelope.Code == nil {
		return &APIError{HTTPStatus: httpStatus, Message: "Luminal API response is missing an integer code", Body: errorBody(responseBody, includeErrorBody)}
	}
	if *envelope.Code != successCode {
		message := strings.TrimSpace(envelope.Msg)
		if message == "" {
			message = "Luminal API returned a non-zero business code"
		}
		code := *envelope.Code
		return &APIError{HTTPStatus: httpStatus, Code: &code, Message: message, Body: errorBody(responseBody, includeErrorBody)}
	}
	if out == nil || len(envelope.Data) == 0 || bytes.Equal(bytes.TrimSpace(envelope.Data), []byte("null")) {
		return nil
	}
	if err := unmarshalJSONWithLongRule(envelope.Data, out); err != nil {
		return &APIError{HTTPStatus: httpStatus, Message: "Luminal API response could not be decoded", Body: errorBody(responseBody, includeErrorBody), Err: err}
	}
	return nil
}

func (c *Client) errorBody(body []byte) []byte {
	return errorBody(body, c.includeErrorBody)
}

func errorBody(body []byte, include bool) []byte {
	if !include {
		return nil
	}
	return append([]byte(nil), body...)
}

func readResponseBody(reader io.Reader, maxBytes int64) ([]byte, error) {
	if err := validateBodyLimit(maxBytes); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return body, err
	}
	if int64(len(body)) > maxBytes {
		return body[:maxBytes], ErrResponseBodyTooLarge
	}
	return body, nil
}

func validateBodyLimit(limit int64) error {
	if limit <= 0 || limit >= 1<<62 {
		return errors.New("body limit must be greater than zero and less than 2^62")
	}
	return nil
}

func rejectRedirects(_ *http.Request, _ []*http.Request) error {
	return errors.New("HTTP redirects are not allowed")
}

func (c *Client) endpoint(path string) *url.URL {
	endpoint := *c.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + path
	endpoint.RawPath = ""
	return &endpoint
}

func (c *Client) bearerTokenFor(ctx context.Context) (string, error) {
	if c == nil {
		return "", errors.New("client is nil or not configured")
	}
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if token := strings.TrimSpace(c.bearerToken); token != "" && !c.tokenNeedsRefreshLocked() {
		return token, nil
	}
	if err := c.refreshAuthLocked(ctx); err != nil {
		return "", err
	}
	return c.bearerToken, nil
}

func (c *Client) tokenSnapshot() string {
	if c == nil {
		return ""
	}
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	if token := strings.TrimSpace(c.bearerToken); token != "" && !c.tokenNeedsRefreshLocked() {
		return token
	}
	return ""
}

func (c *Client) tokenNeedsRefreshLocked() bool {
	if c.token == nil || strings.TrimSpace(c.token.AccessToken) == "" {
		return true
	}
	if c.tokenFetchedAt.IsZero() || c.tokenTTL <= 0 {
		return strings.TrimSpace(c.appID) != "" && strings.TrimSpace(c.appSecret) != ""
	}
	remaining := time.Until(c.tokenFetchedAt.Add(c.tokenTTL))
	return remaining <= c.tokenTTL/2
}

func (c *Client) refreshAuth(ctx context.Context) error {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	return c.refreshAuthLocked(ctx)
}

func (c *Client) refreshAuthLocked(ctx context.Context) error {
	if strings.TrimSpace(c.appID) == "" || strings.TrimSpace(c.appSecret) == "" {
		if strings.TrimSpace(c.bearerToken) != "" {
			return nil
		}
		return errors.New("appID and appSecret must be configured for protected requests")
	}
	token, err := c.getToken(ctx, c.appID, c.appSecret)
	if err != nil {
		return err
	}
	c.storeTokenLocked(token)
	return nil
}

func (c *Client) getToken(ctx context.Context, appID, appSecret string) (*OAuth2Token, error) {
	if strings.TrimSpace(appID) == "" || strings.TrimSpace(appSecret) == "" {
		return nil, errors.New("appID and appSecret must not be blank")
	}
	credentials := base64.StdEncoding.EncodeToString([]byte(appID + ":" + appSecret))
	result := new(OAuth2Token)
	err := c.post(ctx, authPath+"/token", nil, map[string]string{"Authorization": "Basic " + credentials}, false, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) storeTokenLocked(token *OAuth2Token) {
	if token == nil {
		return
	}
	c.token = token
	c.bearerToken = token.AccessToken
	c.tokenFetchedAt = time.Now()
	c.tokenTTL = 0
	expiresTime := token.ExpiresTime
	if expiresTime > 0 && expiresTime < 1_000_000_000_000 {
		expiresTime *= 1000
	}
	if expiresTime > 0 {
		expiresAt := time.UnixMilli(expiresTime)
		if expiresAt.After(c.tokenFetchedAt) {
			c.tokenTTL = expiresAt.Sub(c.tokenFetchedAt)
		}
	}
}

func (c *Client) storeToken(token *OAuth2Token) {
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()
	c.storeTokenLocked(token)
}

func (c *Client) shouldRetryUnauthorized(err error) bool {
	if err == nil || c.authRetryCount <= 0 {
		return false
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return false
	}
	return apiErr.HTTPStatus == http.StatusUnauthorized || (apiErr.Code != nil && *apiErr.Code == 401)
}

func validateBaseURL(value string) (*url.URL, error) {
	value = strings.TrimRight(strings.TrimSpace(value), "/")
	if value == "" {
		return nil, errors.New("baseURL must not be blank")
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return nil, fmt.Errorf("baseURL is invalid: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Host == "" {
		return nil, errors.New("baseURL must be an absolute HTTP or HTTPS URL")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("baseURL must not contain a query string or fragment")
	}
	return parsed, nil
}

func formatHeaders(headers http.Header) string {
	if len(headers) == 0 {
		return "{}"
	}
	clone := make(map[string][]string, len(headers))
	for k, v := range headers {
		if isSensitiveLogName(k, "authorization", "cookie", "set-cookie", "sign") {
			clone[k] = []string{"<redacted>"}
			continue
		}
		clone[k] = append([]string(nil), v...)
	}
	data, err := marshalLogJSON(clone)
	if err != nil {
		return "{}"
	}
	return data
}

func printableBody(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return fmt.Sprintf("<non-json %d bytes>", len(body))
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return fmt.Sprintf("<non-json %d bytes>", len(body))
	}
	data, err := marshalLogJSON(redactLogValue(value))
	if err != nil {
		return fmt.Sprintf("<non-json %d bytes>", len(body))
	}
	return data
}

func marshalLogJSON(value any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}

func redactLogValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if isSensitiveLogName(key, "accesstoken", "refreshtoken", "appsecret", "cvv", "cardno", "cardnumber", "verifycode") {
				typed[key] = "<redacted>"
				continue
			}
			typed[key] = redactLogValue(child)
		}
	case []any:
		for index, child := range typed {
			typed[index] = redactLogValue(child)
		}
	}
	return value
}

func isSensitiveLogName(name string, sensitiveNames ...string) bool {
	for _, sensitiveName := range sensitiveNames {
		if strings.EqualFold(name, sensitiveName) {
			return true
		}
	}
	return false
}

func isCloudflareHTML(body []byte) bool {
	text := strings.ToLower(string(body))
	return strings.Contains(text, "cloudflare") || strings.Contains(text, "<html>")
}

func (c *Client) logRequest(method, rawURL string, headers http.Header, body []byte) {
	if c == nil || !c.httpLoggingEnabled || c.logger == nil || !c.logger.Enabled(context.Background(), slog.LevelInfo) {
		return
	}
	c.logger.Info("openapi request", "method", method, "url", rawURL, "headers", formatHeaders(headers), "body", printableBody(body))
}

func (c *Client) logWebhook(event, eventID string, body []byte) {
	if c == nil || !c.httpLoggingEnabled || c.logger == nil || !c.logger.Enabled(context.Background(), slog.LevelInfo) {
		return
	}
	c.logger.Info("WEBHOOK", "event", event, "eventId", eventID, "body", printableBody(body))
}

func (c *Client) logResponse(rawURL string, status int, body []byte) {
	if c == nil || !c.httpLoggingEnabled || c.logger == nil || !c.logger.Enabled(context.Background(), slog.LevelInfo) {
		return
	}
	c.logger.Info("openapi response", "url", rawURL, "status", status, "body", printableBody(body))
}
