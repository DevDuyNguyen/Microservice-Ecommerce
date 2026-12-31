package OutputAdapters

import (
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	MyLogger "Employee-Service/helpers/Logger"
	"context"
	"database/sql"
	"errors"
	"io"
	"testing"
)

func newTestLogger(t *testing.T) MyLogger.LoggerI {
	t.Helper()
	logger, err := MyLogger.New(io.Discard, MyLogger.LevelFatal)
	if err != nil {
		t.Fatal(err)
	}
	return logger
}

func newTestDAO(t *testing.T) *EmployeeDAO {
	t.Helper()
	dao, err := NewEmployeeDAO(newTestDatabase(t), newTestLogger(t))
	if err != nil {
		t.Fatal(err)
	}
	return dao
}

func testEmployee(email string) DomainObjects.Employee {
	return DomainObjects.Employee{
		Name:        "Nguyễn Văn A",
		ImageURL:    "https://cdn.example.com/a.png",
		Role:        DomainObjects.Staff,
		Email:       email,
		PhoneNumber: "0912345678",
		Address:     "12 Nguyễn Huệ",
	}
}

func mustCreate(t *testing.T, dao *EmployeeDAO, email string) DomainObjects.Employee {
	t.Helper()
	created, err := dao.CreateEmployee(context.Background(), testEmployee(email))
	if err != nil {
		t.Fatalf("cannot create %s: %v", email, err)
	}
	return created
}

// compares everything except the fields filled in by the database
func assertSameInfo(t *testing.T, got, want DomainObjects.Employee) {
	t.Helper()
	got.ID, got.CreatedAt, got.UpdatedAt = want.ID, want.CreatedAt, want.UpdatedAt
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func assertSameEmployee(t *testing.T, got, want DomainObjects.Employee) {
	t.Helper()
	assertSameInfo(t, got, want)
	if got.ID != want.ID || !got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestNewEmployeeDAO_MissingDependencies(t *testing.T) {
	if _, err := NewEmployeeDAO(nil, newTestLogger(t)); err == nil {
		t.Error("want an error without DatabaseManager")
	}
	if _, err := NewEmployeeDAO(&DatabaseManager{}, nil); err == nil {
		t.Error("want an error without logger")
	}
	if _, err := NewEmployeeDAO(&DatabaseManager{}, newTestLogger(t)); !errors.Is(err, ErrDatabaseConnectionIsNotProvided) {
		t.Errorf("error = %v, want ErrDatabaseConnectionIsNotProvided", err)
	}
}

func TestEmployeeDAO_CreateAndGet(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()

	created := mustCreate(t, dao, "a@example.com")
	assertSameInfo(t, created, testEmployee("a@example.com"))
	if created.ID == 0 || created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Errorf("id or timestamps are not filled in: %+v", created)
	}

	byID, err := dao.GetEmployeeByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertSameEmployee(t, byID, created)

	byEmail, err := dao.GetEmployeeByEmail(ctx, "a@example.com")
	if err != nil {
		t.Fatal(err)
	}
	assertSameEmployee(t, byEmail, created)
}

func TestEmployeeDAO_EmailExists(t *testing.T) {
	dao := newTestDAO(t)
	mustCreate(t, dao, "a@example.com")
	for email, want := range map[string]bool{"a@example.com": true, "b@example.com": false} {
		got, err := dao.IsThereAnyExistingEmployeeWithEmail(context.Background(), email)
		if err != nil || got != want {
			t.Errorf("%s: got (%v, %v), want (%v, nil)", email, got, err, want)
		}
	}
}

func TestEmployeeDAO_DuplicateEmail(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()
	mustCreate(t, dao, "a@example.com")
	second := mustCreate(t, dao, "b@example.com")

	if _, err := dao.CreateEmployee(ctx, testEmployee("a@example.com")); !errors.Is(err, ErrEmailAlreadyExisted) {
		t.Errorf("create: error = %v, want ErrEmailAlreadyExisted", err)
	}
	second.Email = "a@example.com"
	if _, err := dao.UpdateEmployee(ctx, second); !errors.Is(err, ErrEmailAlreadyExisted) {
		t.Errorf("update: error = %v, want ErrEmailAlreadyExisted", err)
	}
}

// the CHECK constraint is the last protection when validation is skipped
func TestEmployeeDAO_InvalidRoleIsRejected(t *testing.T) {
	e := testEmployee("a@example.com")
	e.Role = "Boss"
	if _, err := newTestDAO(t).CreateEmployee(context.Background(), e); !errors.Is(err, ErrSomethingWentWrong) {
		t.Errorf("error = %v, want ErrSomethingWentWrong", err)
	}
}

func TestEmployeeDAO_List(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()

	employees, err := dao.ListEmployees(ctx, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if employees == nil || len(employees) != 0 {
		t.Errorf("got %v, want an empty list that is not nil", employees)
	}

	for _, email := range []string{"a@example.com", "b@example.com", "c@example.com"} {
		mustCreate(t, dao, email)
	}
	page, err := dao.ListEmployees(ctx, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 2 || page[0].Email != "b@example.com" || page[1].Email != "c@example.com" {
		t.Errorf("limit 2 offset 1 returned %+v, want b then c", page)
	}
}

func TestEmployeeDAO_Update(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()
	created := mustCreate(t, dao, "a@example.com")
	other := mustCreate(t, dao, "other@example.com")

	change := DomainObjects.Employee{
		ID: created.ID, Name: "Trần Thị B", ImageURL: "", Role: DomainObjects.Admin,
		Email: "b@example.com", PhoneNumber: "0387654321", Address: "Hà Nội",
	}
	updated, err := dao.UpdateEmployee(ctx, change)
	if err != nil {
		t.Fatal(err)
	}
	assertSameInfo(t, updated, change)
	if updated.ID != created.ID || !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("id or created_at changed: %+v", updated)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("updated_at = %v, want later than %v", updated.UpdatedAt, created.UpdatedAt)
	}

	saved, err := dao.GetEmployeeByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertSameEmployee(t, saved, updated)

	untouched, err := dao.GetEmployeeByID(ctx, other.ID)
	if err != nil {
		t.Fatal(err)
	}
	assertSameEmployee(t, untouched, other)
}

func TestEmployeeDAO_Delete(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()
	created := mustCreate(t, dao, "a@example.com")
	other := mustCreate(t, dao, "other@example.com")

	if err := dao.DeleteEmployee(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := dao.GetEmployeeByID(ctx, created.ID); !errors.Is(err, ErrNoMatchingRecord) {
		t.Errorf("error = %v, want ErrNoMatchingRecord", err)
	}
	if _, err := dao.GetEmployeeByID(ctx, other.ID); err != nil {
		t.Errorf("another employee was deleted too: %v", err)
	}
}

func TestEmployeeDAO_NoMatchingRecord(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()
	missing := testEmployee("missing@example.com")
	missing.ID = 999

	calls := map[string]func() error{
		"get by id":    func() error { _, err := dao.GetEmployeeByID(ctx, 999); return err },
		"get by email": func() error { _, err := dao.GetEmployeeByEmail(ctx, missing.Email); return err },
		"update":       func() error { _, err := dao.UpdateEmployee(ctx, missing); return err },
		"delete":       func() error { return dao.DeleteEmployee(ctx, 999) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); !errors.Is(err, ErrNoMatchingRecord) {
				t.Errorf("error = %v, want ErrNoMatchingRecord", err)
			}
		})
	}
}

// does not need Postgres: a closed connection makes every query fail
func TestEmployeeDAO_DatabaseErrorIsHidden(t *testing.T) {
	db, err := sql.Open("pgx", "host=127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	dao, err := NewEmployeeDAO(&DatabaseManager{db: db}, newTestLogger(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	e := testEmployee("a@example.com")

	calls := map[string]func() error{
		"create":       func() error { _, err := dao.CreateEmployee(ctx, e); return err },
		"email exists": func() error { _, err := dao.IsThereAnyExistingEmployeeWithEmail(ctx, e.Email); return err },
		"get by id":    func() error { _, err := dao.GetEmployeeByID(ctx, 1); return err },
		"get by email": func() error { _, err := dao.GetEmployeeByEmail(ctx, e.Email); return err },
		"list":         func() error { _, err := dao.ListEmployees(ctx, 10, 0); return err },
		"update":       func() error { _, err := dao.UpdateEmployee(ctx, e); return err },
		"delete":       func() error { return dao.DeleteEmployee(ctx, 1) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); err != ErrSomethingWentWrong {
				t.Errorf("error = %v, want exactly ErrSomethingWentWrong", err)
			}
		})
	}
}
