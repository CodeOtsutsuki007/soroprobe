package api_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/soroworks/soroprobe/internal/api"
)

// removed duplicate TestListenAndServeEdgeCases


func TestListenAndServeEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		addr    string
		want    bool
	}{
		{"invalid port binding", "127.0.0.1:999999", true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := api.New(api.Options{Addr: tt.addr}).ListenAndServe(ctx)
			if tt.want {
				assert.Error(t, err)
			}
		})
	}
}
