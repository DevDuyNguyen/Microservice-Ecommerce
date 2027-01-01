package OutputAdapters

import "errors"

var (
	ErrCanNotConnectToDB               = errors.New("cannot connect to database")
	ErrDatabaseConnectionIsNotProvided = errors.New("database connection is not provided")
)
