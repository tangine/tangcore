//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestInternalFuncName — tests internalFuncName for underscore-fallback and document-name-plus-seed suffix branches
package gen

import "testing"

func TestInternalFuncName(t *testing.T) {
	tests := []struct {
		name    string
		kind    string
		subject string
		seed    string
		idx     int
		want    string
	}{
		{"empty document name and seed fall back to kind+idx", "check", "", "", 3, "check3"},
		{"punctuation-only names fall back to kind+idx", "check", "?", "!!!", 1, "check1"},
		{"document name alone", "on", "cafe", "", 0, "onCafe0"},
		{"seed alone", "check", "", "order received", 2, "checkOrderReceived2"},
		{"document name then seed", "on", "order desk", "sensor.press", 4, "onOrderDeskSensorpress4"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := internalFuncName(tt.kind, tt.subject, tt.seed, tt.idx)
			if got != tt.want {
				t.Errorf("internalFuncName(%q, %q, %q, %d) = %q, want %q", tt.kind, tt.subject, tt.seed, tt.idx, got, tt.want)
			}
		})
	}
}
