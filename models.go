package main

import (
	"encoding/json"
)

// EmailAddress represents the structure of an email address in the user data
type EmailAddress struct {
	EmailAddress string       `json:"email_address"`
	ID           string       `json:"id"`
	LinkedTo     []string     `json:"linked_to"`
	Object       string       `json:"object"`
	Reserved     bool         `json:"reserved"`
	Verification Verification `json:"verification"`
}

// Verification represents the structure of email verification details
type Verification struct {
	Attempts *int   `json:"attempts"`
	ExpireAt *int64 `json:"expire_at"`
	Status   string `json:"status"`
	Strategy string `json:"strategy"`
}

// User represents the user's data structure
type User struct {
	Birthday              *string                `json:"birthday"`
	CreatedAt             int64                  `json:"created_at"`
	EmailAddresses        []EmailAddress         `json:"email_addresses"`
	ExternalAccounts      []string               `json:"external_accounts"`
	ExternalID            *string                `json:"external_id"`
	FirstName             string                 `json:"first_name"`
	Gender                *string                `json:"gender"`
	ID                    string                 `json:"id"`
	ImageURL              string                 `json:"image_url"`
	LastName              *string                `json:"last_name"`
	LastSignInAt          *int64                 `json:"last_sign_in_at"`
	Object                string                 `json:"object"`
	PasswordEnabled       bool                   `json:"password_enabled"`
	PhoneNumbers          []string               `json:"phone_numbers"`
	PrimaryEmailAddressID string                 `json:"primary_email_address_id"`
	PrimaryPhoneNumberID  *string                `json:"primary_phone_number_id"`
	PrimaryWeb3WalletID   *string                `json:"primary_web3_wallet_id"`
	PrivateMetadata       *string                `json:"private_metadata"`
	ProfileImageURL       string                 `json:"profile_image_url"`
	PublicMetadata        map[string]interface{} `json:"public_metadata"`
	TwoFactorEnabled      bool                   `json:"two_factor_enabled"`
	UnsafeMetadata        map[string]interface{} `json:"unsafe_metadata"`
	UpdatedAt             int64                  `json:"updated_at"`
	Username              *string                `json:"username"`
	Web3Wallets           []string               `json:"web3_wallets"`
}

// Organization represents the organization's data structure
type Organization struct {
	AdminDeleteEnabled                   bool                   `json:"admin_delete_enabled"`
	CreatedAt                            int64                  `json:"created_at"`
	CreatedBy                            string                 `json:"created_by"`
	HasImage                             bool                   `json:"has_image"`
	ID                                   string                 `json:"id"`
	ImageURL                             string                 `json:"image_url"`
	MaxAllowedMemberships                int                    `json:"max_allowed_memberships"`
	MembersCount                         int                    `json:"members_count"`
	MissingMemberWithElevatedPermissions bool                   `json:"missing_member_with_elevated_permissions"`
	Name                                 string                 `json:"name"`
	Object                               string                 `json:"object"`
	PendingInvitationsCount              int                    `json:"pending_invitations_count"`
	PrivateMetadata                      map[string]interface{} `json:"private_metadata"`
	PublicMetadata                       map[string]interface{} `json:"public_metadata"`
	Slug                                 string                 `json:"slug"`
	UpdatedAt                            int64                  `json:"updated_at"`
}

// Event represents the main event structure using generics
type Event struct {
	Data            json.RawMessage `json:"data"` // Generic type for event data
	EventAttributes EventAttributes `json:"event_attributes"`
	InstanceID      string          `json:"instance_id,omitempty"`
	Object          string          `json:"object"`
	Timestamp       int64           `json:"timestamp"`
	Type            string          `json:"type"`
}

// EventAttributes represents the structure of event attributes
type EventAttributes struct {
	HTTPRequest struct {
		ClientIP  string `json:"client_ip"`
		UserAgent string `json:"user_agent"`
	} `json:"http_request"`
}
