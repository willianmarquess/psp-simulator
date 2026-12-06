package pixspec

import (
	"os"
	"testing"
)

func TestWithdrawalSchemaGroups(t *testing.T) {
	spec, err := os.ReadFile("../../api/openapi/bacen/pix-2.10.0.yaml")
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewValidator(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, withdrawal string
		invalid          bool
	}{
		{name: "cash", withdrawal: `{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}`},
		{name: "change", withdrawal: `{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}`},
		{name: "empty", withdrawal: `{}`, invalid: true},
		{name: "both", withdrawal: `{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"},"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}`, invalid: true},
		{name: "missing provider", withdrawal: `{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS"}}`, invalid: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := []byte(`{"calendario":{},"chave":"key","valor":{"original":"0.00","retirada":` + tt.withdrawal + `}}`)
			_, err := v.ValidateCobCreate(body)
			if (err != nil) != tt.invalid {
				t.Errorf("ValidateCobCreate(%s)=%v, want invalid=%v", body, err, tt.invalid)
			}
			_, err = v.ValidateCobRevise([]byte(`{"valor":{"retirada":` + tt.withdrawal + `}}`))
			if (err != nil) != tt.invalid {
				t.Errorf("ValidateCobRevise(%s)=%v, want invalid=%v", tt.withdrawal, err, tt.invalid)
			}
		})
	}
}
