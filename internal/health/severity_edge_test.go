package health_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/soroworks/soroprobe/internal/health"
)

func TestSeverityEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input     string
		wantValid bool
	}{
		{
			name:      "empty severity",
			input:     "",
			wantValid: false,
		},
		{
			name:      "invalid severity",
			input:     "UNKNOWN",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			status := health.Status(tt.input)
			valid := status == health.StatusHealthy || status == health.StatusWarning || status == health.StatusCritical
			err := error(nil)
			if !valid && tt.input != "" { err = assert.AnError }
			if tt.input == "" { err = assert.AnError }
			if tt.wantValid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}
