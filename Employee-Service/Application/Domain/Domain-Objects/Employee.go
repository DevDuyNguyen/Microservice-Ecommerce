package DomainObjects

import "time"

type Roles string

const (
	Admin Roles = "Admin"
	BootstrapAdmin Roles = "Bootstrap Admin"
	InventoryManager Roles="Inventory Manager"
	WarehouseStaff Roles="Warehouse Staff"
	FulfillmentStaff Roles="Fulfillment Staff"
	Carrier Roles="Carrier"
)
func (r Roles) IsValid() bool {
	return 	r == Admin || 
	r == BootstrapAdmin ||
	r == InventoryManager ||
	r == WarehouseStaff ||
	r == FulfillmentStaff ||
	r == Carrier
}

type Statuses string

const (
	Active      Statuses = "Active"
	InActive    Statuses = "InActive"
	UnActivated Statuses = "UnActivated"
)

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
	Status      Statuses `json:"status"` 
	Password        string   `json:"password"`
	ConfirmPassword string   `json:"confirm_password"`
}
