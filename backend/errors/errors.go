package errors

import (
	"errors"
)

// Sentinel errors for authentication flow
var (
	ErrEmailRequired       = errors.New("email_required")
	ErrInvalidEmail        = errors.New("invalid_email")
	ErrTokenRequired       = errors.New("token_required")
	ErrInvalidToken        = errors.New("invalid_token")
	ErrTokenExpired        = errors.New("token_expired")
	ErrTokenAlreadyUsed    = errors.New("token_already_used")
	ErrFailedToSendEmail   = errors.New("failed_to_send_email")
	ErrFailedToSaveRecord  = errors.New("failed_to_save_record")
	ErrFailedToResend      = errors.New("failed_to_resend")
	ErrDatabaseConnection  = errors.New("database_connection_failed")
	ErrInternalServerError = errors.New("internal_server_error")
)

// ErrorMessage maps sentinel errors to user-friendly messages
var errorMessages = map[string]string{
	ErrEmailRequired.Error():       "Email is required",
	ErrInvalidEmail.Error():        "Invalid email address",
	ErrTokenRequired.Error():       "Token is required",
	ErrInvalidToken.Error():        "Invalid or expired token",
	ErrTokenExpired.Error():        "Token has expired",
	ErrTokenAlreadyUsed.Error():    "Token has already been used",
	ErrFailedToSendEmail.Error():   "Failed to send verification email",
	ErrFailedToSaveRecord.Error():  "Failed to save verification record",
	ErrFailedToResend.Error():      "Failed to resend verification email",
	ErrDatabaseConnection.Error():  "Database connection error",
	ErrInternalServerError.Error(): "An unexpected error occurred",
}

// GetMessage returns a user-friendly message for the error.
// If the error is not a known sentinel error, it returns a generic message.
func GetMessage(err error) string {
	if err == nil {
		return ""
	}

	if msg, exists := errorMessages[err.Error()]; exists {
		return msg
	}

	// Default to generic message for unknown errors (don't leak internal info)
	return "An unexpected error occurred"
}

// Is checks if err is the target sentinel error
func Is(err, target error) bool {
	return errors.Is(err, target)
}
