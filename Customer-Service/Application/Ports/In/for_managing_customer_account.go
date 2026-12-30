package InputForts

import DomainObjects "Customer-Service/Application/Domain/Domain-Objects"

type Roles string

const (
	Customer Roles = "customer"
)

type Identity struct {
	ID int64 `json:"id"`
	Role       Roles `json:"role"`
}

type ForManagingCustomerAccount interface {
	ViewCustomerAccount(idt Identity, target_customer_acc_id int64) (DomainObjects.Customer, error)
	UpdatingCustomerAccount(idt Identity, id int64, name string, addr string) (DomainObjects.Customer, error)
	UpdateCustomerPassword(idt Identity, id int64, old_pass string, new_pass string) (error)
}