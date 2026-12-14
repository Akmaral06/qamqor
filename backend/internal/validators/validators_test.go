package validators

import (
	"net/http"
	"testing"
)

type registerPayload struct {
	Email    string `validate:"required,email"`
	Password string `validate:"required,min=8"`
	FullName string `validate:"required"`
	Role     string `validate:"required,oneof=client lawyer admin"`
}

func TestBind_ValidPayloadReturnsNil(t *testing.T) {
	err := Bind(registerPayload{
		Email:    "client@qamqor.test",
		Password: "Client12345!",
		FullName: "Test Client",
		Role:     "client",
	})
	if err != nil {
		t.Fatalf("expected a valid payload to pass, got %+v", err)
	}
}

func TestBind_MissingRequiredFieldsReportedPerField(t *testing.T) {
	err := Bind(registerPayload{})
	if err == nil {
		t.Fatalf("expected an empty payload to fail validation")
	}
	if err.Status != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d", err.Status)
	}
	if err.Code != "validation_error" {
		t.Errorf("expected code 'validation_error', got %q", err.Code)
	}
	for _, field := range []string{"email", "password", "full_name", "role"} {
		if _, ok := err.Fields[field]; !ok {
			t.Errorf("expected a field error for %q, got fields: %+v", field, err.Fields)
		}
	}
}

func TestBind_InvalidEmailFormat(t *testing.T) {
	err := Bind(registerPayload{
		Email:    "not-an-email",
		Password: "Client12345!",
		FullName: "Test Client",
		Role:     "client",
	})
	if err == nil {
		t.Fatalf("expected an invalid email to fail validation")
	}
	if msg, ok := err.Fields["email"]; !ok || msg != "must be a valid email address" {
		t.Errorf("expected a friendly email error message, got %+v", err.Fields)
	}
}

func TestBind_PasswordBelowMinLength(t *testing.T) {
	err := Bind(registerPayload{
		Email:    "client@qamqor.test",
		Password: "short",
		FullName: "Test Client",
		Role:     "client",
	})
	if err == nil {
		t.Fatalf("expected a too-short password to fail validation")
	}
	if _, ok := err.Fields["password"]; !ok {
		t.Errorf("expected a field error for password, got %+v", err.Fields)
	}
}

func TestBind_RoleMustBeOneOfAllowedValues(t *testing.T) {
	err := Bind(registerPayload{
		Email:    "client@qamqor.test",
		Password: "Client12345!",
		FullName: "Test Client",
		Role:     "superadmin",
	})
	if err == nil {
		t.Fatalf("expected an out-of-enum role to fail validation")
	}
	if msg, ok := err.Fields["role"]; !ok || msg == "" {
		t.Errorf("expected a field error for role, got %+v", err.Fields)
	}
}

func TestToSnakeCase(t *testing.T) {
	cases := map[string]string{
		"Email":    "email",
		"FullName": "full_name",
		"ID":       "i_d",
	}
	for in, want := range cases {
		if got := toSnakeCase(in); got != want {
			t.Errorf("toSnakeCase(%q) = %q, want %q", in, got, want)
		}
	}
}
