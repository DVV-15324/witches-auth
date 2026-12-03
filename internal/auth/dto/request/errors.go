package request

import (
	"errors"
)

var (
	ErrorPasswordNotValid = errors.New("password must be at least 2 characters and less than 20 characters")
	ErrorEmailNotValid    = errors.New("invalid email")
	ErrorNameNotValid     = errors.New("name must be at least 2 characters and less than 20 characters")

	ErrorEmailIsNotEmpty    = errors.New("email must not be empty")
	ErrorPasswordIsNotEmpty = errors.New("password must not be empty")
	ErrorNameIsNotEmpty     = errors.New("name must not be empty")
)
