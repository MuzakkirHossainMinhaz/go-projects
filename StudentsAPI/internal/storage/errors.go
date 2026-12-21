package storage

import "errors"

var (
	ErrDuplicateEmail  = errors.New("student email already exists")
	ErrStudentNotFound = errors.New("student not found")
)
