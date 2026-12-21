package InputAdapters

import "errors"

var ErrContentTypeIsNotJSON = errors.New("Content-Type is not application/json")
var ErrSomethingWentWrong = errors.New("Something went wrong")