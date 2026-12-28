package InputForts

type ForResettingCustomerAccountPassword interface {
	CreatePasswordResetTokenAndEmailNotification(cust_email string) error
}