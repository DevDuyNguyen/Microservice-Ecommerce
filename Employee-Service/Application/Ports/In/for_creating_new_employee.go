package InputForts

import (
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	"context"
)

type ForCreatingNewEmployee interface {
	// Returns the created employee (with id, created_at, updated_at)
	CreateEmployee(ctx context.Context, employee DomainObjects.Employee) (DomainObjects.Employee, error)
}
