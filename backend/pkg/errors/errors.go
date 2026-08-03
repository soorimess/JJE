package errors

import (
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewNotFound(entity, id string) *AppError {
	return &AppError{Code: 404, Message: fmt.Sprintf("%s with id %s not found", entity, id)}
}

func NewBadRequest(msg string) *AppError {
	return &AppError{Code: 400, Message: msg}
}

func NewInternal(msg string, err error) *AppError {
	return &AppError{Code: 500, Message: msg, Err: err}
}

func NewUnauthorized(msg string) *AppError {
	return &AppError{Code: 401, Message: msg}
}

func NewConflict(msg string) *AppError {
	return &AppError{Code: 409, Message: msg}
}

func ToGRPCError(err error) error {
	if err == nil {
		return nil
	}
	appErr, ok := err.(*AppError)
	if !ok {
		return status.Error(codes.Internal, err.Error())
	}
	switch appErr.Code {
	case 400:
		return status.Error(codes.InvalidArgument, appErr.Message)
	case 401:
		return status.Error(codes.Unauthenticated, appErr.Message)
	case 404:
		return status.Error(codes.NotFound, appErr.Message)
	case 409:
		return status.Error(codes.AlreadyExists, appErr.Message)
	default:
		return status.Error(codes.Internal, appErr.Message)
	}
}
