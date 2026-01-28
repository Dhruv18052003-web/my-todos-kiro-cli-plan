package domain

import (
	"regexp"
	"strings"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return ErrPasswordTooShort
	}
	return nil
}

func ValidateTodoStatus(status string) bool {
	return status == string(StatusPending) ||
		status == string(StatusInProgress) ||
		status == string(StatusCompleted)
}

func ValidateTodoPriority(priority string) bool {
	return priority == string(PriorityLow) ||
		priority == string(PriorityMedium) ||
		priority == string(PriorityHigh)
}
