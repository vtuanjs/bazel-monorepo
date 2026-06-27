package domain

import "time"

// CreateUnitLoadsInput is the input for bulk unit load creation.
type CreateUnitLoadsInput struct {
	OrgID    string
	Quantity int32
}

// UpdateUnitLoadInput is the input for updating a unit load.
type UpdateUnitLoadInput struct {
	ID      string
	Status  UnitLoadStatus
	Items   []byte
	Version int32
}

// DeleteUnitLoadInput carries the identity and version for a soft delete.
type DeleteUnitLoadInput struct {
	ID      string
	Version int32
}

// ListUnitLoadsInput carries pagination and filter parameters.
type ListUnitLoadsInput struct {
	OrgID  string
	Search *string
	Status *UnitLoadStatus
	Page   int32
	Limit  int32
}

// UnitLoadOutput is the read representation of a UnitLoad.
type UnitLoadOutput struct {
	ID        string
	OrgID     string
	Code      string
	Status    UnitLoadStatus
	Items     []byte
	Version   int32
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ToOutput converts a domain UnitLoad to its output DTO.
// Panics if ul is nil — always guard with `if err != nil { return nil, err }` first.
func ToOutput(ul *UnitLoad) *UnitLoadOutput {
	return &UnitLoadOutput{
		ID:        ul.ID,
		OrgID:     ul.OrgID,
		Code:      ul.Code,
		Status:    ul.Status,
		Items:     ul.Items,
		Version:   ul.Version,
		CreatedAt: ul.CreatedAt,
		UpdatedAt: ul.UpdatedAt,
	}
}
