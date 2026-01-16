package validation

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

var (
	ErrInvalidFullName = errors.New("invalid full name")
	ErrInvalidPhone    = errors.New("invalid phone number")
	ErrInvalidPassport = errors.New("invalid passport")
)

// ValidationError represents a single field validation error
type ValidationError struct {
	Field   string
	Message string
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

// Error implements the error interface
func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return ""
	}
	var messages []string
	for _, err := range v {
		messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(messages, "; ")
}

// ValidateOwner validates owner data
func ValidateOwner(owner *domain.Owner) error {
	var errs ValidationErrors

	// Validate FullName (required)
	if strings.TrimSpace(owner.FullName) == "" {
		errs = append(errs, ValidationError{
			Field:   "full_name",
			Message: "повне ім'я обов'язкове",
		})
	}

	// Validate Phone (optional, but if present must be valid)
	if owner.Phone != "" {
		phoneRegex := regexp.MustCompile(`^\+380\d{9}$`)
		if !phoneRegex.MatchString(owner.Phone) {
			errs = append(errs, ValidationError{
				Field:   "phone",
				Message: "телефон повинен бути у форматі +380XXXXXXXXX",
			})
		}
	}

	// Validate Passport (optional, but if present must be valid)
	if owner.Passport != "" {
		// Ukrainian passport format: AA123456 or ААБ123456
		passportRegex := regexp.MustCompile(`^[А-ЯІЇҐЄA-Z]{2,3}\d{6}$`)
		if !passportRegex.MatchString(owner.Passport) {
			errs = append(errs, ValidationError{
				Field:   "passport",
				Message: "паспорт повинен бути у форматі AA123456",
			})
		}
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

// ValidateImportedFile validates imported file metadata
func ValidateImportedFile(file *domain.ImportedFileRaw) error {
	var errs ValidationErrors

	if strings.TrimSpace(file.Filename) == "" {
		errs = append(errs, ValidationError{
			Field:   "filename",
			Message: "назва файлу обов'язкова",
		})
	}

	if file.Checksum == "" {
		errs = append(errs, ValidationError{
			Field:   "checksum",
			Message: "checksum обов'язковий",
		})
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}
