package Services

import (
	OutputAdapters "Employee-Service/Adapters/Out"
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	MyLogger "Employee-Service/helpers/Logger"
	"context"
	"errors"
	"io"
	"testing"
	"strings"
)

type fakeEmployeeRepo struct {
	existingEmails map[string]bool
	createErr      error
	created        *DomainObjects.Employee
}

func (f *fakeEmployeeRepo) CreateEmployee(_ context.Context, e DomainObjects.Employee) (DomainObjects.Employee, error) {
	if f.createErr != nil {
		return DomainObjects.Employee{}, f.createErr
	}
	e.ID = 1
	f.created = &e
	return e, nil
}
func (f *fakeEmployeeRepo) IsThereAnyExistingEmployeeWithEmail(_ context.Context, email string) (bool, error) {
	return f.existingEmails[email], nil
}
func (f *fakeEmployeeRepo) GetEmployeeByID(context.Context, int64) (DomainObjects.Employee, error) {
	return DomainObjects.Employee{}, nil
}
func (f *fakeEmployeeRepo) GetEmployeeByEmail(context.Context, string) (DomainObjects.Employee, error) {
	return DomainObjects.Employee{}, nil
}
func (f *fakeEmployeeRepo) ListEmployees(context.Context, int32, int32) ([]DomainObjects.Employee, error) {
	return nil, nil
}
func (f *fakeEmployeeRepo) UpdateEmployee(_ context.Context, e DomainObjects.Employee) (DomainObjects.Employee, error) {
	return e, nil
}
func (f *fakeEmployeeRepo) DeleteEmployee(context.Context, int64) error { return nil }

func validEmployee() DomainObjects.Employee {
	return DomainObjects.Employee{
		Name:        "Nguyen Van A",
		ImageURL:    "https://cdn.example.com/a.png",
		Role:        DomainObjects.Staff,
		Email:       " A@Example.com ",
		PhoneNumber: "0912345678",
		Address:     "12 Nguyen Hue, Quan 1, TP.HCM",
	}
}

func newService(t *testing.T, repo *fakeEmployeeRepo) *CreatingEmployeeService {
	t.Helper()
	logger, _ := MyLogger.New(io.Discard, MyLogger.LevelFatal)
	s, err := NewCreatingEmployeeService(repo, logger)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCreateEmployee_Success(t *testing.T) {
	repo := &fakeEmployeeRepo{}
	got, err := newService(t, repo).CreateEmployee(context.Background(), validEmployee())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 1 {
		t.Errorf("id = %d, want 1", got.ID)
	}
	if repo.created.Email != "a@example.com" {
		t.Errorf("email not normalized: %q", repo.created.Email)
	}
}

func TestCreateEmployee_WithoutImage(t *testing.T) {
	e := validEmployee()
	e.ImageURL = ""
	if _, err := newService(t, &fakeEmployeeRepo{}).CreateEmployee(context.Background(), e); err != nil {
		t.Fatalf("image is optional, got error: %v", err)
	}
}

func TestCreateEmployee_ValidationErrors(t *testing.T) {
	cases := map[string]func(e *DomainObjects.Employee){
		"missing name":    func(e *DomainObjects.Employee) { e.Name = "  " },
		"invalid image":   func(e *DomainObjects.Employee) { e.ImageURL = "not-a-link" },
		"invalid role":    func(e *DomainObjects.Employee) { e.Role = "Boss" },
		"missing email":   func(e *DomainObjects.Employee) { e.Email = "" },
		"invalid email":   func(e *DomainObjects.Employee) { e.Email = "abc" },
		"invalid phone":   func(e *DomainObjects.Employee) { e.PhoneNumber = "123" },
		"missing address": func(e *DomainObjects.Employee) { e.Address = "" },
		"name too long":  func(e *DomainObjects.Employee) { e.Name = strings.Repeat("a", 101) },
		"email too long": func(e *DomainObjects.Employee) { e.Email = strings.Repeat("a", 250) + "@example.com" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			e := validEmployee()
			mutate(&e)
			_, err := newService(t, &fakeEmployeeRepo{}).CreateEmployee(context.Background(), e)
			if !errors.As(err, new(*ValidationError)) {
				t.Fatalf("want ValidationError, got %v", err)
			}
		})
	}
}

func TestCreateEmployee_DuplicateEmail(t *testing.T) {
	repo := &fakeEmployeeRepo{existingEmails: map[string]bool{"a@example.com": true}}
	_, err := newService(t, repo).CreateEmployee(context.Background(), validEmployee())
	if !errors.As(err, new(*ValidationError)) {
		t.Fatalf("want ValidationError, got %v", err)
	}

	// unique violation caught by the database (race between check and insert)
	repo = &fakeEmployeeRepo{createErr: OutputAdapters.ErrEmailAlreadyExisted}
	_, err = newService(t, repo).CreateEmployee(context.Background(), validEmployee())
	if !errors.As(err, new(*ValidationError)) {
		t.Fatalf("want ValidationError, got %v", err)
	}
}

func TestCreateEmployee_DatabaseError(t *testing.T) {
	repo := &fakeEmployeeRepo{createErr: OutputAdapters.ErrSomethingWentWrong}
	_, err := newService(t, repo).CreateEmployee(context.Background(), validEmployee())
	if !errors.Is(err, ErrSomethingWentWrong) {
		t.Fatalf("want ErrSomethingWentWrong, got %v", err)
	}
}
