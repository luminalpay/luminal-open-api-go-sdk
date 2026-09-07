package openapisdk

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// LocalDate preserves the server's ISO-8601 date-only representation.
type LocalDate string

// UnmarshalJSON accepts both the ISO-8601 string form and the array form
// emitted by Jackson for java.time.LocalDate, such as [1990, 1, 15].
func (d *LocalDate) UnmarshalJSON(data []byte) error {
	if d == nil {
		return nil
	}
	text := strings.TrimSpace(string(data))
	if text == "null" {
		*d = ""
		return nil
	}
	if strings.HasPrefix(text, "\"") {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*d = LocalDate(value)
		return nil
	}
	var parts []int
	if err := json.Unmarshal(data, &parts); err != nil {
		return fmt.Errorf("local date must be an ISO-8601 string or [year, month, day]: %w", err)
	}
	if len(parts) != 3 {
		return fmt.Errorf("local date array must contain year, month, and day")
	}
	value := time.Date(parts[0], time.Month(parts[1]), parts[2], 0, 0, 0, 0, time.UTC)
	if value.Year() != parts[0] || int(value.Month()) != parts[1] || value.Day() != parts[2] {
		return fmt.Errorf("invalid local date array %v", parts)
	}
	*d = LocalDate(value.Format("2006-01-02"))
	return nil
}

// CardHolderCreateRequest contains the profile fields required to create a cardholder.
type CardHolderCreateRequest struct {
	LastName     string    `json:"lastName,omitempty"`
	FirstName    string    `json:"firstName,omitempty"`
	BirthDate    LocalDate `json:"birthDate,omitempty"`
	Mail         string    `json:"mail,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	AreaCode     string    `json:"areaCode,omitempty"`
	CountryID    int64     `json:"countryId,omitempty"`
	PostalCode   string    `json:"postalCode,omitempty"`
	State        string    `json:"state,omitempty"`
	City         string    `json:"city,omitempty"`
	AddressLine1 string    `json:"addressLine1,omitempty"`
	AddressLine2 string    `json:"addressLine2,omitempty"`
}

// CardHolderModifyRequest contains the editable profile fields of a cardholder.
type CardHolderModifyRequest struct {
	CardHolderID int64     `json:"cardHolderId,omitempty"`
	LastName     string    `json:"lastName,omitempty"`
	FirstName    string    `json:"firstName,omitempty"`
	BirthDate    LocalDate `json:"birthDate,omitempty"`
	Mail         string    `json:"mail,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	AreaCode     string    `json:"areaCode,omitempty"`
	CountryID    int64     `json:"countryId,omitempty"`
	PostalCode   string    `json:"postalCode,omitempty"`
	State        string    `json:"state,omitempty"`
	City         string    `json:"city,omitempty"`
	AddressLine1 string    `json:"addressLine1,omitempty"`
	AddressLine2 string    `json:"addressLine2,omitempty"`
}

// CardHolderPageRequest filters cardholders.
type CardHolderPageRequest struct {
	PageNo       int     `json:"pageNo,omitempty"`
	PageSize     int     `json:"pageSize,omitempty"`
	CardHolderID int64   `json:"cardHolderId,omitempty"`
	Name         string  `json:"name,omitempty"`
	Phone        string  `json:"phone,omitempty"`
	Mail         string  `json:"mail,omitempty"`
	CreateTime   []int64 `json:"createTime,omitempty"`
}

// CardHolderCardPageRequest filters cards associated with a cardholder.
type CardHolderCardPageRequest struct {
	PageNo       int   `json:"pageNo,omitempty"`
	PageSize     int   `json:"pageSize,omitempty"`
	CardHolderID int64 `json:"cardHolderId,omitempty"`
	MemberCardID int64 `json:"memberCardId,omitempty"`
}

// CardHolderDetailResponse is the complete cardholder profile.
type CardHolderDetailResponse struct {
	CardHolderID int64         `json:"cardHolderId"`
	LastName     string        `json:"lastName"`
	FirstName    string        `json:"firstName"`
	BirthDate    LocalDate     `json:"birthDate"`
	Mail         string        `json:"mail"`
	Phone        string        `json:"phone"`
	AreaCode     string        `json:"areaCode"`
	CountryID    int64         `json:"countryId"`
	PostalCode   string        `json:"postalCode"`
	State        string        `json:"state"`
	City         string        `json:"city"`
	AddressLine1 string        `json:"addressLine1"`
	AddressLine2 string        `json:"addressLine2"`
	CreateTime   LocalDateTime `json:"createTime"`
}

// CardHolderPageResponse is one cardholder list item.
type CardHolderPageResponse struct {
	CreateTime   LocalDateTime `json:"createTime"`
	CardHolderID int64         `json:"cardHolderId"`
	FullName     string        `json:"fullName"`
	FullPhone    string        `json:"fullPhone"`
	Mail         string        `json:"mail"`
}

// CardHolderCardResponse describes a card associated with a cardholder.
type CardHolderCardResponse struct {
	MemberCardID int64         `json:"memberCardId"`
	MaskCardNo   string        `json:"maskCardNo"`
	OpenTime     LocalDateTime `json:"openTime"`
}

// CardHolderCountryResponse describes a supported cardholder country or region.
type CardHolderCountryResponse struct {
	CountryID      int64  `json:"countryId"`
	CountryName    string `json:"countryName"`
	CountryCode    string `json:"countryCode"`
	AreaCode       string `json:"areaCode"`
	PhoneMaxLength int    `json:"phoneMaxLength"`
}
