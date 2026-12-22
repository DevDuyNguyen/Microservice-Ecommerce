package InputAdapters

import "errors"

var ErrContentTypeIsNotJSON = errors.New("Content-Type is not application/json")
var ErrIdentityIsNoPropagated= errors.New("User identity is not propagated")
var ErrSomethingWentWrong = errors.New("Something went wrong")