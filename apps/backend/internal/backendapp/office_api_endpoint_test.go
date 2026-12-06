package backendapp

import "testing"

func TestOfficeAPIBaseURLUsesLocalListener(t *testing.T) {
	tests := []struct {
		name  string
		binds []string
		want  string
	}{
		{"IPv4 only", []string{"127.0.0.1"}, "http://127.0.0.1:38429/api/v1"},
		{"IPv6 only", []string{"::1"}, "http://[::1]:38429/api/v1"},
		{"mixed listeners", []string{"192.0.2.1", "127.0.0.1"}, "http://127.0.0.1:38429/api/v1"},
		{"wildcard", []string{"0.0.0.0"}, "http://localhost:38429/api/v1"},
		{"no resolved bind", nil, "http://localhost:38429/api/v1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := officeAPIBaseURL(tt.binds, 38429); got != tt.want {
				t.Fatalf("officeAPIBaseURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
