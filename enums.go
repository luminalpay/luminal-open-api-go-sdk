package openapisdk

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// OpenAPIScope identifies an OAuth2 permission scope.
type OpenAPIScope string

const (
	OpenAPIScopeAccountRead           OpenAPIScope = "openapi:account:read"
	OpenAPIScopeCardRead              OpenAPIScope = "openapi:card:read"
	OpenAPIScopeCardIssue             OpenAPIScope = "openapi:card:issue"
	OpenAPIScopeCardFreeze            OpenAPIScope = "openapi:card:freeze"
	OpenAPIScopeCardCancel            OpenAPIScope = "openapi:card:cancel"
	OpenAPIScopeCardLimitWrite        OpenAPIScope = "openapi:card:limit:write"
	OpenAPIScopeCardDetailRead        OpenAPIScope = "openapi:card:detail:read"
	OpenAPIScopeCardGroupRead         OpenAPIScope = "openapi:card-group:read"
	OpenAPIScopeCardGroupWrite        OpenAPIScope = "openapi:card-group:write"
	OpenAPIScopeRechargeCardIssue     OpenAPIScope = "openapi:recharge-card:issue"
	OpenAPIScopeRechargeCardRecharge  OpenAPIScope = "openapi:recharge-card:recharge"
	OpenAPIScopeRechargeCardWithdraw  OpenAPIScope = "openapi:recharge-card:withdraw"
	OpenAPIScopeSharedAccountRead     OpenAPIScope = "openapi:shared-account:read"
	OpenAPIScopeSharedAccountCreate   OpenAPIScope = "openapi:shared-account:create"
	OpenAPIScopeSharedAccountDeposit  OpenAPIScope = "openapi:shared-account:deposit"
	OpenAPIScopeSharedAccountWithdraw OpenAPIScope = "openapi:shared-account:withdraw"
	OpenAPIScopeSharedAccountCancel   OpenAPIScope = "openapi:shared-account:cancel"
)

// Code returns the OAuth2 scope value sent on the wire.
func (v OpenAPIScope) Code() string { return string(v) }

// String returns the OAuth2 scope value sent on the wire.
func (v OpenAPIScope) String() string { return string(v) }

type CurrencyCode string

const (
	CurrencyCodeUSD CurrencyCode = "USD"
	CurrencyCodeHKD CurrencyCode = "HKD"
	CurrencyCodeEUR CurrencyCode = "EUR"
)

type WalletStatus string

const (
	WalletStatusActive   WalletStatus = "ACTIVE"
	WalletStatusDisabled WalletStatus = "DISABLED"
)

type CardType string

const (
	CardTypeRecharge CardType = "RECHARGE"
	CardTypeShared   CardType = "SHARED"
)

type CardStatus string

const (
	CardStatusUnactive    CardStatus = "UNACTIVE"
	CardStatusApplying    CardStatus = "APPLYING"
	CardStatusActive      CardStatus = "ACTIVE"
	CardStatusFreeze      CardStatus = "FREEZE"
	CardStatusPreFreeze   CardStatus = "PRE_FREEZE"
	CardStatusPreUnfreeze CardStatus = "PRE_UNFREEZE"
	CardStatusRiskFreeze  CardStatus = "RISK_FREEZE"
	CardStatusAdminFreeze CardStatus = "ADMIN_FREEZE"
	CardStatusPreCancel   CardStatus = "PRE_CANCEL"
	CardStatusCancel      CardStatus = "CANCEL"
	CardStatusRiskCancel  CardStatus = "RISK_CANCEL"
	CardStatusAdminCancel CardStatus = "ADMIN_CANCEL"
	CardStatusExpired     CardStatus = "EXPIRED"
)

type CardOrganization string

const (
	CardOrganizationVisa       CardOrganization = "VISA"
	CardOrganizationMasterCard CardOrganization = "MASTER_CARD"
	CardOrganizationDinners    CardOrganization = "DINNERS"
	CardOrganizationAmex       CardOrganization = "AMEX"
	CardOrganizationJCB        CardOrganization = "JCB"
	CardOrganizationDiscover   CardOrganization = "DISCOVER"
)

type SharedAccountStatus string

const (
	SharedAccountStatusApplying    SharedAccountStatus = "APPLYING"
	SharedAccountStatusActive      SharedAccountStatus = "ACTIVE"
	SharedAccountStatusFreeze      SharedAccountStatus = "FREEZE"
	SharedAccountStatusPreFreeze   SharedAccountStatus = "PRE_FREEZE"
	SharedAccountStatusPreUnfreeze SharedAccountStatus = "PRE_UNFREEZE"
	SharedAccountStatusRiskFreeze  SharedAccountStatus = "RISK_FREEZE"
	SharedAccountStatusAdminFreeze SharedAccountStatus = "ADMIN_FREEZE"
	SharedAccountStatusPreCancel   SharedAccountStatus = "PRE_CANCEL"
	SharedAccountStatusCancel      SharedAccountStatus = "CANCEL"
	SharedAccountStatusRiskCancel  SharedAccountStatus = "RISK_CANCEL"
	SharedAccountStatusAdminCancel SharedAccountStatus = "ADMIN_CANCEL"
)

type AvailabilityFlag int

const (
	AvailabilityFlagNo  AvailabilityFlag = 0
	AvailabilityFlagYes AvailabilityFlag = 1
)

func (v AvailabilityFlag) Value() int { return int(v) }

type SharedAccountTransactionType int

const (
	SharedAccountTransactionTypeDeposit             SharedAccountTransactionType = 101
	SharedAccountTransactionTypeWithdraw            SharedAccountTransactionType = 102
	SharedAccountTransactionTypeSharedAccountAdjust SharedAccountTransactionType = 103
	SharedAccountTransactionTypeCardTransaction     SharedAccountTransactionType = 1
)

func (v SharedAccountTransactionType) Code() int { return int(v) }

func (v *SharedAccountTransactionType) UnmarshalJSON(data []byte) error {
	if v == nil || string(data) == "null" {
		return nil
	}
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		switch name {
		case "DEPOSIT":
			*v = SharedAccountTransactionTypeDeposit
		case "WITHDRAW":
			*v = SharedAccountTransactionTypeWithdraw
		case "SHARED_ACCOUNT_ADJUST":
			*v = SharedAccountTransactionTypeSharedAccountAdjust
		case "CARD_TRANSACTION":
			*v = SharedAccountTransactionTypeCardTransaction
		default:
			value, parseErr := strconv.Atoi(name)
			if parseErr != nil {
				return fmt.Errorf("unknown shared account transaction type %q", name)
			}
			*v = SharedAccountTransactionType(value)
		}
		return nil
	}
	var value int
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*v = SharedAccountTransactionType(value)
	return nil
}

type TradeStatus string

const (
	TradeStatusSuccess       TradeStatus = "SUCCESS"
	TradeStatusFail          TradeStatus = "FAIL"
	TradeStatusProcessing    TradeStatus = "PROCESSING"
	TradeStatusPending       TradeStatus = "PENDING"
	TradeStatusRefundPending TradeStatus = "REFUND_PENDING"
	TradeStatusRefund        TradeStatus = "REFUND"
)

// SettleStatus is the local settlement status carried by transaction data.
type SettleStatus string

const (
	SettleStatusSettled    SettleStatus = "SETTLED"
	SettleStatusProcessing SettleStatus = "PROCESSING"
	SettleStatusPending    SettleStatus = "PENDING"
	SettleStatusNotSettle  SettleStatus = "NOT_SETTLE"
)

type MemberTradeType string

const (
	MemberTradeTypeAuth               MemberTradeType = "AUTH"
	MemberTradeTypeAuthVerify         MemberTradeType = "AUTH_VERIFY"
	MemberTradeTypeAuthRevoke         MemberTradeType = "AUTH_REVOKE"
	MemberTradeTypeAuthRefund         MemberTradeType = "AUTH_REFUND"
	MemberTradeTypeAuthCorrective     MemberTradeType = "AUTH_CORRECTIVE"
	MemberTradeTypeAuthRefundReversal MemberTradeType = "AUTH_REFUND_REVERSAL"
	MemberTradeTypeDisputedRefusal    MemberTradeType = "DISPUTED_REFUSAL"
)

type TransactionDirection int

const (
	TransactionDirectionTransferIn  TransactionDirection = 1
	TransactionDirectionTransferOut TransactionDirection = 2
)

func (v TransactionDirection) Code() int { return int(v) }

type ProcessStatus string

const (
	ProcessStatusPending    ProcessStatus = "PENDING"
	ProcessStatusProcessing ProcessStatus = "PROCESSING"
	ProcessStatusSuccess    ProcessStatus = "SUCCESS"
	ProcessStatusFail       ProcessStatus = "FAIL"
)

// RechargeCardOperationType identifies a recharge-card asynchronous operation.
type RechargeCardOperationType string

const (
	RechargeCardOperationTypeRecharge     RechargeCardOperationType = "RECHARGE"
	RechargeCardOperationTypeWithdraw     RechargeCardOperationType = "WITHDRAW"
	RechargeCardOperationTypeModifyLimits RechargeCardOperationType = "MODIFY_LIMITS"
)

// RechargeCardOperationStatus is the result status of a recharge-card operation.
type RechargeCardOperationStatus string

const (
	RechargeCardOperationStatusPending    RechargeCardOperationStatus = "PENDING"
	RechargeCardOperationStatusProcessing RechargeCardOperationStatus = "PROCESSING"
	RechargeCardOperationStatusSuccess    RechargeCardOperationStatus = "SUCCESS"
	RechargeCardOperationStatusFail       RechargeCardOperationStatus = "FAIL"
)

type SharedAccountOpenStatus string

const (
	SharedAccountOpenStatusSuccess    SharedAccountOpenStatus = "SUCCESS"
	SharedAccountOpenStatusFail       SharedAccountOpenStatus = "FAIL"
	SharedAccountOpenStatusProcessing SharedAccountOpenStatus = "PROCESSING"
)

type WalletTransactionType int

const (
	WalletTransactionTypeDeposit               WalletTransactionType = 101
	WalletTransactionTypeWithdraw              WalletTransactionType = 102
	WalletTransactionTypeWalletAdjust          WalletTransactionType = 103
	WalletTransactionTypeFreeze                WalletTransactionType = 201
	WalletTransactionTypeUnfreeze              WalletTransactionType = 202
	WalletTransactionTypeApplyCardFee          WalletTransactionType = 1
	WalletTransactionTypeCardRecharge          WalletTransactionType = 2
	WalletTransactionTypeCardRechargeFee       WalletTransactionType = 3
	WalletTransactionTypeCardRevokeFee         WalletTransactionType = 4
	WalletTransactionTypeCardMinAmountFee      WalletTransactionType = 5
	WalletTransactionTypeCardAuthFee           WalletTransactionType = 6
	WalletTransactionTypeCardCrossBorderFee    WalletTransactionType = 7
	WalletTransactionTypeCardOut               WalletTransactionType = 8
	WalletTransactionTypeRefund                WalletTransactionType = 9
	WalletTransactionTypeCardOutFee            WalletTransactionType = 10
	WalletTransactionTypeTransferIn            WalletTransactionType = 11
	WalletTransactionTypeTransferOut           WalletTransactionType = 12
	WalletTransactionTypeApplyAccountFee       WalletTransactionType = 13
	WalletTransactionTypeAccountServiceFee     WalletTransactionType = 14
	WalletTransactionTypeSharedAccountRecharge WalletTransactionType = 15
	WalletTransactionTypeSharedAccountReduce   WalletTransactionType = 16
	WalletTransactionTypeCardRefundFee         WalletTransactionType = 17
)

func (v WalletTransactionType) Code() int { return int(v) }

type WalletTransactionDirection int

const (
	WalletTransactionDirectionTransferInto WalletTransactionDirection = 1
	WalletTransactionDirectionTransferOut  WalletTransactionDirection = 2
)

func (v WalletTransactionDirection) Code() int { return int(v) }

type WalletTransactionStatus int

const (
	WalletTransactionStatusProcess WalletTransactionStatus = 0
	WalletTransactionStatusSuccess WalletTransactionStatus = 1
	WalletTransactionStatusFail    WalletTransactionStatus = 2
)

func (v WalletTransactionStatus) Code() int { return int(v) }
