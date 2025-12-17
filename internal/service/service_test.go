package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCalculateAge(t *testing.T) {
	// Create a mock user service
	userService := &userService{}

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Birthday already passed this year",
			dob:      time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1990,
		},
		{
			name:     "Birthday not yet passed this year",
			dob:      time.Date(1990, 12, 31, 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1991,
		},
		{
			name:     "Birthday is today",
			dob:      time.Date(1990, time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.UTC),
			expected: time.Now().Year() - 1990,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := userService.CalculateAge(tt.dob)
			assert.Equal(t, tt.expected, actual)
		})
	}
}
