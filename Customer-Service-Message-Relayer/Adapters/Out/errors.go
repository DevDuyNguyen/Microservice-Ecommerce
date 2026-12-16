package OutputAdapters

import "errors"

var ErrSomeThingWentWrong = errors.New("Something went wrong")
var ErrCanNotConnectToDB = errors.New("Can not connect to the database")