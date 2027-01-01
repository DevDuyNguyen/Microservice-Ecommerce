package OutputAdapters

import (
	MyLogger "employee-service-bootstrapper/helpers/Logger"
	"log"

	"golang.org/x/crypto/bcrypt"
)

//implement ForHasingAndComparingPassword (output port for hasing and comparing password)
type PasswordHasherAdapter struct{
	cost int
	logger MyLogger.LoggerI
}

func NewPasswordHasherAdapter(cost int, logger MyLogger.LoggerI)(*PasswordHasherAdapter, error){
	if logger==nil{
		panic("Logger is not provided")
	}
	if cost<4{
		panic("The minimum acceptable cost is 4")
	}

	return &PasswordHasherAdapter{
		cost: cost,
		logger: logger,
	}, nil
}

func (pha* PasswordHasherAdapter) HashPassword(pass string) (string, error){
	hashed_pass, err:=bcrypt.GenerateFromPassword([]byte(pass), pha.cost)
	if err!=nil{
		// pha.logger.PrintError(err.Error(), map[string]string{"location":"PasswordHasherAdapter.HashPassword()"})
		// return "", ErrSomethingWentWrong
		log.Panicf("Unknown error: %v", err)
	}

	return string(hashed_pass), nil
}

func (pha* PasswordHasherAdapter) Compare(hashed_pass string, plain_pass string) (bool, error){
	err:=bcrypt.CompareHashAndPassword([]byte(hashed_pass), []byte(plain_pass))
	if err!=nil{
		return false, nil
	}

	return true, nil
}