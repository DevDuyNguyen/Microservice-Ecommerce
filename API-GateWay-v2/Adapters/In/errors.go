package InputAdapters

import "errors"

var ErrContentTypeIsNotJSON = errors.New("Content-Type is not application/json")
var ErrSomethingWentWrong = errors.New("Something went wrong")
var ErrNotLoggedIn = errors.New("you are not logged in")
var ErrInvalidJSON = errors.New("Request body is not valid JSON")
var ErrNoPermission = errors.New("You do not have permission to do this")