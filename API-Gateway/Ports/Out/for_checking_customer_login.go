package OutputPorts

type ForCheckingCustomerLogin interface {
	IsCustomerLoginInformationValid(email string, password string) (bool, error)
}