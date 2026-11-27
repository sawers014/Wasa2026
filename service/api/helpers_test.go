package api

import "testing"

func TestValidUsername(t *testing.T) {
	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{"minimum length", "abc", true},
		{"maximum length", "abcdefghijklmnop", true},
		{"letters digits underscore dash", "Maria_01-x", true},
		{"too short", "ab", false},
		{"too long", "abcdefghijklmnopq", false},
		{"space", "Maria Rossi", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validUsername(tt.value); got != tt.valid {
				t.Errorf("validUsername(%q) = %v, want %v", tt.value, got, tt.valid)
			}
		})
	}
}

func TestValidText(t *testing.T) {
	if !validText("ciao", 1, 4) {
		t.Error("expected a 4-character text to be valid")
	}
	if validText("ciao!", 1, 4) {
		t.Error("expected a 5-character text to be invalid")
	}
	// The limit is in characters, not bytes.
	if !validText("è", 1, 1) {
		t.Error("expected a single multi-byte character to be valid")
	}
}

func TestValidFileName(t *testing.T) {
	if !validFileName("report.pdf") {
		t.Error("expected a normal file name to be valid")
	}
	if validFileName("report\n.pdf") {
		t.Error("expected a file name with a newline to be invalid")
	}
	if validFileName("") {
		t.Error("expected an empty file name to be invalid")
	}
}
