package OutputForts

import (
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	"context"
)

type ForCRUDEmployee interface {
	CreateEmployee(ctx context.Context, employee DomainObjects.Employee) (DomainObjects.Employee, error)
	IsThereAnyExistingEmployeeWithEmail(ctx context.Context, email string) (bool, error)
	GetEmployeeByID(ctx context.Context, id int64) (DomainObjects.Employee, error)
	GetEmployeeByEmail(ctx context.Context, email string) (DomainObjects.Employee, error)
	ListEmployees(ctx context.Context, limit int32, offset int32) ([]DomainObjects.Employee, error)
	UpdateEmployee(ctx context.Context, employee DomainObjects.Employee) (DomainObjects.Employee, error)
	DeleteEmployee(ctx context.Context, id int64) error
}
