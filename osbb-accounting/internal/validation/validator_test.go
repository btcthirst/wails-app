package validation

import (
	"testing"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

func TestValidateOwner_ValidData(t *testing.T) {
	owner := &domain.Owner{
		FullName: "Іванов Іван Іванович",
		Phone:    "+380501234567",
		Passport: "АА123456",
	}

	err := ValidateOwner(owner)
	if err != nil {
		t.Errorf("Expected no error for valid owner, got: %v", err)
	}
}

func TestValidateOwner_EmptyFullName(t *testing.T) {
	owner := &domain.Owner{
		FullName: "",
		Phone:    "+380501234567",
	}

	err := ValidateOwner(owner)
	if err == nil {
		t.Error("Expected validation error for empty full name")
	}

	vErrs, ok := err.(ValidationErrors)
	if !ok {
		t.Errorf("Expected ValidationErrors type, got: %T", err)
	}

	if len(vErrs) != 1 {
		t.Errorf("Expected 1 validation error, got: %d", len(vErrs))
	}

	if vErrs[0].Field != "full_name" {
		t.Errorf("Expected field 'full_name', got: %s", vErrs[0].Field)
	}
}

func TestValidateOwner_InvalidPhone(t *testing.T) {
	owner := &domain.Owner{
		FullName: "Іванов Іван",
		Phone:    "123456", // Invalid format
	}

	err := ValidateOwner(owner)
	if err == nil {
		t.Error("Expected validation error for invalid phone")
	}

	vErrs, ok := err.(ValidationErrors)
	if !ok {
		t.Errorf("Expected ValidationErrors type, got: %T", err)
	}

	found := false
	for _, vErr := range vErrs {
		if vErr.Field == "phone" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected validation error for phone field")
	}
}

func TestValidateOwner_InvalidPassport(t *testing.T) {
	owner := &domain.Owner{
		FullName: "Іванов Іван",
		Passport: "123", // Invalid format
	}

	err := ValidateOwner(owner)
	if err == nil {
		t.Error("Expected validation error for invalid passport")
	}

	vErrs, ok := err.(ValidationErrors)
	if !ok {
		t.Errorf("Expected ValidationErrors type, got: %T", err)
	}

	found := false
	for _, vErr := range vErrs {
		if vErr.Field == "passport" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected validation error for passport field")
	}
}

func TestValidateOwner_MultipleErrors(t *testing.T) {
	owner := &domain.Owner{
		FullName: "",      // Invalid
		Phone:    "12345", // Invalid
	}

	err := ValidateOwner(owner)
	if err == nil {
		t.Error("Expected validation errors")
	}

	vErrs, ok := err.(ValidationErrors)
	if !ok {
		t.Errorf("Expected ValidationErrors type, got: %T", err)
	}

	if len(vErrs) != 2 {
		t.Errorf("Expected 2 validation errors, got: %d", len(vErrs))
	}
}

func TestValidationErrors_Error(t *testing.T) {
	errs := ValidationErrors{
		{Field: "field1", Message: "error1"},
		{Field: "field2", Message: "error2"},
	}

	errMsg := errs.Error()
	expected := "field1: error1; field2: error2"

	if errMsg != expected {
		t.Errorf("Expected error message '%s', got: '%s'", expected, errMsg)
	}
}

func TestValidateImportedFile_ValidData(t *testing.T) {
	file := &domain.ImportedFileRaw{
		Filename: "test.xlsx",
		Checksum: "abc123",
	}

	err := ValidateImportedFile(file)
	if err != nil {
		t.Errorf("Expected no error for valid file, got: %v", err)
	}
}

func TestValidateImportedFile_EmptyFilename(t *testing.T) {
	file := &domain.ImportedFileRaw{
		Filename: "",
		Checksum: "abc123",
	}

	err := ValidateImportedFile(file)
	if err == nil {
		t.Error("Expected validation error for empty filename")
	}
}

func TestValidateImportedFile_EmptyChecksum(t *testing.T) {
	file := &domain.ImportedFileRaw{
		Filename: "test.xlsx",
		Checksum: "",
	}

	err := ValidateImportedFile(file)
	if err == nil {
		t.Error("Expected validation error for empty checksum")
	}
}
