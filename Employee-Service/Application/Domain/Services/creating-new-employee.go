package Services

import (
	OutputAdapters "Employee-Service/Adapters/Out"
	DomainObjects "Employee-Service/Application/Domain/Domain-Objects"
	OutputForts "Employee-Service/Application/Ports/Out"
	MyLogger "Employee-Service/helpers/Logger"
	"context"
	"errors"
	"log"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// implement ForCreatingNewEmployee (input port for creating a new employee)
type CreatingEmployeeService struct {
	forCRUDEmployee OutputForts.ForCRUDEmployee
	logger          MyLogger.LoggerI
}

func NewCreatingEmployeeService(forCRUDEmployee OutputForts.ForCRUDEmployee, logger MyLogger.LoggerI) (*CreatingEmployeeService, error) {
	if forCRUDEmployee == nil {
		log.Panicf("ForCRUDEmployee is not provided")
	}
	if logger == nil {
		log.Panicf("Logger is not provided")
	}

	return &CreatingEmployeeService{
		forCRUDEmployee: forCRUDEmployee,
		logger:          logger,
	}, nil
}

var vnMobileRe = regexp.MustCompile(`^(\+84|0)(3|5|7|8|9)\d{8}$`)

func isValidPhone(s string) bool {
	return vnMobileRe.MatchString(s)
}

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func isValidEmail(s string) bool {
	return emailRe.MatchString(s)
}

// image is optional, but when provided it must be an absolute http(s) link
func isValidImageURL(s string) bool {
	u, err := url.ParseRequestURI(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (s *CreatingEmployeeService) newEmployeeValidation(ctx context.Context, employee DomainObjects.Employee) error {
	if employee.Password=="" || employee.Password!=employee.ConfirmPassword{
		return &ValidationError{Field: "Password", Mess: "Invalid password"}
	}

	if employee.Name == "" {
		return &ValidationError{Field: "Name", Mess: "Employee name is not provided"}
	}

	if employee.ImageURL != "" && !isValidImageURL(employee.ImageURL) {
		return &ValidationError{Field: "Image", Mess: "Employee image must be a http(s) link"}
	}

	if !employee.Role.IsValid() {
		return &ValidationError{Field: "Role", Mess: "Employee role must be Admin or Staff"}
	}

	if employee.Email == "" {
		return &ValidationError{Field: "Email", Mess: "Employee email is not provided"}
	}

	if utf8.RuneCountInString(employee.Name) > 100 {
		return &ValidationError{Field: "Name", Mess: "Employee name cannot exceed 100 characters."}

	}
	
	
	if utf8.RuneCountInString(employee.Email) > 255 {
		return &ValidationError{Field: "Email", Mess: "Employee email cannot exceed 255 characters."}
	}
	
	if !isValidEmail(employee.Email) {
		return &ValidationError{Field: "Email", Mess: "Employee email is not valid"}
	}
	isEmailAlreadyExist, err := s.forCRUDEmployee.IsThereAnyExistingEmployeeWithEmail(ctx, employee.Email)
	if err != nil {
		if errors.Is(err, OutputAdapters.ErrSomethingWentWrong) {
			return ErrSomethingWentWrong
		}
		log.Panicf("unknown error: %v", err)
	}
	if isEmailAlreadyExist {
		return &ValidationError{Field: "Email", Mess: "Employee email already existed"}
	}

	if !isValidPhone(employee.PhoneNumber) {
		return &ValidationError{Field: "Phone Number", Mess: "Employee phone number is not valid"}
	}

	if employee.Address == "" {
		return &ValidationError{Field: "Address", Mess: "Employee address is not provided"}
	}

	return nil
}

func (s *CreatingEmployeeService) CreateEmployee(ctx context.Context, employee DomainObjects.Employee) (DomainObjects.Employee, error) {
	employee.Name = strings.TrimSpace(employee.Name)
	employee.ImageURL = strings.TrimSpace(employee.ImageURL)
	employee.Email = strings.ToLower(strings.TrimSpace(employee.Email))
	employee.PhoneNumber = strings.TrimSpace(employee.PhoneNumber)
	employee.Address = strings.TrimSpace(employee.Address)

	//Validate employee information
	if err := s.newEmployeeValidation(ctx, employee); err != nil {
		return DomainObjects.Employee{}, err
	}

	created, err := s.forCRUDEmployee.CreateEmployee(ctx, employee)
	if err != nil {
		if errors.Is(err, OutputAdapters.ErrEmailAlreadyExisted) {
			//another request created the same email between the check above and the insert
			return DomainObjects.Employee{}, &ValidationError{Field: "Email", Mess: "Employee email already existed"}
		}
		if errors.Is(err, OutputAdapters.ErrSomethingWentWrong) {
			return DomainObjects.Employee{}, ErrSomethingWentWrong
		}
		log.Panicf("unknown error: %v", err)
	}

	return created, nil
}
