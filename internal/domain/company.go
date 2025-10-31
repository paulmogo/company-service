package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// CompanyType represents the type of company
type CompanyType string

const (
	CompanyTypeCorporation        CompanyType = "Corporations"
	CompanyTypeNonProfit          CompanyType = "NonProfit"
	CompanyTypeCooperative        CompanyType = "Cooperative"
	CompanyTypeSoleProprietorship CompanyType = "Sole Proprietorship"
)

// Valid company types
var validCompanyTypes = map[CompanyType]bool{
	CompanyTypeCorporation:        true,
	CompanyTypeNonProfit:          true,
	CompanyTypeCooperative:        true,
	CompanyTypeSoleProprietorship: true,
}

// Company represents a company entity
type Company struct {
	ID                uuid.UUID   `json:"id"`
	Name              string      `json:"name"`
	Description       *string     `json:"description,omitempty"`
	AmountOfEmployees int         `json:"amount_of_employees"`
	Registered        bool        `json:"registered"`
	Type              CompanyType `json:"type"`
	CreatedAt         time.Time   `json:"created_at"`
	UpdatedAt         time.Time   `json:"updated_at"`
}

// CreateCompanyRequest represents the request to create a company
type CreateCompanyRequest struct {
	Name              string      `json:"name" binding:"required,max=15"`
	Description       *string     `json:"description,omitempty" binding:"omitempty,max=3000"`
	AmountOfEmployees int         `json:"amount_of_employees" binding:"required,min=0"`
	Registered        bool        `json:"registered"`
	Type              CompanyType `json:"type" binding:"required"`
}

// PatchCompanyRequest represents the request to patch a company
type PatchCompanyRequest struct {
	Name              *string      `json:"name,omitempty" binding:"omitempty,max=15"`
	Description       *string      `json:"description,omitempty" binding:"omitempty,max=3000"`
	AmountOfEmployees *int         `json:"amount_of_employees,omitempty" binding:"omitempty,min=0"`
	Registered        *bool        `json:"registered,omitempty"`
	Type              *CompanyType `json:"type,omitempty"`
}

// Validate validates the company data
func (c *Company) Validate() error {
	if c.ID == uuid.Nil {
		return errors.New("id is required")
	}

	if c.Name == "" {
		return errors.New("name is required")
	}

	if len(c.Name) > 15 {
		return errors.New("name must not exceed 15 characters")
	}

	if c.Description != nil && len(*c.Description) > 3000 {
		return errors.New("description must not exceed 3000 characters")
	}

	if c.AmountOfEmployees < 0 {
		return errors.New("amount_of_employees must be non-negative")
	}

	if !validCompanyTypes[c.Type] {
		return errors.New("invalid company type")
	}

	return nil
}

// IsValidCompanyType checks if the company type is valid
func IsValidCompanyType(ct CompanyType) bool {
	return validCompanyTypes[ct]
}

// ValidateCreateRequest validates the create company request
func ValidateCreateRequest(req *CreateCompanyRequest) error {
	if req.Name == "" {
		return errors.New("name is required")
	}

	if len(req.Name) > 15 {
		return errors.New("name must not exceed 15 characters")
	}

	if req.Description != nil && len(*req.Description) > 3000 {
		return errors.New("description must not exceed 3000 characters")
	}

	if req.AmountOfEmployees < 0 {
		return errors.New("amount_of_employees must be non-negative")
	}

	if !IsValidCompanyType(req.Type) {
		return errors.New("invalid company type")
	}

	return nil
}

// ValidatePatchRequest validates the patch company request
func ValidatePatchRequest(req *PatchCompanyRequest) error {
	if req.Name != nil && len(*req.Name) > 15 {
		return errors.New("name must not exceed 15 characters")
	}

	if req.Description != nil && len(*req.Description) > 3000 {
		return errors.New("description must not exceed 3000 characters")
	}

	if req.AmountOfEmployees != nil && *req.AmountOfEmployees < 0 {
		return errors.New("amount_of_employees must be non-negative")
	}

	if req.Type != nil && !IsValidCompanyType(*req.Type) {
		return errors.New("invalid company type")
	}

	return nil
}
