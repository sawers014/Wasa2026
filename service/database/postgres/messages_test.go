package postgres

import "testing"

func TestMessageStatus(t *testing.T) {
	tests := []struct {
		name       string
		recipients int64
		delivered  int64
		read       int64
		want       string
	}{
		{"no recipients", 0, 0, 0, "sent"},
		{"nobody received", 2, 0, 0, "sent"},
		{"some received", 2, 1, 0, "sent"},
		{"all received", 2, 2, 0, "delivered"},
		{"all read", 2, 2, 2, "read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := messageStatus(tt.recipients, tt.delivered, tt.read); got != tt.want {
				t.Errorf("messageStatus(%d, %d, %d) = %q, want %q",
					tt.recipients, tt.delivered, tt.read, got, tt.want)
			}
		})
	}
}

func TestDirectKeyIsOrderIndependent(t *testing.T) {
	if directKey("a", "b") != directKey("b", "a") {
		t.Error("directKey must not depend on the order of the users")
	}
	if directKey("a", "b") == directKey("a", "c") {
		t.Error("directKey must differ for different users")
	}
}
