package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValidLuhn(t *testing.T) {
	tests := []struct {
		name   string
		number string
		want   bool
	}{
		{
			name:   "valid classic number",
			number: "79927398713",
			want:   true,
		},
		{
			name:   "valid card-like number",
			number: "49927398716",
			want:   true,
		},
		{
			name:   "invalid checksum",
			number: "79927398714",
			want:   false,
		},
		{
			name:   "empty string",
			number: "",
			want:   false,
		},
		{
			name:   "letters",
			number: "abc",
			want:   false,
		},
		{
			name:   "mixed letters and digits",
			number: "123abc",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidLuhn(tt.number)
			assert.Equal(t, tt.want, got)
		})
	}
}
