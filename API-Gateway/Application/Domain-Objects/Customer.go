package DomainObjects

import "time"

type Statuses string

const (
	Active      Statuses = "Active"
	InActive    Statuses = "InActive"
	UnActivated Statuses = "UnActivated"
)

type Customer struct {
	ID                 int64    `json:"id,omitempty"`
	Status             Statuses `json:"status"`
	LastPasswordUpdate time.Time `json:"last_password_update"`
}

type FullCustomer struct {
	ID              int64    `json:"id,omitempty"`
	Name            string   `json:"name"`
	Email           string   `json:"email"`
	PhoneNumber     string   `json:"phone_number"`
	Status          Statuses `json:"status"`
	PhysicalAddress string   `json:"physical_address"`
}