package simulator

import "testing"

func TestScenarioValidation(t *testing.T) {
	negative := -1
	positive := 1
	for _, tt := range []struct {
		name     string
		scenario Scenario
		invalid  bool
	}{
		{"manual", Scenario{Name: "manual", Amount: "10.01"}, false},
		{"negative delay", Scenario{Name: "bad", Amount: "10.01", PayAfter: &negative}, true},
		{"two timings", Scenario{Name: "bad", Amount: "10.01", PayAfter: &positive, PayBeforeExpiry: &positive}, true},
		{"invalid mode", Scenario{Name: "bad", Amount: "10.01", RefundMode: "WAITING"}, true},
		{"invalid zero", Scenario{Name: "bad", Amount: "0.00"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.scenario.Normalize()
			if (err != nil) != tt.invalid {
				t.Errorf("Normalize(%+v)=%v, want invalid=%v", tt.scenario, err, tt.invalid)
			}
		})
	}
}

func TestWebhookPolicy(t *testing.T) {
	p := WebhookPolicy{Hosts: []string{"gateway"}}
	for _, raw := range []string{"http://gateway/hooks", "https://evil/hooks", "https://gateway@evil/hooks", "https://gateway/hooks#fragment"} {
		if err := p.ValidateURL(raw); err == nil {
			t.Errorf("ValidateURL(%q)=nil, want error", raw)
		}
	}
	if err := p.ValidateURL("https://gateway/hooks"); err != nil {
		t.Errorf("ValidateURL(allowed)=%v", err)
	}
}
