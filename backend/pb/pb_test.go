package pb

import "testing"

func TestStartsServer(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{nil, true},
		{[]string{"serve"}, true},
		{[]string{"serve", "--http=0.0.0.0:8090"}, true},
		{[]string{"--dir", "data", "serve"}, true},
		{[]string{"superuser", "upsert", "a@b.co", "pass"}, false},
		{[]string{"--dir", "serve", "superuser", "upsert"}, false},
		{[]string{"--dir=data", "migrate", "up"}, false},
	}
	for _, tt := range tests {
		if got := startsServer(tt.args); got != tt.want {
			t.Errorf("startsServer(%v) = %v, want %v", tt.args, got, tt.want)
		}
	}
}
