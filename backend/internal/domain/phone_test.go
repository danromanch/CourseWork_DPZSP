package domain

import "testing"

func TestValidPhone(t *testing.T) {
	for p, want := range map[string]bool{
		"": true, "0501234567": true, "+380501234567": true, "+38 (050) 123-45-67": true,
		"+380 50 123 45 67": true, "050 123 45 67": true, "21": false, "abc": false, "+3805012345": false, "12345678901": false,
	} {
		if got := ValidPhone(p); got != want {
			t.Errorf("ValidPhone(%q)=%v, want %v", p, got, want)
		}
	}
}
