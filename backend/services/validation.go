package services

import (
	"net/mail"
	"regexp"
)

type ValidationService struct{}

func NewValidationService() *ValidationService {
	return &ValidationService{}
}

func (vs *ValidationService) ValidateEmail(email string) bool {
	emailRegex := `^[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`

	re := regexp.MustCompile(emailRegex)

	// First, check if the email matches the regex pattern
	if re.MatchString(email) {
		return true
	}

	// Use mail.ParseAddress for validation
	_, err := mail.ParseAddress(email)
	if err == nil {
		return true
	}
	return false
}
