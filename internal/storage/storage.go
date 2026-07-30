package storage

// TODO: switch sqlite to postgres or mysql (psgr expected)

import (
	"errors"
)

var (
	ErrUrlNotFound = errors.New("url not found")
	ErrUrlExist    = errors.New("url already exists")
)
