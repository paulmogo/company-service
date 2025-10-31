package domain

import (
	"time"

	"github.com/google/uuid"
)

// EventType represents the type of event
type EventType string

const (
	EventTypeCompanyCreated EventType = "company.created"
	EventTypeCompanyUpdated EventType = "company.updated"
	EventTypeCompanyDeleted EventType = "company.deleted"
)

// CompanyEvent represents an event related to a company
type CompanyEvent struct {
	ID        uuid.UUID   `json:"id"`
	Type      EventType   `json:"type"`
	CompanyID uuid.UUID   `json:"company_id"`
	Company   *Company    `json:"company,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
	UserID    string      `json:"user_id,omitempty"`
}

// EventProducer defines the interface for producing events
type EventProducer interface {
	Publish(event *CompanyEvent) error
	Close() error
}
