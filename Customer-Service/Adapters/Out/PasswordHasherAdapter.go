package OutputAdapters

import (
	"golang.org/x/crypto/bcrypt"
)

//implement ForHasingAndComparingPassword (output port for hasing and comparing password)
type PasswordHasherAdapter struct{
	cost int
}

func NewPasswordHasherAdapter(cost int)(*PasswordHasherAdapter, error){
	return &PasswordHasherAdapter{
		cost: cost,
	}, nil
}

func (pha* PasswordHasherAdapter) HashPassword(pass string) (string, error){
	hashed_pass, err:=bcrypt.GenerateFromPassword([]byte(pass), pha.cost)
	if err!=nil{
		return "", err
	}

	return string(hashed_pass), nil
}

func (pha* PasswordHasherAdapter) Compare(hashed_pass string, plain_pass string) (bool, error){
	err:=bcrypt.CompareHashAndPassword([]byte(hashed_pass), []byte(plain_pass))
	if err!=nil{
		return false, err
	}

	return true, nil
}