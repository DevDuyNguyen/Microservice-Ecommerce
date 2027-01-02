package Services

import (
	InputPorts "employee-service-bootstrapper/Application/Ports/In"
	OutputPorts "employee-service-bootstrapper/Application/Ports/Out"
	MyLogger "employee-service-bootstrapper/helpers/Logger"
	"errors"
	"log"
)

// implement interface ForManagingBootstrapAdmin (input port)
type ManageBootstrapAdminService struct {
	logger                         MyLogger.LoggerI
	forCRUDBootstrapAdmin          OutputPorts.ForCRUDBootstrapAdmin
	forHashingAndComparingPassword OutputPorts.ForHasingAndComparingPassword
}

var _ InputPorts.ForManagingBootstrapAdmin = (*ManageBootstrapAdminService)(nil)

func NewManageBootstrapAdminService(
	logger MyLogger.LoggerI,
	forCRUDBootstrapAdmin OutputPorts.ForCRUDBootstrapAdmin,
	forHashingAndComparingPassword OutputPorts.ForHasingAndComparingPassword,
) *ManageBootstrapAdminService {
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	if forCRUDBootstrapAdmin == nil {
		log.Panicf("ForCRUDBootstrapAdmin is not provided")
	}
	if forHashingAndComparingPassword == nil {
		log.Panicf("ForHasingAndComparingPassword is not provided")
	}
	return &ManageBootstrapAdminService{
		logger:                         logger,
		forCRUDBootstrapAdmin:          forCRUDBootstrapAdmin,
		forHashingAndComparingPassword: forHashingAndComparingPassword,
	}
}

// CreateBootStrapAdmin creates the bootstrap admin, unless one already exists in any state (R2).
func (s *ManageBootstrapAdminService) CreateBootStrapAdmin(name string, password string) error {
	exists, err := s.forCRUDBootstrapAdmin.IsThereAnyBootStrap()
	if err != nil {
		if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			s.logger.PrintError(err.Error(),nil)
			return InputPorts.ErrSomethingWentWrongInInputPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}
	if exists {
		return InputPorts.ErrBootstrapAdminAlreadyExists
	}

	// bcrypt rejects more than 72 bytes, and PasswordHasherAdapter panics on that error.
	if len(password) > 72 {
		return InputPorts.ErrPasswordTooLong
	}

	hashedPassword, _ := s.forHashingAndComparingPassword.HashPassword(password)

	err=s.forCRUDBootstrapAdmin.CreateBootstrapAdmin(name, hashedPassword)
	if err!=nil{
		if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			s.logger.PrintError(err.Error(),nil)
			return InputPorts.ErrSomethingWentWrongInInputPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}
	return nil
}

// DeactivateBootstrapAdmin deactivates the named bootstrap admin (R4).
func (s *ManageBootstrapAdminService) DeactivateBootstrapAdmin(name string) error {
	err := s.forCRUDBootstrapAdmin.DeactivateBootstrapAdmin(name)
	if err != nil {
		if errors.Is(err, OutputPorts.ErrBootstrapAdminNotFound) {
			return err
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution) {
			s.logger.PrintError(err.Error(),nil)
			return InputPorts.ErrSomethingWentWrongInInputPortExecution
		} else {
			log.Panicf("Unknown error: %v", err)
		}
	}
	return nil
}

// ReactivateBootstrapAdmin reactivates the named bootstrap admin (R5).
func (s *ManageBootstrapAdminService) ReactivateBootstrapAdmin(name string) error {
	err := s.forCRUDBootstrapAdmin.ReactivateBootstrapAdmin(name)
	if err != nil {
		if errors.Is(err, OutputPorts.ErrBootstrapAdminNotFound) {
			return err
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution) {
			s.logger.PrintError(err.Error(),nil)
			return InputPorts.ErrSomethingWentWrongInInputPortExecution
		} else {
			log.Panicf("Unknown error: %v", err)
		}
	}
	return nil
}

// RemoveBootstrapAdmin permanently removes the named bootstrap admin (R6).
func (s *ManageBootstrapAdminService) RemoveBootstrapAdmin(name string) error {
	err := s.forCRUDBootstrapAdmin.RemoveBootstrapAdmin(name)
	if err != nil {
		if errors.Is(err, OutputPorts.ErrBootstrapAdminNotFound) {
			return err
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution) {
			s.logger.PrintError(err.Error(),nil)
			return InputPorts.ErrSomethingWentWrongInInputPortExecution
		} else {
			log.Panicf("Unknown error: %v", err)
		}
	}
	return nil
}
