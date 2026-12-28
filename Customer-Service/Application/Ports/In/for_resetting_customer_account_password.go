package InputForts

type ForResettingCustomerAccountPassword interface {
	CreatePasswordResetTokenAndEmailNotification(cust_email string) error
	ResetCustomerPassword(cust_id int64, new_pass string, confirmed_pass string, pass_reset_token string) error
}