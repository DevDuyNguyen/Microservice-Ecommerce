package OutputAdapters

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"
)

//The command message format exposed by Notification Service for sending email notification
type Email struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

//implement ForCRUDCustomerAccount (port For CRUD cusomer account)
type CustomerDAO struct {
	dbMgr *DatabaseManager
	logger MyLogger.LoggerI
}

func NewCustomerDAO(dbMgr *DatabaseManager, logger MyLogger.LoggerI) (*CustomerDAO, error){
	if dbMgr==nil{
		return nil, errors.New("DatabaseManager is not provided")
	}
	if logger==nil{
		return nil, errors.New("Logger is not provided")
	}

	return &CustomerDAO{
		dbMgr: dbMgr,
		logger: logger,
	}, nil
}

func (dao *CustomerDAO) IsThereAnyExistingCustomerAccountWithEmail(email string) (bool, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()",
		})
	}

	
	row:= conn.QueryRow(`
	SELECT ID FROM Customer WHERE Email=$1
	`, email)

	var id int

	err:=row.Scan(&id)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return false, nil
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
			return false, ErrSomethingWentWrong
		}
	}

	return true, nil
}

func (dao *CustomerDAO) CreateNewUnactivatedCustomerAccount(customer_acc DomainObjects.Customer, verification_token OutputForts.Token) (error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.CreateNewUnactivatedCustomerAccount()",
		})
	}
	
	email_verification:=Email{
		From: os.Getenv("COMPANY_EMAIL"),
		To: customer_acc.Email,
		Subject: "Account Activation",
		Body: fmt.Sprintf("Account email:%s, verification token:%s", customer_acc.Email, verification_token.PlainTextToken),
	}
	email_notification_command_message, err:=json.Marshal(email_verification)
	if err!=nil{
		dao.logger.PrintError("Cannot convert go struct to text json", map[string]string{
			"location":"CustomerDAO",
		})
		return ErrSomethingWentWrong
	}

	tx, err := conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", map[string]string{
			"location":"CustomerDAO",
		})
		return ErrSomethingWentWrong
	}
	defer tx.Rollback()


	_,err=tx.Exec(`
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
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return ErrSomethingWentWrong
	}

	_,err=tx.Exec(`
	INSERT INTO VerificationToken(Token, Customer_email, Expires_at)
	VALUES ($1,$2,$3)
	`, 
	verification_token.HashedToken, 
	customer_acc.Email, 
	verification_token.ExpiresAt)
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return ErrSomethingWentWrong
	}

	_,err=tx.Exec(`
	INSERT INTO RelayMessage(Message)
	VALUES ($1)
	`,email_notification_command_message)
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return ErrSomethingWentWrong
	}

	tx.Commit()

	return nil
}

func (dao *CustomerDAO) IsAccountWithEmailUnActivated(email string) (bool, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.IsAccountWithEmailUnActivated()",
		})
	}

	
	row:= conn.QueryRow(`
	SELECT Status FROM Customer WHERE Email=$1
	`, email)

	var status string

	err:=row.Scan(&status)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return false, ErrNoMatchingRecord
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
			return false, ErrSomethingWentWrong
		}
	} else{
		return status==string(DomainObjects.UnActivated), nil
	}
}

func (dao *CustomerDAO) GetValidVerificationTokenByAccountEmail(email string) (string, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.GetValidVerificationTokenByAccountEmail()",
		})
	}

	
	row:= conn.QueryRow(`
	SELECT Token, Expires_at FROM VerificationToken WHERE Customer_email=$1
	`, email)

	var token string
	var expires_at time.Time

	err:=row.Scan(&token, &expires_at)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return "", ErrNoMatchingRecord
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
			return "", ErrSomethingWentWrong
		}
	} else{
		if time.Now().After(expires_at) || time.Now().Equal(expires_at){
			return "",ErrVerificationTokenExpired
		} else{
			return token, nil
		}
	}
}