package OutputAdapters

import "errors"

var ErrCanNotConnectToDB = errors.New("Can't connect to the database")
var ErrNoMatchingRecord= errors.New("Can't find any matching record in the database")
var ErrCircuitBreakerIsOpened= errors.New("Circuit breaker is opened, wait for reset time out please")
var ErrDatabaseConnectionIsNotProvided= errors.New("Database connection is not provided")
var ErrSomethingWentWrong= errors.New("Something went wrong")