package pixspec

import (
	"os"
	"testing"
)

func TestValidatorValidateCobCreate(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi/bacen/pix-2.10.0.yaml")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	validator, err := NewValidator(spec)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "valid", body: `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`},
		{name: "valid cpf debtor", body: `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"},"devedor":{"cpf":"12345678901","nome":"Teste"}}`},
		{name: "valid cnpj debtor", body: `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"},"devedor":{"cnpj":"12345678000199","nome":"Teste"}}`},
		{name: "missing chave", body: `{"calendario":{},"valor":{"original":"10.00"}}`, wantErr: true},
		{name: "invalid amount", body: `{"calendario":{},"chave":"key","valor":{"original":"10"}}`, wantErr: true},
		{name: "invalid debtor", body: `{"calendario":{},"chave":"key","valor":{"original":"10.00"},"devedor":{"cpf":"123","nome":"Teste"}}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validator.ValidateCobCreate([]byte(tt.body))
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Errorf("ValidateCobCreate(%q) error = %v, want error presence = %t", tt.body, err, tt.wantErr)
			}
		})
	}
}

func TestNewValidatorRejectsInvalidDocument(t *testing.T) {
	_, err := NewValidator([]byte("openapi: invalid"))
	if err == nil {
		t.Errorf("NewValidator() error = %v, want OpenAPI validation error", err)
	}
}

func TestValidatorValidateCobRevise(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi/bacen/pix-2.10.0.yaml")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	validator, err := NewValidator(spec)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "amount", body: `{"valor":{"original":"20.00"}}`},
		{name: "removal", body: `{"status":"REMOVIDA_PELO_USUARIO_RECEBEDOR"}`},
		{name: "location id only", body: `{"loc":{"id":42}}`},
		{name: "wrong location type", body: `{"loc":{"id":42,"tipoCob":"cobv"}}`, wantErr: true},
		{name: "invalid amount", body: `{"valor":{"original":"20"}}`, wantErr: true},
		{name: "invalid status", body: `{"status":"ATIVA"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validator.ValidateCobRevise([]byte(tt.body))
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Errorf("ValidateCobRevise(%q) error = %v, want error presence = %t", tt.body, err, tt.wantErr)
			}
		})
	}
}

func TestValidatorValidateCobGenerate(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi/bacen/pix-2.10.0.yaml")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	validator, err := NewValidator(spec)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	tests := []struct {
		name    string
		body    string
		wantErr bool
	}{
		{name: "valid", body: `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`},
		{name: "missing key", body: `{"calendario":{},"valor":{"original":"10.00"}}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validator.ValidateCobGenerate([]byte(tt.body))
			if gotErr := err != nil; gotErr != tt.wantErr {
				t.Errorf("ValidateCobGenerate(%q) error = %v, want error presence = %t", tt.body, err, tt.wantErr)
			}
		})
	}
}
