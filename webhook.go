package openapisdk

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"strings"
)

// DefaultMaxWebhookBodyBytes limits webhook parsing memory and CPU usage.
const DefaultMaxWebhookBodyBytes = 1 << 20

// ErrWebhookBodyTooLarge indicates that a webhook body exceeded the configured limit.
var ErrWebhookBodyTooLarge = errors.New("webhook body exceeds the configured limit")

// WebhookEventType identifies the value sent in the event header.
type WebhookEventType string

const (
	WebhookEventTypeWalletTransactions            WebhookEventType = "WALLET_TRANSACTIONS"
	WebhookEventTypeCardTransactions              WebhookEventType = "CARD_TRANSACTIONS"
	WebhookEventTypeCardSettleStatus              WebhookEventType = "CARD_SETTLE_STATUS"
	WebhookEventTypeCardStatus                    WebhookEventType = "CARD_STATUS"
	WebhookEventTypeCardOpenStatus                WebhookEventType = "CARD_OPEN_STATUS"
	WebhookEventTypeCardRechargeStatus            WebhookEventType = "CARD_RECHARGE_STATUS"
	WebhookEventTypeCardWithdrawStatus            WebhookEventType = "CARD_WITHDRAW_STATUS"
	WebhookEventTypeCardLimitStatus               WebhookEventType = "CARD_LIMIT_STATUS"
	WebhookEventTypeSharedAccountOpenStatus       WebhookEventType = "SHARED_ACCOUNT_OPEN_STATUS"
	WebhookEventTypeSharedAccountFundTransactions WebhookEventType = "SHARE_ACCOUNT_FUND_TRANSACTIONS"
)

// Short aliases keep event switches readable while preserving explicit exported names above.
const (
	WalletTransactionsEvent            = WebhookEventTypeWalletTransactions
	CardTransactionsEvent              = WebhookEventTypeCardTransactions
	CardSettleStatusEvent              = WebhookEventTypeCardSettleStatus
	CardStatusEvent                    = WebhookEventTypeCardStatus
	CardOpenStatusEvent                = WebhookEventTypeCardOpenStatus
	CardRechargeStatusEvent            = WebhookEventTypeCardRechargeStatus
	CardWithdrawStatusEvent            = WebhookEventTypeCardWithdrawStatus
	CardLimitStatusEvent               = WebhookEventTypeCardLimitStatus
	SharedAccountOpenStatusEvent       = WebhookEventTypeSharedAccountOpenStatus
	SharedAccountFundTransactionsEvent = WebhookEventTypeSharedAccountFundTransactions
)

// WebhookVerificationError reports invalid webhook headers, signatures, or payloads.
type WebhookVerificationError struct {
	Message string
	Err     error
}

func (e *WebhookVerificationError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return "webhook verification failed"
}

func (e *WebhookVerificationError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// WebhookEvent contains a verified event and its typed payload.
type WebhookEvent[T any] struct {
	Type      WebhookEventType
	EventID   string
	RawBody   []byte
	Signature string
	Payload   T
}

// String prevents raw body, signature, and payload data from leaking through logging.
func (WebhookEvent[T]) String() string { return "WebhookEvent{<redacted>}" }

// GoString prevents raw body, signature, and payload data from leaking through %#v logging.
func (WebhookEvent[T]) GoString() string { return "WebhookEvent{<redacted>}" }

// NewWebhookEvent creates an event while copying rawBody defensively.
func NewWebhookEvent[T any](eventType WebhookEventType, eventID string, rawBody []byte, signature string, payload T) *WebhookEvent[T] {
	return &WebhookEvent[T]{
		Type:      eventType,
		EventID:   eventID,
		RawBody:   append([]byte(nil), rawBody...),
		Signature: signature,
		Payload:   payload,
	}
}

// RawBodyCopy returns a defensive copy of the exact bytes verified by the signature.
func (e *WebhookEvent[T]) RawBodyCopy() []byte {
	if e == nil {
		return nil
	}
	return append([]byte(nil), e.RawBody...)
}

// RawBodyUTF8 returns the exact verified body decoded as UTF-8.
func (e *WebhookEvent[T]) RawBodyUTF8() string {
	if e == nil {
		return ""
	}
	return string(e.RawBody)
}

// VerifyWebhook verifies a Base64 SHA256withRSA signature without parsing the body.
func VerifyWebhook(rawBody []byte, signature string, publicKey *rsa.PublicKey) bool {
	return Verify(rawBody, signature, publicKey)
}

// VerifyWebhookText verifies a UTF-8 body without parsing the body.
func VerifyWebhookText(rawBody string, signature string, publicKey *rsa.PublicKey) bool {
	return Verify([]byte(rawBody), signature, publicKey)
}

// ParseWebhook verifies exact raw bytes and parses the supported event payload.
func ParseWebhook(eventHeader, eventID string, rawBody []byte, signature string, publicKey *rsa.PublicKey) (*WebhookEvent[any], error) {
	return ParseWebhookWithMaxBodyBytes(eventHeader, eventID, rawBody, signature, publicKey, DefaultMaxWebhookBodyBytes)
}

// ParseWebhookWithMaxBodyBytes verifies and parses a webhook with an explicit body limit.
func ParseWebhookWithMaxBodyBytes(eventHeader, eventID string, rawBody []byte, signature string, publicKey *rsa.PublicKey, maxBodyBytes int) (*WebhookEvent[any], error) {
	if err := requireWebhookHeader(eventHeader, "event"); err != nil {
		return nil, err
	}
	if err := requireWebhookHeader(eventID, "event_id"); err != nil {
		return nil, err
	}
	if err := requireWebhookHeader(signature, "sign"); err != nil {
		return nil, err
	}
	if rawBody == nil {
		return nil, webhookError("Webhook raw body must not be null", nil)
	}
	if maxBodyBytes <= 0 {
		return nil, webhookError("webhook body limit must be greater than zero", ErrWebhookBodyTooLarge)
	}
	if len(rawBody) > maxBodyBytes {
		return nil, webhookError("webhook body exceeds the configured limit", ErrWebhookBodyTooLarge)
	}
	if !VerifyWebhook(rawBody, signature, publicKey) {
		return nil, webhookError("Webhook signature is invalid", nil)
	}
	eventType := WebhookEventType(eventHeader)
	if !isSupportedWebhookEvent(eventType) {
		return nil, webhookError(fmt.Sprintf("Unsupported webhook event: %s", eventHeader), nil)
	}
	payload, err := decodeWebhookPayload(eventType, rawBody)
	if err != nil {
		return nil, err
	}
	return NewWebhookEvent(eventType, eventID, rawBody, signature, payload), nil
}

// ParseWebhookText verifies a UTF-8 body and parses the supported event payload.
func ParseWebhookText(eventHeader, eventID, rawBody, signature string, publicKey *rsa.PublicKey) (*WebhookEvent[any], error) {
	return ParseWebhook(eventHeader, eventID, []byte(rawBody), signature, publicKey)
}

// ParseWebhookWithPublicKeyPEM verifies and parses a webhook with an X.509 or PKCS#1 RSA public-key PEM.
func ParseWebhookWithPublicKeyPEM(eventHeader, eventID string, rawBody []byte, signature, publicKeyPEM string) (*WebhookEvent[any], error) {
	publicKey, err := ReadPublicKey(publicKeyPEM)
	if err != nil {
		return nil, webhookError("webhook public key is invalid", err)
	}
	return ParseWebhook(eventHeader, eventID, rawBody, signature, publicKey)
}

func decodeWebhookPayload(eventType WebhookEventType, rawBody []byte) (any, error) {
	var payload any
	switch eventType {
	case WebhookEventTypeWalletTransactions:
		payload = new(WalletTransactionWebhook)
	case WebhookEventTypeCardOpenStatus:
		payload = new(CardOpenStatusWebhook)
	case WebhookEventTypeCardStatus:
		payload = new(CardStatusWebhook)
	case WebhookEventTypeSharedAccountOpenStatus:
		payload = new(SharedAccountOpenStatusWebhook)
	case WebhookEventTypeCardTransactions, WebhookEventTypeCardSettleStatus,
		WebhookEventTypeSharedAccountFundTransactions:
		payload = new(TransactionWebhook)
	case WebhookEventTypeCardRechargeStatus, WebhookEventTypeCardWithdrawStatus,
		WebhookEventTypeCardLimitStatus:
		payload = new(RechargeCardTransferStatusWebhook)
	default:
		return nil, webhookError(fmt.Sprintf("Unsupported webhook event: %s", eventType), nil)
	}
	if err := unmarshalJSONWithLongRule(rawBody, payload); err != nil {
		return nil, webhookError(fmt.Sprintf("Webhook payload is invalid for %s", webhookPayloadTypeName(eventType)), err)
	}
	return dereferenceWebhookPayload(payload), nil
}

func webhookPayloadTypeName(eventType WebhookEventType) string {
	switch eventType {
	case WebhookEventTypeWalletTransactions:
		return "WalletTransactionWebhook"
	case WebhookEventTypeCardOpenStatus:
		return "CardOpenStatusWebhook"
	case WebhookEventTypeCardStatus:
		return "CardStatusWebhook"
	case WebhookEventTypeSharedAccountOpenStatus:
		return "SharedAccountOpenStatusWebhook"
	case WebhookEventTypeCardTransactions, WebhookEventTypeCardSettleStatus,
		WebhookEventTypeSharedAccountFundTransactions:
		return "TransactionWebhook"
	case WebhookEventTypeCardRechargeStatus, WebhookEventTypeCardWithdrawStatus,
		WebhookEventTypeCardLimitStatus:
		return "RechargeCardTransferStatusWebhook"
	default:
		return "Webhook"
	}
}

func dereferenceWebhookPayload(value any) any {
	switch payload := value.(type) {
	case *WalletTransactionWebhook:
		return *payload
	case *CardOpenStatusWebhook:
		return *payload
	case *CardStatusWebhook:
		return *payload
	case *SharedAccountOpenStatusWebhook:
		return *payload
	case *TransactionWebhook:
		return *payload
	case *RechargeCardTransferStatusWebhook:
		return *payload
	default:
		return value
	}
}

func isSupportedWebhookEvent(eventType WebhookEventType) bool {
	switch eventType {
	case WebhookEventTypeWalletTransactions,
		WebhookEventTypeCardTransactions,
		WebhookEventTypeCardSettleStatus,
		WebhookEventTypeCardStatus,
		WebhookEventTypeCardOpenStatus,
		WebhookEventTypeCardRechargeStatus,
		WebhookEventTypeCardWithdrawStatus,
		WebhookEventTypeCardLimitStatus,
		WebhookEventTypeSharedAccountOpenStatus,
		WebhookEventTypeSharedAccountFundTransactions:
		return true
	default:
		return false
	}
}

func requireWebhookHeader(value, name string) error {
	if strings.TrimSpace(value) == "" {
		return webhookError(fmt.Sprintf("webhook %s header must not be blank", name), nil)
	}
	return nil
}

func webhookError(message string, err error) error {
	return &WebhookVerificationError{Message: message, Err: err}
}

var _ error = (*WebhookVerificationError)(nil)

// ParseWebhookWithPublicKeyPEM verifies, parses, and logs a webhook using the client logging configuration.
func (c *Client) ParseWebhookWithPublicKeyPEM(eventHeader, eventID string, rawBody []byte, signature, publicKeyPEM string) (*WebhookEvent[any], error) {
	event, err := ParseWebhookWithPublicKeyPEM(eventHeader, eventID, rawBody, signature, publicKeyPEM)
	if err != nil {
		return nil, err
	}
	c.logWebhook(eventHeader, eventID, rawBody)
	return event, nil
}
