package InputAdapters

import (
	pb "Employee-Service/Adapters/In/EmployeeGRPC"
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	"Employee-Service/Application/Domain/Services"
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

// starts a real gRPC server in memory (no port is opened) and returns a client for it
func newGRPCClient(t *testing.T, creator *fakeCreator) pb.EmployeeServiceClient {
	t.Helper()
	adapter, err := NewGRPCAdapter(creator, newTestLogger(t))
	if err != nil {
		t.Fatal(err)
	}

	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer(grpc.UnaryInterceptor(adapter.RecoveryInterceptor))
	pb.RegisterEmployeeServiceServer(server, adapter)
	go server.Serve(listener)
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///bufconn",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return pb.NewEmployeeServiceClient(conn)
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func validGRPCRequest() *pb.CreateEmployeeRequest {
	return &pb.CreateEmployeeRequest{
		Name:        "Nguyen Van A",
		ImageUrl:    "https://cdn.example.com/a.png",
		Role:        pb.Role_ROLE_STAFF,
		Email:       "a@example.com",
		PhoneNumber: "0912345678",
		Address:     "12 Nguyen Hue",
	}
}

func TestGRPCCreateEmployee_Success(t *testing.T) {
	creator := &fakeCreator{}
	got, err := newGRPCClient(t, creator).CreateEmployee(testContext(t), validGRPCRequest())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := DomainObjects.Employee{
		Name:        "Nguyen Van A",
		ImageURL:    "https://cdn.example.com/a.png",
		Role:        DomainObjects.Staff,
		Email:       "a@example.com",
		PhoneNumber: "0912345678",
		Address:     "12 Nguyen Hue",
	}
	if *creator.received != want {
		t.Errorf("port received %+v, want %+v", *creator.received, want)
	}

	if got.GetId() != 7 {
		t.Errorf("id = %d, want 7", got.GetId())
	}
	if got.GetName() != want.Name || got.GetImageUrl() != want.ImageURL || got.GetRole() != pb.Role_ROLE_STAFF ||
		got.GetEmail() != want.Email || got.GetPhoneNumber() != want.PhoneNumber || got.GetAddress() != want.Address {
		t.Errorf("response does not match the created employee: %v", got)
	}
	if !got.GetCreatedAt().AsTime().Equal(fixedTime) || !got.GetUpdatedAt().AsTime().Equal(fixedTime) {
		t.Errorf("created_at = %v, updated_at = %v, want %v", got.GetCreatedAt().AsTime(), got.GetUpdatedAt().AsTime(), fixedTime)
	}
}

// a missing or unknown role must never silently become Admin or Staff
func TestGRPCCreateEmployee_RoleMapping(t *testing.T) {
	cases := map[string]struct {
		role pb.Role
		want DomainObjects.Roles
	}{
		"admin":          {pb.Role_ROLE_ADMIN, DomainObjects.Admin},
		"staff":          {pb.Role_ROLE_STAFF, DomainObjects.Staff},
		"not provided":   {pb.Role_ROLE_UNSPECIFIED, ""},
		"unknown number": {pb.Role(99), ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			creator := &fakeCreator{}
			req := validGRPCRequest()
			req.Role = c.role
			if _, err := newGRPCClient(t, creator).CreateEmployee(testContext(t), req); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if creator.received.Role != c.want {
				t.Errorf("role = %q, want %q", creator.received.Role, c.want)
			}
		})
	}
}

func TestGRPCCreateEmployee_ServiceErrors(t *testing.T) {
	cases := map[string]struct {
		creator  *fakeCreator
		wantCode codes.Code
	}{
		"validation error": {&fakeCreator{err: &Services.ValidationError{Field: "Email", Mess: "Employee email already existed"}}, codes.InvalidArgument},
		"known error":      {&fakeCreator{err: Services.ErrSomethingWentWrong}, codes.Internal},
		"unknown error":    {&fakeCreator{err: errors.New("secret database detail")}, codes.Internal},
		"panic":            {&fakeCreator{panicValue: "secret panic detail"}, codes.Internal},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := newGRPCClient(t, c.creator).CreateEmployee(testContext(t), validGRPCRequest())
			if status.Code(err) != c.wantCode {
				t.Errorf("code = %v, want %v (error: %v)", status.Code(err), c.wantCode, err)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Errorf("technical detail leaked to the client: %v", err)
			}
		})
	}
}
