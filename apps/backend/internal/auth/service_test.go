package auth

import "testing"

func TestNormalizeIPPrefersCleanIPv4(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "localhost ipv6 with port", input: "[::1]:55274", want: "127.0.0.1"},
		{name: "localhost ipv6", input: "::1", want: "127.0.0.1"},
		{name: "ipv4 with port", input: "192.168.1.40:55274", want: "192.168.1.40"},
		{name: "forwarded list", input: " 10.0.0.2, 192.168.1.40 ", want: "10.0.0.2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeIP(tt.input); got != tt.want {
				t.Fatalf("NormalizeIP(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
