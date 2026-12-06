package money

import "testing"

func TestParse(t *testing.T) {
	for _, value := range []string{"0.00", "0.01", "9999999999.99", "10.23"} {
		got, err := Parse(value)
		if err != nil || Format(got) != value {
			t.Errorf("Parse(%q)=(%d,%v), roundtrip=%q", value, got, err, Format(got))
		}
	}
	for _, value := range []string{"-1.00", "1.001", "1e2", " 1.00", "1.00x", "10000000000.00", "1,00", ".00", ""} {
		if got, err := Parse(value); err == nil {
			t.Errorf("Parse(%q)=%d, want error", value, got)
		}
	}
}
