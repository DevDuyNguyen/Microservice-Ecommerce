package InputForts

type ForCustomerLogin interface {
	CheckLogin(email string, password string) (bool, error)
}