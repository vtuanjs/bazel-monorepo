package domain

import (
	"time"

	"github.com/vtuanjsorg/monorepo/libs/go/idutil"
)

// Type is a system_setting_type enum value: which 3PL carrier the stored
// access token belongs to.
//
// The legacy `ESystemSettingType` literals carried stray spaces
// (' NINJAVAN_ACCESS_TOKEN', ' AHAMOVE_ACCESS_TOKEN ') — a typo rather than a
// contract, so the values below are the trimmed forms.
type Type string

const (
	TypeNinjavanAccessToken Type = "NINJAVAN_ACCESS_TOKEN"
	TypeAhamoveAccessToken  Type = "AHAMOVE_ACCESS_TOKEN"
)

// Valid reports whether t is a known carrier setting type.
func (t Type) Valid() bool {
	switch t {
	case TypeNinjavanAccessToken, TypeAhamoveAccessToken:
		return true
	}
	return false
}

// SystemSetting is one carrier credential belonging to one org.
type SystemSetting struct {
	ID          string
	OrgID       string
	SettingType Type
	AccessToken string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CreatedByID *string
	UpdatedByID *string
	DeletedAt   *time.Time
	Version     int32
}

// NewSystemSetting builds a fresh SystemSetting aggregate.
// Version is DB-managed (DEFAULT 1 on insert) and read back from the row.
func NewSystemSetting(orgID string, in SaveSystemSettingInput, actorID string) SystemSetting {
	return SystemSetting{
		ID:          idutil.Uuidv7(),
		OrgID:       orgID,
		SettingType: in.SettingType,
		AccessToken: in.AccessToken,
		CreatedByID: &actorID,
		UpdatedByID: &actorID,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
}

// ReplaceToken swaps the stored access token for a fresh one.
func (s *SystemSetting) ReplaceToken(accessToken string) {
	s.AccessToken = accessToken
}

// MarkUpdated stamps the audit fields for a mutation made by actorID. Call it
// alongside every state-change method; version is bumped by the repository.
func (s *SystemSetting) MarkUpdated(actorID string) {
	s.UpdatedAt = time.Now().UTC()
	s.UpdatedByID = &actorID
}
