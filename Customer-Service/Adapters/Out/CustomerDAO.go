package OutputAdapters

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	"database/sql"
	"errors"
)

//implement ForCRUDCustomerAccount (port For CRUD cusomer account)
type CustomerDAO struct {
	dbMgr *DatabaseManager
}

func NewCustomerDAO(dbMgr *DatabaseManager) (*CustomerDAO, error){
	if dbMgr==nil{
		return nil, errors.New("DatabaseManager is not provided")
	}

	return &CustomerDAO{
		dbMgr: dbMgr,
	}, nil
}

func (dao *CustomerDAO) IsThereAnyExistingCustomerAccountWithEmail(email string) (bool, error){
	conn:=dao.dbMgr.GetDBConnection()
	
	row:= conn.QueryRow(`
	SELECT ID FROM Customer WHERE Email="$1"
	`, email)

	var id int

	err:=row.Scan(&id)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return false, ErrNoMatchingRecord
		} else{
			return false, err
		}
	}

	return true, nil
}

func (dao *CustomerDAO) CreateNewUnactivatedCustomerAccount(customer_acc DomainObjects.Customer) (error){
	conn:=dao.dbMgr.GetDBConnection()
	_,err:=conn.Exec(`
	INSERT INTO Customer (Name, Email, PhoneNumber, Password, Status, PhysicalAddress)
	VALUES ($1,$2,$3,$4,$5,$6)
	`, 
	customer_acc.Name, 
	customer_acc.Email, 
	customer_acc.PhoneNumber, 
	customer_acc.Password, 
	DomainObjects.UnActivated, 
	customer_acc.PhysicalAddress)

	if err!=nil{
		return err
	}
	return nil
}