package DomainObjects

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRoles_IsValid(t *testing.T) {
	cases := map[Roles]bool{
		Admin:   true,
		Staff:   true,
		"":      false,
		"admin": false, // case sensitive, same as the CHECK constraint in the database
		"Boss":  false,
	}
	for role, want := range cases {
		if got := role.IsValid(); got != want {
			t.Errorf("Roles(%q).IsValid() = %v, want %v", role, got, want)
		}
	}
}

func TestEmployee_JSON(t *testing.T) {
	empty, err := json.Marshal(Employee{})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"id"`, `"created_at"`, `"updated_at"`} {
		if strings.Contains(string(empty), field) {
			t.Errorf("%s must be left out when it is not set: %s", field, empty)
		}
	}

	want := Employee{
		ID: 1, Name: "A", ImageURL: "https://a.b/c.png", Role: Staff, Email: "a@b.com",
		PhoneNumber: "0912345678", Address: "HCM",
		CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		UpdatedAt: time.Date(2026, 1, 3, 3, 4, 5, 0, time.UTC),
	}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var got Employee
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}
