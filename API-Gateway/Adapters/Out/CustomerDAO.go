package OutputAdapters

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"database/sql"
	"errors"
	"log"
	"time"
)

//implement interface ForCRUDCustomerAccount (output port)

type CustomerDAO struct{
	logger MyLogger.LoggerI
	dbMgr *DatabaseManager
}

func NewCustomerDAO(dbMgr *DatabaseManager, logger MyLogger.LoggerI) (*CustomerDAO, error){
	if dbMgr==nil{
		log.Panicf("DatabaseManager is not provided")
	}
	if logger==nil{
		log.Panicf("Logger is not provided")
	}

	return &CustomerDAO{
		dbMgr: dbMgr,
		logger: logger,
	}, nil
}

func (dao *CustomerDAO) InsertNewCustomerAccount(id int64, status DomainObjects.Statuses, last_password_update time.Time) error{
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.CreateNewUnactivatedCustomerAccount()",
		})
	}

	_,err:=conn.Exec(`
	INSERT INTO Customer (ID, Status, LastPasswordUpdate)
	VALUES ($1,$2,$3)
	`, 
	id, status, time.Now())
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}
func (dao *CustomerDAO) UpdateCustomerStatus(id int64, status DomainObjects.Statuses) error{
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.CreateNewUnactivatedCustomerAccount()",
		})
	}

	_,err:=conn.Exec(`
	UPDATE Customer SET Status=$1 WHERE ID=$2
	`, 
	status, id)
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}
func (dao *CustomerDAO) UpdateCustomerLastPasswordChange(id int64, last_password_update time.Time) error{
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.CreateNewUnactivatedCustomerAccount()",
		})
	}

	_,err:=conn.Exec(`
	UPDATE Customer SET LastPasswordUpdate=$1 WHERE ID=$2
	`, 
	last_password_update, id)
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}

func (dao *CustomerDAO) GetCustomerByID(id int64) (DomainObjects.Customer, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	row:= conn.QueryRow("SELECT ID, Status, LastPasswordUpdate FROM Customer WHERE id=$1", id)
	customer_info:=DomainObjects.Customer{}
	err:=row.Scan(&customer_info.ID, &customer_info.Status, &customer_info.LastPasswordUpdate)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return DomainObjects.Customer{}, OutputPorts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.GetCustomerDetailByEmail()"})
			return DomainObjects.Customer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
	}
	return customer_info, nil
}