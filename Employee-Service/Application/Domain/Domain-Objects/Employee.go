package DomainObjects

import "time"

type Roles string

const (
	Admin Roles = "Admin"
	Staff Roles = "Staff"
)

func (r Roles) IsValid() bool {
	return r == Admin || r == Staff
}

type Employee struct {
	ID          int64     `json:"id,omitempty"`
	Name        string    `json:"name"`
	ImageURL    string    `json:"image_url"`
	Role        Roles     `json:"role"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	Address     string    `json:"address"`
	CreatedAt   time.Time `json:"created_at,omitzero"`
	UpdatedAt   time.Time `json:"updated_at,omitzero"`
}
