package DomainObjects

type Statuses string

const (
	Active      Statuses = "Active"
	InActive    Statuses = "InActive"
	UnActivated Statuses = "UnActivated"
)

type Customer struct {
	ID              int64    `json:"id,omitempty"`
	Name            string   `json:"name"`
	Email           string   `json:"email"`
	PhoneNumber     string   `json:"phone_number"`
	Password        string   `json:"password"`
	ConfirmPassword string   `json:"confirm_password"`
	Status          Statuses `json:"status"`
	PhysicalAddress string   `json:"physical_address"`
}