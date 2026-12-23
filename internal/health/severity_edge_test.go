package health_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/soroworks/soroprobe/internal/health"
)

func TestStatusSeverityEdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		status health.Status
		want   int
	}{
		{name: "empty status is the unknown fallback", status: health.Status(""), want: 6},
		{name: "unrecognized status is the unknown fallback", status: health.Status("bogus"), want: 6},
		{name: "status is case sensitive", status: health.Status("Healthy"), want: 6},
		{name: "lowest severity", status: health.StatusHealthy, want: 0},
		{name: "highest known severity", status: health.StatusMissing, want: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.status.Severity())
		})
	}
}
