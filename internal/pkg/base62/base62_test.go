package base62

import (
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		id       int64
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{61, "z"},
		{62, "10"},
	}

	for _, tt := range tests {
		got := Encode(tt.id)
		if got != tt.expected {
			t.Errorf("Encode(%d): expected %s, got %s", tt.id, tt.expected, got)
		}
	}
}
