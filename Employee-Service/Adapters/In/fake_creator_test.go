package InputAdapters

import (
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	MyLogger "Employee-Service/helpers/Logger"
	"context"
	"io"
	"testing"
	"time"
)

var fixedTime = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

// fake of the input port ForCreatingNewEmployee, shared by the HTTP and gRPC adapter tests
type fakeCreator struct {
	err        error                   // returned when not nil
	panicValue any                     // panics when not nil
	received   *DomainObjects.Employee // what the adapter passed to the port, nil = never called
}

func (f *fakeCreator) CreateEmployee(_ context.Context, e DomainObjects.Employee) (DomainObjects.Employee, error) {
	received := e // copy, because e is changed below
	f.received = &received
	if f.panicValue != nil {
		panic(f.panicValue)
	}
	if f.err != nil {
		return DomainObjects.Employee{}, f.err
	}
	e.ID = 7
	e.CreatedAt = fixedTime
	e.UpdatedAt = fixedTime
	return e, nil
}

func newTestLogger(t *testing.T) MyLogger.LoggerI {
	t.Helper()
	logger, err := MyLogger.New(io.Discard, MyLogger.LevelFatal)
	if err != nil {
		t.Fatal(err)
	}
	return logger
}
