package service

import (
	"context"
	"fmt"
	"time"

	"github.com/paulmogo/company-service/internal/domain"
	"github.com/google/uuid"
)

// CompanyService handles business logic for companies
type CompanyService struct {
	repo     domain.CompanyRepository
	producer domain.EventProducer
}

// NewCompanyService creates a new CompanyService
func NewCompanyService(repo domain.CompanyRepository, producer domain.EventProducer) *CompanyService {
	return &CompanyService{
		repo:     repo,
		producer: producer,
	}
}

// Create creates a new company
func (s *CompanyService) Create(ctx context.Context, req *domain.CreateCompanyRequest, userID string) (*domain.Company, error) {
	// Validate request
	if err := domain.ValidateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Check if company with same name already exists
	existing, err := s.repo.GetByName(ctx, req.Name)
	if err != nil && err != domain.ErrNotFound {
		return nil, fmt.Errorf("failed to check existing company: %w", err)
	}
	if existing != nil {
		return nil, domain.ErrAlreadyExists
	}

	// Create company
	now := time.Now()
	company := &domain.Company{
		ID:                uuid.New(),
		Name:              req.Name,
		Description:       req.Description,
		AmountOfEmployees: req.AmountOfEmployees,
		Registered:        req.Registered,
		Type:              req.Type,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.Create(ctx, company); err != nil {
		return nil, fmt.Errorf("failed to create company: %w", err)
	}

	// Publish event
	event := &domain.CompanyEvent{
		ID:        uuid.New(),
		Type:      domain.EventTypeCompanyCreated,
		CompanyID: company.ID,
		Company:   company,
		Timestamp: time.Now(),
		UserID:    userID,
	}

	if err := s.producer.Publish(event); err != nil {
		// Log error but don't fail the operation
		fmt.Printf("failed to publish event: %v\n", err)
	}

	return company, nil
}

// GetByID retrieves a company by ID
func (s *CompanyService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Company, error) {
	company, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return company, nil
}

// Patch updates a company with partial data
func (s *CompanyService) Patch(ctx context.Context, id uuid.UUID, req *domain.PatchCompanyRequest, userID string) (*domain.Company, error) {
	// Validate request
	if err := domain.ValidatePatchRequest(req); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Get existing company
	company, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Check if new name already exists
	if req.Name != nil && *req.Name != company.Name {
		existing, err := s.repo.GetByName(ctx, *req.Name)
		if err != nil && err != domain.ErrNotFound {
			return nil, fmt.Errorf("failed to check existing company: %w", err)
		}
		if existing != nil {
			return nil, domain.ErrAlreadyExists
		}
	}

	// Apply patches
	if req.Name != nil {
		company.Name = *req.Name
	}
	if req.Description != nil {
		company.Description = req.Description
	}
	if req.AmountOfEmployees != nil {
		company.AmountOfEmployees = *req.AmountOfEmployees
	}
	if req.Registered != nil {
		company.Registered = *req.Registered
	}
	if req.Type != nil {
		company.Type = *req.Type
	}
	company.UpdatedAt = time.Now()

	// Update company
	if err := s.repo.Update(ctx, company); err != nil {
		return nil, fmt.Errorf("failed to update company: %w", err)
	}

	// Publish event
	event := &domain.CompanyEvent{
		ID:        uuid.New(),
		Type:      domain.EventTypeCompanyUpdated,
		CompanyID: company.ID,
		Company:   company,
		Timestamp: time.Now(),
		UserID:    userID,
	}

	if err := s.producer.Publish(event); err != nil {
		fmt.Printf("failed to publish event: %v\n", err)
	}

	return company, nil
}

// Delete deletes a company
func (s *CompanyService) Delete(ctx context.Context, id uuid.UUID, userID string) error {
	// Check if company exists
	company, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete company
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete company: %w", err)
	}

	// Publish event
	event := &domain.CompanyEvent{
		ID:        uuid.New(),
		Type:      domain.EventTypeCompanyDeleted,
		CompanyID: company.ID,
		Company:   company,
		Timestamp: time.Now(),
		UserID:    userID,
	}

	if err := s.producer.Publish(event); err != nil {
		fmt.Printf("failed to publish event: %v\n", err)
	}

	return nil
}
