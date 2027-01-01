package OutputAdapters

import (
	DomainObjects "employee-service-bootstrapper/Application/Domain/Domain-Objects"
	OutputPorts "employee-service-bootstrapper/Application/Ports/Out"
	MyLogger "employee-service-bootstrapper/helpers/Logger"
	"log"
)

// implement interface ForCRUDBootstrapAdmin (output port)
type BootstrapAdminDAO struct {
	dbMgr  *DatabaseManager
	logger MyLogger.LoggerI
}

var _ OutputPorts.ForCRUDBootstrapAdmin = (*BootstrapAdminDAO)(nil)

func NewBootstrapAdminDAO(dbMgr *DatabaseManager, logger MyLogger.LoggerI) *BootstrapAdminDAO {
	if dbMgr == nil {
		log.Panicf("DatabaseManager is not provided")
	}
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	return &BootstrapAdminDAO{dbMgr: dbMgr, logger: logger}
}

// IsThereAnyBootStrap reports whether a bootstrap admin exists, whatever its state (R2).
func (dao *BootstrapAdminDAO) IsThereAnyBootStrap() (bool, error) {
	conn := dao.dbMgr.GetDBConnection()
	if conn == nil {
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location": "BootstrapAdminDAO.IsThereAnyBootStrap()",
		})
	}

	var exists bool
	err := conn.QueryRow("SELECT EXISTS (SELECT 1 FROM bootstrap_admin)").Scan(&exists)
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.IsThereAnyBootStrap()",
		})
		return false, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}
	return exists, nil
}

// CreateBootstrapAdmin stores a new active bootstrap admin.
// It does not enforce R2: the caller must check IsThereAnyBootStrap first.
func (dao *BootstrapAdminDAO) CreateBootstrapAdmin(name string, hashed_pass string) error {
	conn := dao.dbMgr.GetDBConnection()
	if conn == nil {
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location": "BootstrapAdminDAO.CreateBootstrapAdmin()",
		})
	}

	_, err := conn.Exec(
		"INSERT INTO bootstrap_admin (name, password, state) VALUES ($1, $2, $3)",
		name, hashed_pass, DomainObjects.Active,
	)
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.CreateBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}
	return nil
}

// DeactivateBootstrapAdmin sets the named bootstrap admin to InActive without deleting it (R4).
func (dao *BootstrapAdminDAO) DeactivateBootstrapAdmin(name string) error {
	conn := dao.dbMgr.GetDBConnection()
	if conn == nil {
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location": "BootstrapAdminDAO.DeactivateBootstrapAdmin()",
		})
	}

	res, err := conn.Exec(
		"UPDATE bootstrap_admin SET state=$1 WHERE name=$2",
		DomainObjects.InActive, name,
	)
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.DeactivateBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	affected, err := res.RowsAffected()
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.DeactivateBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}
	if affected == 0 {
		dao.logger.PrintError(OutputPorts.ErrBootstrapAdminNotFound.Error(), map[string]string{
			"location": "BootstrapAdminDAO.DeactivateBootstrapAdmin()",
			"name":     name,
		})
		return OutputPorts.ErrBootstrapAdminNotFound
	}
	return nil
}

// ReactivateBootstrapAdmin sets the named bootstrap admin back to Active (R5).
func (dao *BootstrapAdminDAO) ReactivateBootstrapAdmin(name string) error {
	conn := dao.dbMgr.GetDBConnection()
	if conn == nil {
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location": "BootstrapAdminDAO.ReactivateBootstrapAdmin()",
		})
	}

	res, err := conn.Exec(
		"UPDATE bootstrap_admin SET state=$1 WHERE name=$2",
		DomainObjects.Active, name,
	)
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.ReactivateBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	affected, err := res.RowsAffected()
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.ReactivateBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}
	if affected == 0 {
		dao.logger.PrintError(OutputPorts.ErrBootstrapAdminNotFound.Error(), map[string]string{
			"location": "BootstrapAdminDAO.ReactivateBootstrapAdmin()",
			"name":     name,
		})
		return OutputPorts.ErrBootstrapAdminNotFound
	}
	return nil
}

// RemoveBootstrapAdmin permanently deletes the named bootstrap admin (R6).
func (dao *BootstrapAdminDAO) RemoveBootstrapAdmin(name string) error {
	conn := dao.dbMgr.GetDBConnection()
	if conn == nil {
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location": "BootstrapAdminDAO.RemoveBootstrapAdmin()",
		})
	}

	res, err := conn.Exec("DELETE FROM bootstrap_admin WHERE name=$1", name)
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.RemoveBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	affected, err := res.RowsAffected()
	if err != nil {
		dao.logger.PrintError(err.Error(), map[string]string{
			"location": "BootstrapAdminDAO.RemoveBootstrapAdmin()",
		})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}
	if affected == 0 {
		dao.logger.PrintError(OutputPorts.ErrBootstrapAdminNotFound.Error(), map[string]string{
			"location": "BootstrapAdminDAO.RemoveBootstrapAdmin()",
			"name":     name,
		})
		return OutputPorts.ErrBootstrapAdminNotFound
	}
	return nil
}
