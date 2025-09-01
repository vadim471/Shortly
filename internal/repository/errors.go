package repository

import "errors"

var (
	ErrLinkNotFound        = errors.New("link not found")
	ErrCodeAlreadyExists   = errors.New("short code already exists")
	ErrCarNotFound         = errors.New("car not found")
	ErrCarAlreadyExists    = errors.New("car already exists")
	ErrRentNotFound        = errors.New("rent not found")
	ErrClientNotFound      = errors.New("client not found")
	ErrClientAlreadyExists = errors.New("client already exists")
)
