package parser

import (
	"strings"
	"testing"
)

func TestEqualAssertionWithFortyCharValues(t *testing.T) {
	hash := "0123456789abcdef0123456789abcdef01234567"
	forty := strings.Repeat("g", 40) // a 40-char value that is not a hash, e.g. a commit message
	longer := hash + "0"

	eq := new(NodeEqual)
	ne := new(NodeNotEqual)

	tests := []struct {
		name         string
		lvalue       string
		rvalue       string
		wantEqual    bool
		wantNotEqual bool
	}{
		{"full hash", hash, hash, true, false},
		{"abbreviated hash", hash, "0123456", true, false},
		{"different abbreviated hash", hash, "fedcba9", false, true},
		{"40 char text is not a prefix match", forty, "g", false, true},
		{"40 char text equal to itself", forty, forty, true, false},
		{"rvalue longer than lvalue must not panic", hash, longer, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := eq.Assertion(tt.lvalue, tt.rvalue); got != tt.wantEqual {
				t.Errorf("NodeEqual.Assertion(%q, %q) = %v, want %v", tt.lvalue, tt.rvalue, got, tt.wantEqual)
			}
			if got := ne.Assertion(tt.lvalue, tt.rvalue); got != tt.wantNotEqual {
				t.Errorf("NodeNotEqual.Assertion(%q, %q) = %v, want %v", tt.lvalue, tt.rvalue, got, tt.wantNotEqual)
			}
		})
	}
}
