package service

import "errors"

var (
	// ErrInvalidURL - вызывающий код вернет 400 Bad Request.
	ErrInvalidURL = errors.New("invalid URL format")

	// ErrLinkNotFound - вызывающий код вернет 404 Not Found.
	ErrLinkNotFound = errors.New("link not found")

	//ErrCarNotFound - вызывающий код вернет
	ErrCarNotFound = errors.New("car not found")

	//ErrClientNotFound
	ErrClientNotFound = errors.New("client not found")

	//ErrRentNotFound
	ErrRentNotFound = errors.New("rent not found")>
)
