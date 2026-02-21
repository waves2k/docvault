package service

import "errors"

var (
	ErrUserAlreadyExists  = errors.New("User with this email already exists.")
	ErrInvalidCredentials = errors.New("Invalid email or password.")
	ErrDocumentNotFound   = errors.New("Document not found.")
	ErrPermissionDenied   = errors.New("Permission denied.")
)
