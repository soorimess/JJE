package errors

import (
	"fmt"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  *AppError
		want string
	}{
		{"message only", &AppError{Code: 400, Message: "bad"}, "bad"},
		{"with wrapped", &AppError{Code: 500, Message: "fail", Err: fmt.Errorf("db down")}, "fail: db down"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewErrors(t *testing.T) {
	if e := NewNotFound("user", "123"); e.Code != 404 {
		t.Errorf("NewNotFound code = %d, want 404", e.Code)
	}
	if e := NewBadRequest("bad"); e.Code != 400 {
		t.Errorf("NewBadRequest code = %d, want 400", e.Code)
	}
	if e := NewUnauthorized("no"); e.Code != 401 {
		t.Errorf("NewUnauthorized code = %d, want 401", e.Code)
	}
	if e := NewConflict("dup"); e.Code != 409 {
		t.Errorf("NewConflict code = %d, want 409", e.Code)
	}
	if e := NewInternal("fail", fmt.Errorf("x")); e.Code != 500 {
		t.Errorf("NewInternal code = %d, want 500", e.Code)
	}
}

func TestToGRPCError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode codes.Code
	}{
		{"nil", nil, codes.OK},
		{"bad request", NewBadRequest("bad"), codes.InvalidArgument},
		{"not found", NewNotFound("x", "1"), codes.NotFound},
		{"unauthorized", NewUnauthorized("no"), codes.Unauthenticated},
		{"conflict", NewConflict("dup"), codes.AlreadyExists},
		{"internal", NewInternal("fail", nil), codes.Internal},
		{"generic error", fmt.Errorf("something"), codes.Internal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grpcErr := ToGRPCError(tt.err)
			if tt.err == nil {
				if grpcErr != nil {
					t.Errorf("expected nil, got %v", grpcErr)
				}
				return
			}
			st, _ := status.FromError(grpcErr)
			if st.Code() != tt.wantCode {
				t.Errorf("code = %v, want %v", st.Code(), tt.wantCode)
			}
		})
	}
}
