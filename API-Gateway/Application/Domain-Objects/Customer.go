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