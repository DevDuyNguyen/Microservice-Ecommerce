package OutputAdapters

import (
	"API-GateWay-v2/Adapters/Out/CustomerDB"
	DomainObjects "API-GateWay-v2/Application/Domain-Objects"
	MyLogger "API-GateWay-v2/Helpers/Logger"
	OutputPorts "API-GateWay-v2/Ports/Out"
	"context"
	"log"
	"time"
)

var _ OutputPorts.ForCRUDCustomerAccount = (*CustomerDAO)(nil)

const queryTimeout = 5*time.Second

type CustomerDAO struct{
	queries CustomerDB.Querier
	logger MyLogger.LoggerI
}

func (dao *CustomerDAO) InsertNewCustomerAccount(id int64, status DomainObjects.Statuses, last_password_update time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	err := dao.queries.InsertNewCustomerAccount(ctx, CustomerDB.InsertNewCustomerAccountParams{
		ID:                 id,
		Status:             string(status),
		LastPasswordUpdate: last_password_update,
	})
	return dao.toPortError(err, "CustomerDAO.InsertNewCustomerAccount()")
}

func NewCustomerDAO(dbMgr *DatabaseManager, logger MyLogger.LoggerI) (*CustomerDAO, error) {
	if dbMgr == nil {
		log.Panicf("DatabaseManager is not provided")
	}
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	conn := dbMgr.GetDBConnection()
	if conn == nil {
		return nil, ErrDatabaseConnectionIsNotProvided
	}
	return &CustomerDAO{queries: CustomerDB.New(conn), logger: logger}, nil
}

func (dao *CustomerDAO) UpdateCustomerStatus(id int64, status DomainObjects.Statuses) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	err := dao.queries.UpdateCustomerStatus(ctx, CustomerDB.UpdateCustomerStatusParams{
		ID:     id,
		Status: string(status),
	})
	return dao.toPortError(err, "CustomerDAO.UpdateCustomerStatus()")
}

func (dao *CustomerDAO) UpdateCustomerLastPassworddChange(id int64, last_password_update time.Time) error {
	ctx, cancel := context.WithTimeout(context.Background(), queryTimeout)
	defer cancel()

	err := dao.queries.UpdateCustomerLastPasswordChange(ctx, CustomerDB.UpdateCustomerLastPasswordChangeParams{
		ID:                 id,
		LastPasswordUpdate: last_password_update,
	})
	return dao.toPortError(err, "CustomerDAO.UpdateCustomerLastPassworddChange()")
}

func (dao *CustomerDAO) toPortError(err error, location string) error {
	if err == nil {        // 1. câu SQL chạy thành công → không có lỗi
		return nil
	}
	// 2. có lỗi → ghi nguyên nhân thật vào log
	dao.logger.PrintError(err.Error(), map[string]string{"location": location})
	// 3. trả về lỗi chung cho tầng service
	return OutputPorts.ErrSomethingWentWrongInOutPutPortExecution
}