package components

import (
	"testing"
	"time"
)

func TestMontrealYear(t *testing.T) {
	cases := []struct {
		name string
		at   time.Time
		want string
	}{
		{"new year UTC is still last year in Montreal", time.Date(2027, 1, 1, 1, 30, 0, 0, time.UTC), "2026"},
		{"midnight in Montreal", time.Date(2027, 1, 1, 5, 0, 0, 0, time.UTC), "2027"},
		{"summer offset", time.Date(2026, 7, 1, 3, 30, 0, 0, time.UTC), "2026"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := montrealYear(tc.at); got != tc.want {
				t.Errorf("montrealYear(%s) = %q, want %q", tc.at, got, tc.want)
			}
		})
	}
}
