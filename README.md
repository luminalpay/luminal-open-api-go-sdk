# Luminal Open API Go SDK

Standalone Go SDK for every enabled Luminal Open API controller endpoint and webhook event.

## Requirements

- Go 1.27.4+
- No third-party dependencies


## Installation

From another Go module:

```shell
go get github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk
```

Import package `openapisdk`:

```go
import openapisdk "github.com/Crypto-PangHu/luminal-cloud/luminal-module-open-api/luminal-open-api-go-sdk"
```

## Client setup

`baseURL` is the URL prefix used for every request. It may include a gateway context path, but must not contain a query string or fragment.

```go
ctx := context.Background()
client, err := openapisdk.NewClient("https://api.example.com/luminal")
if err != nil {
	log.Fatal(err)
}
client = client.WithAppCredentials("app-id", "app-secret")
client, err = client.WithAuthRetryCount(1)
if err != nil {
	log.Fatal(err)
}
client, err = client.WithLanguage("en") // or "zh"
if err != nil {
	log.Fatal(err)
}
accounts, err := client.Accounts().List(ctx, openapisdk.WalletInfoRequest{
	PageNo:   1,
	PageSize: 10,
	Currency: "USD",
})
if err != nil {
	log.Fatal(err)
}
fmt.Println(accounts.Total)
```

The client sends JSON `POST` requests and decodes the API `data` value directly. Only HTTP `200` is treated as transport success and decoded as a Luminal `{code, msg, data}` envelope. Every other HTTP status is an API/transport error. A successful response with `data: null` returns no decode error and leaves the output unchanged. It returns `*APIError` for transport failures, invalid response envelopes, or non-zero API business codes. `APIError` retains the HTTP status and business code; response bodies are omitted by default and can be enabled with `WithErrorBody(true)`.

Request/response logging:

- HTTP logging is enabled by default.
- Logger: `log/slog` (standard library).
- Use `WithHTTPLoggingEnabled(false)` to disable it.
- Use `WithLogger(...)` to inject your own `*slog.Logger`.
- Enabled logging includes request method, URL, headers, request body, HTTP status, and response body.
- `Authorization`, `Cookie`, `Set-Cookie`, `sign`, token, app-secret, CVV, card-number, and `verifyCode` values are always redacted. Non-JSON bodies log only their byte length.

Token behavior:

- `Auth().GetToken` caches the returned token on the client.
- Protected calls reuse the cached token.
- If the remaining lifetime is under half, the SDK refreshes or re-issues a new token.
- After `401 Unauthorized`, the SDK retries with a fresh token up to `WithAuthRetryCount(n)` times.

Use `NewClientWithHTTPClient` to provide a custom `*http.Client`.
### HTTP safety limits

- Responses are limited to `DefaultMaxResponseBodyBytes` (1 MiB) by default. A larger response returns `ErrResponseBodyTooLarge`.
- Use `WithMaxResponseBodyBytes` to replace the limit. The limit must be greater than zero and less than `2^62`.
- Error bodies are not retained in `APIError.Body` by default. Use `WithErrorBody(true)` only when the response body is safe to retain.
- Redirects are rejected by default. `NewClientWithHTTPClient` preserves an explicitly configured `CheckRedirect`, so applications can opt in deliberately.
- `WithLanguage("en")` is default. Use `WithLanguage("zh")` for Chinese responses and request headers.
- `WithAuthRetryCount(n)` controls automatic token refresh retries after `401 Unauthorized`.
- `WithHTTPLoggingEnabled(false)` disables request/response printing. Default is enabled.
- `WithLogger(...)` swaps the `log/slog` sink.

### Int64 serialization

Normal request JSON uses the Open API Long serialization rule:

- Values strictly greater than `-9007199254740991` and strictly less than `9007199254740991` are JSON numbers.
- Boundary values `-9007199254740991` and `9007199254740991`, plus values outside that range, are JSON strings.

For example, `9007199254740990` is sent as a JSON number, while `9007199254740991` and `-9007199254740991` are sent as JSON strings. Quoted Int64 values in API responses and typed webhook payloads are decoded into Go `int64` fields automatically.

## Nullable Long values

Existing response structs keep int64 fields for source compatibility. Custom response models can use NullableInt64 to distinguish a missing field, explicit null, and zero:

- IsMissing() means the JSON field was absent.
- IsNull() means the JSON field was present with null.
- Value is usable when neither condition applies.

## Card-pool shared-account opening

Card pools are returned as a plain list. Select a pool once, then reuse its ID for the BIN lookup, shared-account
creation, and shared-account list filter; card issuance uses the selected BIN:

```go
pools, err := client.CardPools().List(ctx, openapisdk.CardPoolRequest{})
if err != nil {
	log.Fatal(err)
}
pool := pools[0]

bins, err := client.Cards().Bins(ctx, openapisdk.CardBinsRequest{
	PageNo: 1, PageSize: 20, CardPoolID: pool.CardPoolID, CardType: openapisdk.CardTypeShared,
})
if err != nil {
	log.Fatal(err)
}

account, err := client.SharedAccounts().Create(ctx, openapisdk.CreateSharedAccountRequest{
	CardPoolID: pool.CardPoolID, RechargeAmount: openapisdk.Decimal("100.00"), AccountName: "Main",
})
if err != nil {
	log.Fatal(err)
}
_ = bins
_ = account
```

`CardPoolRequest` only carries pool-level filters. `CardBinID` is not a card-pool list condition; resolve a BIN after
selecting the pool. Shared-account creation may use `CardPoolID` when the BIN is selected from a pool; card issuance
continues to require `CardBinID`.

## Card issuance signing

`/open-api/v1/cards/issue` uses two canonical serializations. `CanonicalJSON` produces the transmitted body using the normal Int64 number/string rule. `CanonicalSignatureJSON` produces the `SHA256withRSA` signature input, removes null object fields, sorts object keys lexically, and emits all Go `int64` values as JSON numbers. `Cards().IssueWithPrivateKey` signs the latter and transmits the former. Do not sign `CanonicalJSON` for card issuance. Recharge-card issuance may include `DailyLimit` and `CardHolderID` when supported by the selected BIN.

```go
privateKey, err := openapisdk.ReadPrivateKey(privateKeyPEM)
if err != nil {
	log.Fatal(err)
}

taskID, err := client.Cards().IssueWithPrivateKey(ctx, openapisdk.IssueCardRequest{
	ApplyCount:            1,
	CardBinID:             7,
	MemberSharedAccountID: 9,
}, privateKey)
if err != nil {
	log.Fatal(err)
}
fmt.Println(taskID)
```

For an externally generated signature, use `Cards().Issue` with a Base64 signature. `Sign`, `Verify`, and `SignCanonicalJSON` are also available directly.

Supported key formats:

- RSA PKCS#8 private-key PEM (`PRIVATE KEY`)
- RSA PKCS#1 private-key PEM (`RSA PRIVATE KEY`)
- X.509 public-key PEM (`PUBLIC KEY`)
- RSA PKCS#1 public-key PEM (`RSA PUBLIC KEY`)

## Controller coverage

Unless noted otherwise, endpoints use HTTP `POST`. `CardHolders().Countries` uses HTTP `GET`.

| SDK method | Path | Description |
|---|---|---|
| `Auth().GetToken` | `/open-api/v1/auth/token` | Obtain an OAuth2 token with Basic authorization. |
| `Auth().RefreshToken` | `/open-api/v1/auth/refresh-token` | Exchange a refresh token for a new token. |
| `Auth().Logout` | `/open-api/v1/auth/logout` | Invalidate the configured bearer token. |
| `Accounts().List` | `/open-api/v1/accounts` | List wallet accounts. |
| `Transactions().List` | `/open-api/v1/transactions/list` | List wallet transactions; supports type, order number, time, and card filters. |
| `CardPools().List` | `/open-api/v1/cards/pools` | List available card pools as a plain list. |
| `SharedAccounts().Create` | `/open-api/v1/shared-account/create` | Create and fund a shared account. |
| `SharedAccounts().List` | `/open-api/v1/shared-account/list` | List shared accounts. |
| `SharedAccounts().Increase` | `/open-api/v1/shared-account/increase` | Deposit into a shared account. |
| `SharedAccounts().Decrease` | `/open-api/v1/shared-account/decrease` | Withdraw from a shared account. |
| `SharedAccounts().Cancel` | `/open-api/v1/shared-account/cancel` | Cancel a shared account with a verification code. |
| `SharedAccounts().Details` | `/open-api/v1/shared-account/details` | Retrieve shared-account details. |
| `SharedAccounts().Transactions` | `/open-api/v1/shared-account/transactions` | List shared-account transactions. |
| `Cards().Bins` | `/open-api/v1/cards/bins` | List available card BIN products. |
| `Cards().Issue` | `/open-api/v1/cards/issue` | Submit a signed card-issuance request. |
| `Cards().List` | `/open-api/v1/cards/list` | List issued cards. |
| `Cards().CVV` | `/open-api/v1/cards/cvv` | Retrieve card number, CVV, and expiry data. |
| `Cards().Transactions` | `/open-api/v1/cards/transactions` | List card transactions. |
| `Cards().Limit` | `/open-api/v1/cards/limit` | Retrieve a card limit. |
| `Cards().ModifyLimit` | `/open-api/v1/cards/limit/modify` | Update a card limit. |
| `Cards().ModifyLimitAsync` | `/open-api/v1/cards/limit/modify/operation-record` | Update a card limit and return an operation-record ID. |
| `Cards().Freeze` | `/open-api/v1/cards/freeze` | Freeze a card. |
| `Cards().Unfreeze` | `/open-api/v1/cards/unfreeze` | Unfreeze a card. |
| `Cards().Cancel` | `/open-api/v1/cards/cancel` | Cancel a card. |
| `Cards().Recharge` | `/open-api/v1/cards/recharge` | Submit a recharge-card funding request without a signature. |
| `Cards().Withdraw` | `/open-api/v1/cards/withdraw` | Submit a recharge-card withdrawal request without a signature. |
| `Cards().OperationRecords` | `/open-api/v1/cards/operation-record` | Query card operation records. |
| `Cards().IssueDetails` | `/open-api/v1/cards/issue/detail` | Retrieve results for a card-issuance task. |
| `CardHolders().Countries` | `/open-api/v1/card-holders/countries` | List supported cardholder countries. |
| `CardHolders().Add` | `/open-api/v1/card-holders/add` | Create a cardholder. |
| `CardHolders().Modify` | `/open-api/v1/card-holders/modify` | Update a cardholder. |
| `CardHolders().Detail` | `/open-api/v1/card-holders/info/{cardHolderId}` | Retrieve cardholder details. |
| `CardHolders().Page` | `/open-api/v1/card-holders/page` | List cardholders. |
| `CardHolders().AssociatedCards` | `/open-api/v1/card-holders/card/page` | List cards associated with a cardholder. |
| `CardGroups().List` | `/open-api/v1/cards/group` | List card groups. |
| `CardGroups().Create` | `/open-api/v1/cards/group/create` | Create a card group. |
| `CardGroups().Update` | `/open-api/v1/cards/group/update` | Update a card group. |
| `CardGroups().Delete` | `/open-api/v1/cards/group/delete` | Delete a card group. |

Commented-out controller methods are intentionally excluded because they are not enabled endpoints.

## Webhooks

Webhook requests use:

- Method: `POST`
- Content type: `application/json`
- `event`: event type
- `event_id`: unique event identifier
- `sign`: Base64 `SHA256withRSA` signature
- Body: exact JSON bytes covered by the signature
- Default body limit: 1 MiB (DefaultMaxWebhookBodyBytes)

Verify the original raw request body before parsing. Do not parse and reserialize JSON before verification. `ParseWebhookWithMaxBodyBytes` enforces the parser input limit; cap the HTTP read itself with `http.MaxBytesReader` before `io.ReadAll` when accepting untrusted requests.

```go
rawBody, err := io.ReadAll(request.Body)
if err != nil {
	return err
}

event, err := openapisdk.ParseWebhookWithPublicKeyPEM(
	request.Header.Get("event"),
	request.Header.Get("event_id"),
	rawBody,
	request.Header.Get("sign"),
	publicKeyPEM,
)
if err != nil {
	return err
}

switch event.Type {
case openapisdk.WebhookEventTypeCardStatus:
	payload := event.Payload.(openapisdk.CardStatusWebhook)
	// Process payload, then persist event.EventID for idempotency.
	_ = payload
case openapisdk.WebhookEventTypeWalletTransactions:
	payload := event.Payload.(openapisdk.WalletTransactionWebhook)
	_ = payload
case openapisdk.WebhookEventTypeCardTransactions:
	payload := event.Payload.(openapisdk.TransactionWebhook)
	_ = payload
}
```

Supported events:

| Event | Payload model | Description |
|---|---|---|
| `WALLET_TRANSACTIONS` | `WalletTransactionWebhook` | Wallet transaction notification; payload matches `WalletTransactionResponse`. |
| `CARD_TRANSACTIONS` | `TransactionWebhook` | Card transaction update. |
| `CARD_SETTLE_STATUS` | `TransactionWebhook` | Local card settlement status update. |
| `CARD_STATUS` | `CardStatusWebhook` | Card status change. |
| `CARD_OPEN_STATUS` | `CardOpenStatusWebhook` | Card issuance task result. |
| `CARD_RECHARGE_STATUS` | `RechargeCardTransferStatusWebhook` | Recharge-card funding result. |
| `CARD_WITHDRAW_STATUS` | `RechargeCardTransferStatusWebhook` | Recharge-card withdrawal result. |
| `CARD_LIMIT_STATUS` | `RechargeCardTransferStatusWebhook` | Asynchronous card-limit update result. |
| `SHARED_ACCOUNT_OPEN_STATUS` | `SharedAccountOpenStatusWebhook` | Shared-account opening result. |
| `SHARE_ACCOUNT_FUND_TRANSACTIONS` | `TransactionWebhook` | Shared-account fund transaction update. |

The parser is stateless: repeated event IDs are accepted. The SDK does not persist event IDs. Store `event_id` values and reject duplicates atomically according to the application's idempotency policy. Never log private keys, signatures, CVV responses, or full card numbers.

## Sandbox integration tests

The real, non-mock integration tests follow the Java SDK's separate shared-card, card-pool shared-account, and recharge-card flows. Shared-card and recharge-card tests use independent state and webhook listeners (ports `18081` and `18082` by default).

```powershell
go test ./tests -run '^TestShareCardSandboxAllAPIs$' -v
go test ./tests -run '^TestCardPoolSharedAccountSandboxAllAPIs$' -v
go test ./tests -run '^TestRechargeCardSandboxAllAPIs$' -v
```

All three flows execute mutation and destructive-operation subtests by default; no integration or mutation opt-in environment switch is required. The card-pool flow lists pools once, selects the first usable pool, resolves the shared BIN through that pool, and opens the shared account with an initial amount of `100.00`. Optional environment variables adjust amounts, limits, and webhook settings. SDK HTTP logging is enabled by default; sensitive JSON fields and headers remain redacted, while non-JSON bodies log only their byte length.

## Tests

Production code remains in the root `openapisdk` package. Tests live in the dedicated external `tests` package, so test-only code is not mixed with production files.

Every enabled controller endpoint has a test covering method, path, headers, request body, and response decoding. Webhook tests cover all supported events, exact-byte verification, tampered bodies, invalid signatures, unknown events, malformed JSON, and PEM key loading.

```shell
go test ./... -skip 'Test((CardPoolSharedAccount|ShareCard|RechargeCard)Sandbox)'
```
