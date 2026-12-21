//ff:func feature=tangdown type=codegen control=iteration dimension=1
//ff:what TestNormalizeInterval — tests normalizeInterval for word-form durations, clock schedules, garbage, and non-positive input
package gen

import (
	"strings"
	"testing"
	"time"
)

func TestNormalizeInterval(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    time.Duration
		wantErr string
	}{
		{"seconds word form", "30seconds", 30 * time.Second, ""},
		{"minutes word form", "5minutes", 5 * time.Minute, ""},
		{"hours word form", "2hours", 2 * time.Hour, ""},
		{"already valid go duration", "1h30m", 90 * time.Minute, ""},
		{"time of day", "7:00", 0, `unsupported interval "7:00"`},
		{"invalid duration string", "not-a-duration", 0, "time-of-day schedules are not supported by gen"},
		{"zero", "0s", 0, `interval "0s" must be positive`},
		{"negative", "-1h", 0, "must be positive"},
	}
	for _, tt := range tests {
		got, err := normalizeInterval(tt.in)
		if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
			t.Errorf("%s: normalizeInterval(%q) err = %v, want %q", tt.name, tt.in, err, tt.wantErr)
		}
		if (tt.wantErr == "" && err != nil) || got != tt.want {
			t.Errorf("%s: normalizeInterval(%q) = %v, %v; want %v", tt.name, tt.in, got, err, tt.want)
		}
	}
}
