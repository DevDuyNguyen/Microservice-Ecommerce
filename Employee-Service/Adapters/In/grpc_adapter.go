package InputAdapters

import (
	pb "Employee-Service/Adapters/In/EmployeeGRPC"
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	"Employee-Service/Application/Domain/Services"
	InputForts "Employee-Service/Application/Ports/In"
	MyLogger "Employee-Service/helpers/Logger"
	"context"
	"errors"
	"fmt"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPCAdapter struct{
	pb.UnimplementedEmployeeServiceServer
	forCreatingNewEmployee InputForts.ForCreatingNewEmployee
	logger MyLogger.LoggerI	
}

func NewGRPCAdapter(forCreatingNewEmployee InputForts.ForCreatingNewEmployee,logger MyLogger.LoggerI)(*GRPCAdapter,error){
	if(forCreatingNewEmployee == nil){
		log.Panic("ForCreatingNewEmployee is not provided")
	}
	if logger == nil {
		log.Panic("logger is not provided")
	}
	return &GRPCAdapter{
		forCreatingNewEmployee: forCreatingNewEmployee,
		logger: logger,
	},nil
}

func (a *GRPCAdapter) RecoveryInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			a.logger.PrintError(fmt.Sprint(r), map[string]string{"location": "GRPCAdapter " + info.FullMethod})
			err = status.Error(codes.Internal, "Something went wrong, please try again later")
		}
	}()
	return handler(ctx, req)
}

func (a *GRPCAdapter) CreateEmployee(ctx context.Context,req *pb.CreateEmployeeRequest)(*pb.CreateEmployeeResponse,error){
	employee := DomainObjects.Employee{
		Name:        req.GetName(),
		ImageURL:    req.GetImageUrl(),
		Role:        toDomainRole(req.GetRole()),
		Email:       req.GetEmail(),
		PhoneNumber: req.GetPhoneNumber(),
		Address:     req.GetAddress(),
	}

	created, err := a.forCreatingNewEmployee.CreateEmployee(ctx,employee)

		if err != nil {
		return nil, a.toGRPCError(err)
	}

	// 4. domain -> protobuf
	return &pb.CreateEmployeeResponse{
		Id:          created.ID,
		Name:        created.Name,
		ImageUrl:    created.ImageURL,
		Role:        toPBRole(created.Role),
		Email:       created.Email,
		PhoneNumber: created.PhoneNumber,
		Address:     created.Address,
		CreatedAt:   timestamppb.New(created.CreatedAt),
		UpdatedAt:   timestamppb.New(created.UpdatedAt),
	}, nil
}

func (a *GRPCAdapter) toGRPCError(err error) error {
	var validationErr *Services.ValidationError
	if errors.As(err, &validationErr) {
		return status.Error(codes.InvalidArgument, validationErr.Error())
	}
	if !errors.Is(err, Services.ErrSomethingWentWrong) {
		a.logger.PrintError(err.Error(), map[string]string{"location": "GRPCAdapter.CreateEmployee()"})
	}
	return status.Error(codes.Internal, "Something went wrong, please try again later")
}

// ROLE_UNSPECIFIED (and any unknown number) becomes "", so Role.IsValid() rejects it
func toDomainRole(r pb.Role) DomainObjects.Roles {
	switch r {
	case pb.Role_ROLE_ADMIN:
		return DomainObjects.Admin
	case pb.Role_ROLE_STAFF:
		return DomainObjects.Staff
	default:
		return ""
	}
}

func toPBRole(r DomainObjects.Roles) pb.Role {
	switch r {
	case DomainObjects.Admin:
		return pb.Role_ROLE_ADMIN
	case DomainObjects.Staff:
		return pb.Role_ROLE_STAFF
	default:
		return pb.Role_ROLE_UNSPECIFIED
	}
}