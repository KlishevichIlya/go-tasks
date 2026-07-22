package model

import (
	"errors"
)

var (
	ErrTitleRequired = errors.New("title is required")
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExist  = errors.New("already exists")
)
