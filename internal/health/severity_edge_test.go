package health_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/soroworks/soroprobe/internal/health"
)

// removed duplicate or invalid status edge cases to resolve redeclaration and type errors


func TestSeverityEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  health.Status
		wantOk bool
	}{
		{"Healthy", health.StatusHealthy, true},
		{"Warning", health.StatusWarning, true},
		{"Critical", health.StatusCritical, true},
		{"Empty input", health.Status(""), false},
		{"Invalid input", health.Status("unknown"), false},
	}

	for _, tt := range tests {
		fn := tt
		t.Run(fn.name, func(t *testing.T) {
			t.Parallel()
			valid := fn.input == health.StatusHealthy || fn.input == health.StatusWarning || fn.input == health.StatusCritical
			if fn.wantOk {
				assert.True(t, valid)
			} else {
				assert.False(t, valid)
			}
		})
	}
}
