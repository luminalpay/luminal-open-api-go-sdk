package openapisdk

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Decimal preserves exact JSON decimal text for monetary values.
// Luminal may encode amounts as either JSON numbers, quoted strings, or null.
type Decimal string

func (d *Decimal) UnmarshalJSON(data []byte) error {
	if d == nil {
		return nil
	}
	if string(data) == "null" {
		*d = ""
		return nil
	}
	if len(data) > 0 && data[0] == '"' {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		var number json.Number
		if err := json.Unmarshal([]byte(value), &number); err != nil {
			return err
		}
		*d = Decimal(value)
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	*d = Decimal(number.String())
	return nil
}

func (d Decimal) MarshalJSON() ([]byte, error) {
	if d == "" {
		return []byte("null"), nil
	}
	var number json.Number
	if err := json.Unmarshal([]byte(d), &number); err != nil {
		return nil, err
	}
	return []byte(number.String()), nil
}

// NullableInt64 preserves missing, null, and present integer values.
// Present=false means the JSON field was missing; Present=true and Valid=false means JSON null.
type NullableInt64 struct {
	Value   int64
	Present bool
	Valid   bool
}

// NewNullableInt64 creates a present, non-null value.
func NewNullableInt64(value int64) NullableInt64 {
	return NullableInt64{Value: value, Present: true, Valid: true}
}

// NullInt64 creates a present JSON null value.
func NullInt64() NullableInt64 {
	return NullableInt64{Present: true}
}

// IsMissing reports whether the JSON field was absent.
func (n NullableInt64) IsMissing() bool { return !n.Present }

// IsNull reports whether the JSON field was explicitly null.
func (n NullableInt64) IsNull() bool { return n.Present && !n.Valid }

// UnmarshalJSON records the distinction between a missing field, null, zero, and other values.
func (n *NullableInt64) UnmarshalJSON(data []byte) error {
	if n == nil {
		return nil
	}
	n.Present = true
	text := strings.TrimSpace(string(data))
	if text == "null" {
		n.Value = 0
		n.Valid = false
		return nil
	}
	if strings.HasPrefix(text, "\"") {
		var quoted string
		if err := json.Unmarshal(data, &quoted); err != nil {
			return err
		}
		value, err := strconv.ParseInt(quoted, 10, 64)
		if err != nil {
			return err
		}
		n.Value = value
		n.Valid = true
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	value, err := number.Int64()
	if err != nil {
		return err
	}
	n.Value = value
	n.Valid = true
	return nil
}

// MarshalJSON emits null for missing or null values.
func (n NullableInt64) MarshalJSON() ([]byte, error) {
	if !n.Present || !n.Valid {
		return []byte("null"), nil
	}
	return []byte(strconv.FormatInt(n.Value, 10)), nil
}

// LocalDateTime preserves the server's date-time representation.
// Sandbox responses currently encode LocalDateTime as epoch milliseconds.
type LocalDateTime string

// UnmarshalJSON accepts both the server's numeric timestamp and string form.
func (t *LocalDateTime) UnmarshalJSON(data []byte) error {
	if t == nil {
		return nil
	}
	text := strings.TrimSpace(string(data))
	if text == "null" {
		*t = ""
		return nil
	}
	if strings.HasPrefix(text, "\"") {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*t = LocalDateTime(value)
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var number json.Number
	if err := decoder.Decode(&number); err != nil {
		return err
	}
	millis, err := strconv.ParseInt(number.String(), 10, 64)
	if err != nil {
		return err
	}
	value := time.UnixMilli(millis).UTC()
	if value.Nanosecond() == 0 {
		if value.Second() == 0 {
			*t = LocalDateTime(value.Format("2006-01-02T15:04"))
		} else {
			*t = LocalDateTime(value.Format("2006-01-02T15:04:05"))
		}
		return nil
	}
	formatted := value.Format("2006-01-02T15:04:05.999999999")
	formatted = strings.TrimRight(formatted, "0")
	*t = LocalDateTime(formatted)
	return nil
}

// PageResult is the standard paginated API response.
type PageResult[T any] struct {
	Total int64 `json:"total"`
	List  []T   `json:"list"`
}

// PageResultEx is a paginated response with optional endpoint metadata.
type PageResultEx[T any, E any] struct {
	Total int64 `json:"total"`
	List  []T   `json:"list"`
	Extra E     `json:"extra"`
}

// OAuth2Token contains access and refresh token data.
type OAuth2Token struct {
	AccessToken  string `json:"accessToken"`
	TokenType    string `json:"tokenType"`
	ExpiresTime  int64  `json:"expiresTime"`
	RefreshToken string `json:"refreshToken"`
	Scope        string `json:"scope"`
	JTI          string `json:"jti"`
}

// String prevents access and refresh tokens from leaking through ordinary logging.
func (OAuth2Token) String() string { return "OAuth2Token{<redacted>}" }

// GoString prevents access and refresh tokens from leaking through %#v logging.
func (OAuth2Token) GoString() string { return "OAuth2Token{<redacted>}" }

// RefreshTokenRequest requests a new access token.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// String prevents refresh tokens from leaking through ordinary logging.
func (RefreshTokenRequest) String() string { return "RefreshTokenRequest{<redacted>}" }

// GoString prevents refresh tokens from leaking through %#v logging.
func (RefreshTokenRequest) GoString() string { return "RefreshTokenRequest{<redacted>}" }

// WalletInfoRequest filters wallet-account results.
type WalletInfoRequest struct {
	PageNo   int          `json:"pageNo,omitempty"`
	PageSize int          `json:"pageSize,omitempty"`
	Currency CurrencyCode `json:"currency,omitempty"`
}

// WalletInfoResponse describes one wallet account.
type WalletInfoResponse struct {
	Balance       Decimal      `json:"balance"`
	Currency      CurrencyCode `json:"currency"`
	FrozenBalance Decimal      `json:"frozenBalance"`
	MemberNo      string       `json:"memberNo"`
	WalletNo      string       `json:"walletNo"`
	WalletStatus  WalletStatus `json:"walletStatus"`
}

// WalletTransactionRequest filters wallet transactions.
type WalletTransactionRequest struct {
	PageNo       int                   `json:"pageNo,omitempty"`
	PageSize     int                   `json:"pageSize,omitempty"`
	Type         WalletTransactionType `json:"type,omitempty"`
	OrderNo      string                `json:"orderNo,omitempty"`
	CreateTime   []LocalDateTime       `json:"createTime,omitempty"`
	MemberCardID int64                 `json:"memberCardId,omitempty"`
}

// WalletTransactionResponse describes one wallet transaction.
type WalletTransactionResponse struct {
	TransactionNo int64                      `json:"transactionNo"`
	MemberNo      int64                      `json:"memberNo"`
	WalletNo      int64                      `json:"walletNo"`
	OrderNo       string                     `json:"orderNo"`
	Type          WalletTransactionType      `json:"type"`
	Direction     WalletTransactionDirection `json:"direction"`
	Amount        Decimal                    `json:"amount"`
	Fee           Decimal                    `json:"fee"`
	Currency      CurrencyCode               `json:"currency"`
	BeforeBalance Decimal                    `json:"beforeBalance"`
	AfterBalance  Decimal                    `json:"afterBalance"`
	Status        WalletTransactionStatus    `json:"status"`
	Remark        string                     `json:"remark"`
	CreateTime    LocalDateTime              `json:"createTime"`
	MemberCardID  int64                      `json:"memberCardId"`
	CardNumber    string                     `json:"cardNumber"`
}

// CardPoolRequest filters card pools available to the current member.
// Card BIN identifiers are not card-pool list filters; resolve BIN products
// through CardsAPI.Bins after selecting a pool.
type CardPoolRequest struct {
	CardPoolID int64  `json:"cardPoolId,omitempty"`
	PoolName   string `json:"poolName,omitempty"`
}

// CardPoolResponse describes one card pool available to the current member.
type CardPoolResponse struct {
	CardPoolID         int64    `json:"cardPoolId"`
	PoolName           string   `json:"poolName"`
	AvailableCount     int      `json:"availableCount"`
	SharedAccountCount int      `json:"sharedAccountCount"`
	CardBins           []string `json:"cardBins"`
	CanApplyAccount    int      `json:"canApplyAccount"`
	CanApply           int      `json:"canApply"`
}

// CreateSharedAccountRequest creates and initially funds a shared account.
type CreateSharedAccountRequest struct {
	CardBinID      int64   `json:"cardBinId,omitempty"`
	CardPoolID     int64   `json:"cardPoolId,omitempty"`
	RechargeAmount Decimal `json:"rechargeAmount,omitempty"`
	AccountName    string  `json:"accountName,omitempty"`
}

// SharedAccountIDResponse contains a newly created shared-account ID.
type SharedAccountIDResponse struct {
	MemberSharedAccountID int64 `json:"memberSharedAccountId"`
}

// SharedAccountPageRequest filters shared-account results.
type SharedAccountPageRequest struct {
	PageNo                int    `json:"pageNo,omitempty"`
	PageSize              int    `json:"pageSize,omitempty"`
	MemberSharedAccountID int64  `json:"memberSharedAccountId,omitempty"`
	AccountName           string `json:"accountName,omitempty"`
	CardPoolID            int64  `json:"cardPoolId,omitempty"`
}

// SharedAccountResponse describes a shared account.
type SharedAccountResponse struct {
	MemberSharedAccountID   int64               `json:"memberSharedAccountId"`
	AccountName             string              `json:"accountName"`
	Status                  SharedAccountStatus `json:"status"`
	CreateTime              LocalDateTime       `json:"createTime"`
	CardBin                 string              `json:"cardBin"`
	CardBinID               int64               `json:"cardBinId"`
	CardPoolID              int64               `json:"cardPoolId"`
	PoolName                string              `json:"poolName"`
	CardOrganization        CardOrganization    `json:"cardOrganization"`
	Balance                 Decimal             `json:"balance"`
	IssuedCardCount         int64               `json:"issuedCardCount"`
	RemainingApplyCardCount int64               `json:"remainingApplyCardCount"`
	CanRecharge             int                 `json:"canRecharge"`
	CanApply                int                 `json:"canApply"`
	ApplyHandlingFee        Decimal             `json:"applyHandlingFee"`
	CanReduce               int                 `json:"canReduce"`
	CanFreeze               int                 `json:"canFreeze"`
	CanUnfreeze             int                 `json:"canUnfreeze"`
	CanCancel               int                 `json:"canCancel"`
}

// SharedAccountBalanceRequest deposits or withdraws funds.
type SharedAccountBalanceRequest struct {
	MemberSharedAccountID int64   `json:"memberSharedAccountId,omitempty"`
	Amount                Decimal `json:"amount,omitempty"`
}

// SharedAccountCancelRequest cancels a shared account after verification.
type SharedAccountCancelRequest struct {
	MemberSharedAccountID int64  `json:"memberSharedAccountId,omitempty"`
	Remark                string `json:"remark,omitempty"`
	VerifyCode            string `json:"verifyCode,omitempty"`
}

// SharedAccountTransactionIDResponse contains a submitted transaction ID.
type SharedAccountTransactionIDResponse struct {
	SharedAccountTransactionID string `json:"sharedAccountTransactionId"`
}

// SharedAccountGetRequest selects one shared account.
type SharedAccountGetRequest struct {
	MemberSharedAccountID int64 `json:"memberSharedAccountId,omitempty"`
}

// SharedAccountTransactionsRequest filters shared-account transactions.
type SharedAccountTransactionsRequest struct {
	PageNo                     int             `json:"pageNo,omitempty"`
	PageSize                   int             `json:"pageSize,omitempty"`
	SharedAccountTransactionID int64           `json:"sharedAccountTransactionId,omitempty"`
	MemberSharedAccountID      int64           `json:"memberSharedAccountId,omitempty"`
	MemberCardID               int64           `json:"memberCardId,omitempty"`
	Type                       string          `json:"type,omitempty"`
	TradeTime                  []LocalDateTime `json:"tradeTime,omitempty"`
}

// SharedAccountTransactionResponse describes one shared-account transaction.
type SharedAccountTransactionResponse struct {
	SharedAccountTransactionID int64         `json:"sharedAccountTransactionId"`
	MemberSharedAccountID      int64         `json:"memberSharedAccountId"`
	MemberCardID               int64         `json:"memberCardId"`
	MaskCardNo                 string        `json:"maskCardNo"`
	OrderNo                    string        `json:"orderNo"`
	OriginalOrderNo            string        `json:"originalOrderNo"`
	AccountBalance             Decimal       `json:"accountBalance"`
	Balance                    Decimal       `json:"balance"`
	BeforeBalance              Decimal       `json:"beforeBalance"`
	BeforeAccountBalance       Decimal       `json:"beforeAccountBalance"`
	Status                     TradeStatus   `json:"status"`
	SettleStatus               SettleStatus  `json:"settleStatus"`
	SettleTime                 LocalDateTime `json:"settleTime"`
	// Type is a server-defined string. Keep it open-ended like the Java SDK.
	Type              string          `json:"type"`
	TradeType         MemberTradeType `json:"tradeType"`
	Description       string          `json:"description"`
	TradeActualAmount Decimal         `json:"tradeActualAmount"`
	CurrencyCode      CurrencyCode    `json:"currencyCode"`
	TradeCurrencyCode CurrencyCode    `json:"tradeCurrencyCode"`
	TradeAmount       Decimal         `json:"tradeAmount"`
	TradeTime         LocalDateTime   `json:"tradeTime"`
	MerchantName      string          `json:"merchantName"`
	MerchantID        string          `json:"merchantId"`
	MerchantCountry   string          `json:"merchantCountry"`
	CardBin           string          `json:"cardBin"`
	MerchantCity      string          `json:"merchantCity"`
	MerchantMCC       string          `json:"merchantMcc"`
	ProcessStatus     ProcessStatus   `json:"processStatus"`
}

// CardBinsRequest filters available card BIN products.
type CardBinsRequest struct {
	PageNo           int              `json:"pageNo,omitempty"`
	PageSize         int              `json:"pageSize,omitempty"`
	CardPoolID       int64            `json:"cardPoolId,omitempty"`
	CardType         CardType         `json:"cardType,omitempty"`
	CardOrganization CardOrganization `json:"cardOrganization,omitempty"`
	CardBin          string           `json:"cardBin,omitempty"`
	AreaCode         string           `json:"areaCode,omitempty"`
}

// CardBinResponse describes one card BIN product.
type CardBinResponse struct {
	CardBinID           int64            `json:"cardBinId"`
	CardPoolID          int64            `json:"cardPoolId"`
	PoolName            string           `json:"poolName"`
	CardType            CardType         `json:"cardType"`
	CurrencyCode        CurrencyCode     `json:"currencyCode"`
	AreaCode            string           `json:"areaCode"`
	CardBin             string           `json:"cardBin"`
	CardOrganization    CardOrganization `json:"cardOrganization"`
	ApplicableScenarios string           `json:"applicableScenarios"`
	CustomCardholder    int              `json:"customCardholder"`
	CanLimit            int              `json:"canLimit"`
}

// IssueCardRequest contains card-issuance parameters.
type IssueCardRequest struct {
	ApplyCount            int      `json:"applyCount,omitempty"`
	CardBinID             int64    `json:"cardBinId,omitempty"`
	CardGroupID           int64    `json:"cardGroupId,omitempty"`
	CardName              string   `json:"cardName,omitempty"`
	CardType              CardType `json:"cardType,omitempty"`
	MemberSharedAccountID int64    `json:"memberSharedAccountId,omitempty"`
	DailyLimit            Decimal  `json:"dailyLimit,omitempty"`
	MonthLimit            Decimal  `json:"monthLimit,omitempty"`
	RechargeAmount        Decimal  `json:"rechargeAmount,omitempty"`
	CardHolderID          int64    `json:"cardHolderId,omitempty"`
}

// MemberCardRechargeRequest funds a recharge card.
type MemberCardRechargeRequest struct {
	MemberCardID int64   `json:"memberCardId,omitempty"`
	Amount       Decimal `json:"amount,omitempty"`
	Remark       string  `json:"remark,omitempty"`
}

// MemberCardWithdrawRequest withdraws funds from a recharge card.
type MemberCardWithdrawRequest struct {
	MemberCardID int64   `json:"memberCardId,omitempty"`
	Amount       Decimal `json:"amount,omitempty"`
	Remark       string  `json:"remark,omitempty"`
}

// RechargeCardOperationRecordRequest filters card operation records.
// At least one of MemberCardOperationRecordID or MemberCardID should be set.
type RechargeCardOperationRecordRequest struct {
	PageNo                      int   `json:"pageNo,omitempty"`
	PageSize                    int   `json:"pageSize,omitempty"`
	MemberCardOperationRecordID int64 `json:"memberCardOperationRecordId,omitempty"`
	MemberCardID                int64 `json:"memberCardId,omitempty"`
}

// NewRechargeCardOperationRecordRequest creates a lookup request for one operation record.
func NewRechargeCardOperationRecordRequest(operationRecordID int64) RechargeCardOperationRecordRequest {
	return RechargeCardOperationRecordRequest{
		PageNo:                      1,
		PageSize:                    10,
		MemberCardOperationRecordID: operationRecordID,
	}
}

// RechargeCardOperationRecordResponse describes a card funding, withdrawal,
// or limit-modification operation.
type RechargeCardOperationRecordResponse struct {
	MemberCardOperationRecordID int64        `json:"memberCardOperationRecordId"`
	MemberCardID                int64        `json:"memberCardId"`
	CardType                    CardType     `json:"cardType"`
	OperationType               string       `json:"operationType"`
	Amount                      Decimal      `json:"amount"`
	CurrencyCode                CurrencyCode `json:"currencyCode"`
	Balance                     Decimal      `json:"balance"`
	Status                      string       `json:"status"`
	Message                     string       `json:"message"`
	CreateTime                  int64        `json:"createTime"`
	UpdateTime                  int64        `json:"updateTime"`
}

// MemberCardPageRequest filters issued cards.
type MemberCardPageRequest struct {
	PageNo       int        `json:"pageNo,omitempty"`
	PageSize     int        `json:"pageSize,omitempty"`
	MemberCardID int64      `json:"memberCardId,omitempty"`
	Status       CardStatus `json:"status,omitempty"`
	CardBin      string     `json:"cardBin,omitempty"`
	CardType     CardType   `json:"cardType,omitempty"`
	CardKeywords string     `json:"cardKeyWords,omitempty"`
	CardGroups   []int64    `json:"cardGroups,omitempty"`
}

// MemberCardResponse describes one issued card.
type MemberCardResponse struct {
	MemberCardID          int64         `json:"memberCardId"`
	MemberSharedAccountID int64         `json:"memberSharedAccountId"`
	CardBinID             int64         `json:"cardBinId"`
	CardBin               string        `json:"cardBin"`
	CardType              CardType      `json:"cardType"`
	CardNo                string        `json:"cardNo"`
	CardTailNo            string        `json:"cardTailNo"`
	CurrencyCode          CurrencyCode  `json:"currencyCode"`
	Balance               Decimal       `json:"balance"`
	TotalLimit            Decimal       `json:"totalLimit"`
	DailyLimit            Decimal       `json:"dailyLimit"`
	MonthLimit            Decimal       `json:"monthLimit"`
	CanLimit              int           `json:"canLimit"`
	Status                CardStatus    `json:"status"`
	Cardholder            string        `json:"cardholder"`
	FreezeTime            LocalDateTime `json:"freezeTime"`
	CancelTime            LocalDateTime `json:"cancelTime"`
	Remark                string        `json:"remark"`
	CardGroupID           int64         `json:"cardGroupId"`
	CardGroupName         string        `json:"cardGroupName"`
	CreateTime            int64         `json:"createTime"`
}

// CardIDRequest selects one card.
type CardIDRequest struct {
	MemberCardID int64 `json:"memberCardId,omitempty"`
}

// CardCvvResponse contains sensitive card details. Do not log it.
type CardCvvResponse struct {
	MemberCardID int64  `json:"memberCardId"`
	CardNo       string `json:"cardNo"`
	CVV          string `json:"cvv"`
	ExpiryDate   string `json:"expiryDate"`
}

// String prevents card number, CVV, and expiry data from leaking through logging.
func (CardCvvResponse) String() string { return "CardCvvResponse{<redacted>}" }

// GoString prevents card number, CVV, and expiry data from leaking through %#v logging.
func (CardCvvResponse) GoString() string { return "CardCvvResponse{<redacted>}" }

// CardTransactionsRequest filters card transactions.
type CardTransactionsRequest struct {
	PageNo       int      `json:"pageNo,omitempty"`
	PageSize     int      `json:"pageSize,omitempty"`
	CardType     CardType `json:"cardType,omitempty"`
	MemberCardID int64    `json:"memberCardId,omitempty"`
	TradeTime    []int64  `json:"tradeTime,omitempty"`
}

// CardTransactionResponse describes one card transaction.
type CardTransactionResponse struct {
	MemberCardTransactionID    int64           `json:"memberCardTransactionId"`
	SharedAccountTransactionID int64           `json:"sharedAccountTransactionId"`
	MemberSharedAccountID      int64           `json:"memberSharedAccountId"`
	MemberCardID               int64           `json:"memberCardId"`
	MaskCardNo                 string          `json:"maskCardNo"`
	OrderNo                    string          `json:"orderNo"`
	OriginalOrderNo            string          `json:"originalOrderNo"`
	AccountBalance             Decimal         `json:"accountBalance"`
	Balance                    Decimal         `json:"balance"`
	BeforeBalance              Decimal         `json:"beforeBalance"`
	BeforeAccountBalance       Decimal         `json:"beforeAccountBalance"`
	Status                     TradeStatus     `json:"status"`
	SettleStatus               SettleStatus    `json:"settleStatus"`
	SettleTime                 LocalDateTime   `json:"settleTime"`
	Type                       string          `json:"type"`
	TradeType                  MemberTradeType `json:"tradeType"`
	Direction                  int             `json:"direction"`
	Description                string          `json:"description"`
	TradeActualAmount          Decimal         `json:"tradeActualAmount"`
	CurrencyCode               CurrencyCode    `json:"currencyCode"`
	TradeCurrencyCode          CurrencyCode    `json:"tradeCurrencyCode"`
	TradeAmount                Decimal         `json:"tradeAmount"`
	TradeTime                  LocalDateTime   `json:"tradeTime"`
	MerchantName               string          `json:"merchantName"`
	MerchantID                 string          `json:"merchantId"`
	MerchantCountry            string          `json:"merchantCountry"`
	CardBin                    string          `json:"cardBin"`
	MerchantCity               string          `json:"merchantCity"`
	MerchantMCC                string          `json:"merchantMcc"`
	ProcessStatus              ProcessStatus   `json:"processStatus"`
}

// CardLimitResponse describes the current card limit.
type CardLimitResponse struct {
	MemberCardID int64   `json:"memberCardId"`
	TotalLimit   Decimal `json:"totalLimit"`
	Balance      Decimal `json:"balance"`
}

// CardLimitUpdateRequest changes a card limit.
type CardLimitUpdateRequest struct {
	MemberCardID int64 `json:"memberCardId,omitempty"`
	// CardType is retained for source compatibility with earlier SDK snapshots.
	// The server infers the card type from MemberCardID, so this field is never sent.
	CardType   string  `json:"-"`
	DailyLimit Decimal `json:"dailyLimit,omitempty"`
	MonthLimit Decimal `json:"monthLimit,omitempty"`
	TotalLimit Decimal `json:"totalLimit,omitempty"`
}

// IssueCardDetailsRequest selects one issuance task.
type IssueCardDetailsRequest struct {
	TaskID int64 `json:"taskId,omitempty"`
}

// IssueCardDetailsResponse describes one card-issuance result.
type IssueCardDetailsResponse struct {
	MemberCardID int64      `json:"memberCardId"`
	CardStatus   CardStatus `json:"cardStatus"`
	Message      string     `json:"message"`
}

// CardGroupRequest filters card groups.
type CardGroupRequest struct {
	PageNo   int      `json:"pageNo,omitempty"`
	PageSize int      `json:"pageSize,omitempty"`
	CardType CardType `json:"cardType,omitempty"`
}

// CardGroupResponse describes one card group.
type CardGroupResponse struct {
	CardGroupID   int64         `json:"cardGroupId"`
	CardGroupName string        `json:"cardGroupName"`
	CardType      CardType      `json:"cardType"`
	CreateTime    LocalDateTime `json:"createTime"`
}

// CardGroupCreateRequest creates a card group.
type CardGroupCreateRequest struct {
	CardGroupName string   `json:"cardGroupName,omitempty"`
	CardType      CardType `json:"cardType,omitempty"`
}

// CardGroupUpdateRequest renames a card group.
type CardGroupUpdateRequest struct {
	CardGroupID   int64  `json:"cardGroupId,omitempty"`
	CardGroupName string `json:"cardGroupName,omitempty"`
}

// CardGroupDeleteRequest deletes a card group.
type CardGroupDeleteRequest struct {
	CardGroupID int64 `json:"cardGroupId,omitempty"`
}

// CardOpenResult is one result in a card-opening webhook.
type CardOpenResult struct {
	MemberCardID int64      `json:"memberCardId"`
	CardStatus   CardStatus `json:"cardStatus"`
	Message      string     `json:"message"`
}

// CardOpenStatusWebhook is the CARD_OPEN_STATUS payload.
type CardOpenStatusWebhook struct {
	CardApplyTaskID int64            `json:"cardApplyTaskId"`
	MemberID        int64            `json:"memberId"`
	List            []CardOpenResult `json:"list"`
}

// CardStatusWebhook is the CARD_STATUS payload.
type CardStatusWebhook struct {
	MemberCardID string     `json:"memberCardId"`
	CardStatus   CardStatus `json:"cardStatus"`
	MemberNo     string     `json:"memberNo"`
	UpdateTime   string     `json:"updateTime"`
}

// SharedAccountOpenStatusWebhook is the SHARED_ACCOUNT_OPEN_STATUS payload.
type SharedAccountOpenStatusWebhook struct {
	SharedAccountOperationRecordID int64                   `json:"sharedAccountOperationRecordId"`
	MemberNo                       int64                   `json:"memberNo"`
	MemberSharedAccountID          int64                   `json:"memberSharedAccountId"`
	Status                         SharedAccountOpenStatus `json:"status"`
}

// WalletTransactionWebhook is the WALLET_TRANSACTIONS payload. Its fields
// match WalletTransactionResponse and the wallet transaction API response.
type WalletTransactionWebhook struct {
	TransactionNo int64                      `json:"transactionNo"`
	MemberNo      int64                      `json:"memberNo"`
	WalletNo      int64                      `json:"walletNo"`
	OrderNo       string                     `json:"orderNo"`
	Type          WalletTransactionType      `json:"type"`
	Direction     WalletTransactionDirection `json:"direction"`
	Amount        Decimal                    `json:"amount"`
	Fee           Decimal                    `json:"fee"`
	Currency      CurrencyCode               `json:"currency"`
	BeforeBalance Decimal                    `json:"beforeBalance"`
	AfterBalance  Decimal                    `json:"afterBalance"`
	Status        WalletTransactionStatus    `json:"status"`
	Remark        string                     `json:"remark"`
	CreateTime    LocalDateTime              `json:"createTime"`
	MemberCardID  int64                      `json:"memberCardId"`
	CardNumber    string                     `json:"cardNumber"`
}

// TransactionWebhook is shared by card and shared-account transaction events.
type TransactionWebhook struct {
	MemberCardTransactionID    string          `json:"memberCardTransactionId"`
	CardType                   CardType        `json:"cardType"`
	SharedAccountTransactionID string          `json:"sharedAccountTransactionId"`
	MemberSharedAccountID      string          `json:"memberSharedAccountId"`
	MemberCardID               string          `json:"memberCardId"`
	MaskCardNo                 string          `json:"maskCardNo"`
	OrderNo                    string          `json:"orderNo"`
	OriginalOrderNo            string          `json:"originalOrderNo"`
	AccountBalance             Decimal         `json:"accountBalance"`
	Balance                    Decimal         `json:"balance"`
	BeforeBalance              Decimal         `json:"beforeBalance"`
	BeforeAccountBalance       Decimal         `json:"beforeAccountBalance"`
	Status                     TradeStatus     `json:"status"`
	SettleStatus               SettleStatus    `json:"settleStatus"`
	SettleTime                 LocalDateTime   `json:"settleTime"`
	Type                       string          `json:"type"`
	TradeType                  MemberTradeType `json:"tradeType"`
	Direction                  string          `json:"direction"`
	Description                string          `json:"description"`
	TradeActualAmount          Decimal         `json:"tradeActualAmount"`
	CurrencyCode               CurrencyCode    `json:"currencyCode"`
	TradeCurrencyCode          CurrencyCode    `json:"tradeCurrencyCode"`
	TradeAmount                Decimal         `json:"tradeAmount"`
	TradeTime                  LocalDateTime   `json:"tradeTime"`
	MerchantName               string          `json:"merchantName"`
	MerchantID                 string          `json:"merchantId"`
	MerchantCountry            string          `json:"merchantCountry"`
	CardBin                    string          `json:"cardBin"`
	MerchantCity               string          `json:"merchantCity"`
	MerchantMCC                string          `json:"merchantMcc"`
	ProcessStatus              ProcessStatus   `json:"processStatus"`
}

// RechargeCardTransferStatusWebhook is the payload for recharge-card
// funding, withdrawal, and card-limit operation webhooks.
type RechargeCardTransferStatusWebhook struct {
	MemberCardOperationRecordID int64         `json:"memberCardOperationRecordId"`
	MemberCardID                int64         `json:"memberCardId"`
	CardType                    CardType      `json:"cardType"`
	OperationType               string        `json:"operationType"`
	Amount                      Decimal       `json:"amount"`
	CurrencyCode                CurrencyCode  `json:"currencyCode"`
	Balance                     Decimal       `json:"balance"`
	TotalLimit                  Decimal       `json:"totalLimit"`
	DailyLimit                  Decimal       `json:"dailyLimit"`
	MonthLimit                  Decimal       `json:"monthLimit"`
	Status                      string        `json:"status"`
	Message                     string        `json:"message"`
	UpdateTime                  LocalDateTime `json:"updateTime"`
}
