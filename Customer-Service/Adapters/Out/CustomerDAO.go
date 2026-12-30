package OutputAdapters

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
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

// type RelayEventMessage struct{
// 	Message string
// 	EventType string
// }

//implement interface ForCRUDCustomerAccount (output port For CRUD cusomer account)
type CustomerDAO struct {
	dbMgr *DatabaseManager
	logger MyLogger.LoggerI
}

var _ OutputForts.ForCRUDCustomerAccount= (*CustomerDAO)(nil)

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
			return false, OutputForts.ErrSomethingWentWrongInOutputPortExecution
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
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	tx, err := conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", map[string]string{
			"location":"CustomerDAO",
		})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	defer tx.Rollback()


	row:=tx.QueryRow(`
	INSERT INTO Customer (Name, Email, PhoneNumber, Password, Status, PhysicalAddress)
	VALUES ($1,$2,$3,$4,$5,$6) RETURNING ID
	`, 
	customer_acc.Name, 
	customer_acc.Email, 
	customer_acc.PhoneNumber, 
	customer_acc.Password, 
	DomainObjects.UnActivated, 
	customer_acc.PhysicalAddress)
	
	//get customer id
	err=row.Scan(&customer_acc.ID)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	customer_acc.Status=DomainObjects.UnActivated
	customer_account_payload,err:= json.Marshal(customer_acc)
	if err!=nil{
		dao.logger.PrintError("Cannot convert go struct to text json", map[string]string{
			"location":"CustomerDAO",
		})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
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
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err=tx.Exec(`
	INSERT INTO RelayEventMessage(Message, EventType)
	VALUES ($1,$2)
	`,email_notification_command_message, os.Getenv("VERIFICATION_EMAIL_NOTIFICATION_COMMAND_TYPE"))
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err=tx.Exec(`
	INSERT INTO RelayEventMessage(Message, EventType)
	VALUES ($1,$2)
	`,customer_account_payload, os.Getenv("CREATE_NEW_CUSTOMER_ACCOUNT_EVENT_TYPE"))
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	err=tx.Commit()
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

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
			return false, OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
			return false, OutputForts.ErrSomethingWentWrongInOutputPortExecution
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
			return "", OutputForts.ErrAccountDoesNotHaveVerificationToken
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
			return "", OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	} else{
		if time.Now().After(expires_at) || time.Now().Equal(expires_at){
			return "", OutputForts.ErrVerificationTokenExpired
		} else{
			return token, nil
		}
	}
}

func (dao *CustomerDAO) ActivateCustomerAccountByEmail(email string) error{
	customer_info, err:=dao.GetCustomerDetailByEmail(email)
	if err!=nil{
		if 
		errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return err
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.ActivateCustomerAccountByEmail()",
		})
	}	

	tx, err := conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", map[string]string{
			"location":"CustomerDAO",
		})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	defer tx.Rollback()

	res,err:=tx.Exec("UPDATE Customer SET Status=$1 WHERE Email=$2", DomainObjects.Active, email)
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.ActivateCustomerAccountByEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	rows_affected, err:=res.RowsAffected()
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.ActivateCustomerAccountByEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	if rows_affected==0{
		return OutputForts.ErrNoMatchingCustomerAccount
	} else if rows_affected!=1{
		dao.logger.PrintError(errors.New("Each email can only links to one account at any time, here we found more than 1").Error(), map[string]string{"Location":"CustomerDAO.RemoveVerificationTokenByCustomerAccountEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	res1,err:=tx.Exec("DELETE FROM VerificationToken WHERE Customer_email=$1", email)
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.RemoveVerificationTokenByCustomerAccountEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	rows_affected1, err:=res1.RowsAffected()
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.RemoveVerificationTokenByCustomerAccountEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	if rows_affected1==0{
		return OutputForts.ErrAccountDoesNotHaveVerificationToken
	} else if rows_affected1!=1{
		dao.logger.PrintError(errors.New("Each customer account should only have at most 1 verification token at any time, here we found more than 1").Error(), map[string]string{"Location":"CustomerDAO.RemoveVerificationTokenByCustomerAccountEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err=tx.Exec(`
	INSERT INTO RelayEventMessage(Message, EventType)
	VALUES ($1,$2)
	`,fmt.Sprintf(`{"id":%d, "state":"%s"}`, customer_info.ID, DomainObjects.Active), os.Getenv("CUSTOMER_STATUS_UPDATE_EVENT_TYPE"))
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	err=tx.Commit()
	if err!=nil{
		dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsThereAnyExistingCustomerAccountWithEmail()"})
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}

func (dao *CustomerDAO) GetCustomerDetailByEmail(email string) (DomainObjects.Customer,error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.ActivateCustomerAccountByEmail()",
		})
	}

	row:= conn.QueryRow("SELECT ID, Name, Email, PhoneNumber, Status, PhysicalAddress FROM Customer WHERE Email=$1", email)
	customer_info:=DomainObjects.Customer{}
	err:=row.Scan(&customer_info.ID, &customer_info.Name, &customer_info.Email, &customer_info.PhoneNumber, &customer_info.Status, &customer_info.PhysicalAddress)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return DomainObjects.Customer{}, OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.GetCustomerDetailByEmail()"})
			return DomainObjects.Customer{}, OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	}

	return customer_info, nil
}

func (dao *CustomerDAO) GetCustomerPasswordByEmail(email string) (string, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.GetCustomerPasswordByEmail()",
		})
	}

	row:= conn.QueryRow("SELECT Password FROM Customer WHERE Email=$1", email)
	var hashed_password string
	err:=row.Scan(&hashed_password)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return "", OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.GetCustomerDetailByEmail()"})
			return "", OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	}

	return hashed_password, nil
}

func (dao *CustomerDAO) IsCustomerActive(email string) (bool, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), map[string]string{
			"location":"CustomerDAO.IsCustomerActive()",
		})
	}

	
	row:= conn.QueryRow(`
	SELECT Status FROM Customer WHERE Email=$1
	`, email)

	var status string

	err:=row.Scan(&status)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return false, OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.IsCustomerActive()"})
			return false, OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	} else{
		return status==string(DomainObjects.Active), nil
	}
}

func (dao *CustomerDAO) GetCustomerDetailByID(id int64) (DomainObjects.Customer, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	row:= conn.QueryRow("SELECT ID, Name, Email, PhoneNumber, Status, PhysicalAddress FROM Customer WHERE id=$1", id)
	customer_info:=DomainObjects.Customer{}
	err:=row.Scan(&customer_info.ID, &customer_info.Name, &customer_info.Email, &customer_info.PhoneNumber, &customer_info.Status, &customer_info.PhysicalAddress)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return DomainObjects.Customer{}, OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), map[string]string{"Location":"CustomerDAO.GetCustomerDetailByEmail()"})
			return DomainObjects.Customer{}, OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	}
	return customer_info, nil
}

func (dao *CustomerDAO) UpdateNameAndAddress(id int64, name string, addr string) (error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	tx, err:=conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	defer tx.Rollback()

	if name!=""{
		_,err=tx.Exec(`UPDATE Customer SET Name=$1 WHERE ID=$2`, name, id)
		if err!=nil{
			dao.logger.PrintError(err.Error(), nil)
			return OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	}
	if addr!=""{
		_,err=tx.Exec(`UPDATE Customer SET PhysicalAddress=$1 WHERE ID=$2`, addr, id)
		if err!=nil{
			dao.logger.PrintError(err.Error(), nil)
			return OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	}

	err=tx.Commit()
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}

func (dao *CustomerDAO) UpdateCustomerPassword(id int64, new_pass string) (error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	tx, err:=conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	defer tx.Rollback()

	_,err=tx.Exec(`UPDATE Customer SET Password=$1 WHERE ID=$2`, new_pass, id)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	message:=struct{
		ID int64 `json:"id"`
		Password string `json:"password"`
		UpdateTime time.Time `json:"update_time"`
	}{
		ID: id,
		Password: new_pass,
		UpdateTime: time.Now(),
	}
	text_message, err:=json.Marshal(message)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err=tx.Exec(
		`INSERT INTO RelayEventMessage (Message, EventType)
		VALUES ($1, $2)`,
		text_message,
		os.Getenv("CUSTOMER_PASSWORD_UPDATE_EVENT_TYPE"),
	)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	err=tx.Commit()
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}

func (dao *CustomerDAO) GetHashedCustomerPasswordByID(id int64) (string, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	row:= conn.QueryRow("SELECT Password FROM Customer WHERE ID=$1", id)
	var hashed_password string
	err:=row.Scan(&hashed_password)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return "", OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), nil)
			return "", OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	}

	return hashed_password, nil
}
func (dao *CustomerDAO) CreatePasswordResetToken(cust_id int64,  cust_email string, token OutputForts.Token) error {
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	tx, err:=conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	defer tx.Rollback()

	_,err= tx.Exec("DELETE FROM PasswordResetToken WHERE Customer_id=$1", cust_id)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err= tx.Exec(
		`INSERT INTO PasswordResetToken (Token, Customer_id, Expires_at)
		VALUES ($1,$2,$3)`,
		token.HashedToken,
		cust_id,
		token.ExpiresAt,
	)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	email,err:=json.Marshal(Email{
		From: os.Getenv("COMPANY_EMAIL"),
		To: cust_email,
		Subject: "Password Reset",
		Body: token.PlainTextToken,
	})
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err= tx.Exec(
		`INSERT INTO RelayEventMessage (Message, EventType)
		VALUES ($1, $2)`, 
		string(email),
		os.Getenv("PASSWORD_RESET_EMAIL_NOTIFICATION_COMMAND_TYPE"),
	)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	tx.Commit()

	return nil
}

func (dao *CustomerDAO) GetValidPasswordResetTokenByAccountID(id int64) (string, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), nil)
	}

	
	row:= conn.QueryRow(`
	SELECT Token, Expires_at FROM PasswordResetToken WHERE Customer_id=$1
	`, id)

	var token string
	var expires_at time.Time

	err:=row.Scan(&token, &expires_at)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return "", OutputForts.ErrAccountHasNoPasswordResetToken
		} else{
			dao.logger.PrintError(err.Error(), nil)
			return "", OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	} else{
		if time.Now().After(expires_at) || time.Now().Equal(expires_at){
			return "", OutputForts.ErrTokenExpired
		} else{
			return token, nil
		}
	}
}

func (dao *CustomerDAO) ResetCustomerPassword(cust_id int64, hashed_pass string) error{
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(),nil)
	}

	tx, err:=conn.Begin()
	if err!=nil{
		dao.logger.PrintError("Cannot begin a transaction", nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}
	defer tx.Rollback()

	_,err= tx.Exec("DELETE FROM PasswordResetToken WHERE Customer_id=$1", cust_id)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err= tx.Exec(
	`UPDATE Customer SET Password=$1 WHERE ID=$2`,
	hashed_pass,
	cust_id,
	)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	message:=struct{
		ID int64 `json:"id"`
		Password string `json:"password"`
		UpdateTime time.Time `json:"update_time"`
	}{
		ID: cust_id,
		Password: hashed_pass,
		UpdateTime: time.Now(),
	}
	text_message, err:=json.Marshal(message)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	_,err=tx.Exec(
		`INSERT INTO RelayEventMessage (Message, EventType)
		VALUES ($1, $2)`,
		text_message,
		os.Getenv("CUSTOMER_PASSWORD_UPDATE_EVENT_TYPE"),
	)
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	err=tx.Commit()
	if err!=nil{
		dao.logger.PrintError(err.Error(), nil)
		return OutputForts.ErrSomethingWentWrongInOutputPortExecution
	}

	return nil
}

func (dao *CustomerDAO) IsCustomerActiveById(cust_id int64) (bool, error){
	conn:=dao.dbMgr.GetDBConnection()
	if conn==nil{
		dao.logger.PrintFatal(ErrDatabaseConnectionIsNotProvided.Error(), nil)
	}

	row:= conn.QueryRow(`
	SELECT Status FROM Customer WHERE ID=$1
	`, cust_id)

	var status string

	err:=row.Scan(&status)
	if err!=nil{
		if errors.Is(err, sql.ErrNoRows){
			return false, OutputForts.ErrNoMatchingCustomerAccount
		} else{
			dao.logger.PrintError(err.Error(), nil)
			return false, OutputForts.ErrSomethingWentWrongInOutputPortExecution
		}
	} else{
		return status==string(DomainObjects.Active), nil
	}
}

// func (dao *CustomerDAO) GetCustomerIdByEmail(cust_email string) (int64, error){

// }