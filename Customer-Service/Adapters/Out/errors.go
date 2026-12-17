package OutputAdapters

import (
	"errors"
)

var ErrCanNotConnectToDB = errors.New("Can't connect to the database")
var ErrDatabaseConnectionIsNotProvided= errors.New("Database connection is not provided")



