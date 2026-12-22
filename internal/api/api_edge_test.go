package api_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/soroworks/soroprobe/internal/api"
)




func TestListenAndServeEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		addr    string
		wantErr bool
	}{
		{"Empty address", "", false},
		{"Invalid port", "127.0.0.1:999999", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := api.New(api.Options{Addr: tt.addr}).ListenAndServe(ctx)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
func TestListenAndServeEdgeCasesAPI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		addr    string
		wantErr bool
	}{
		{
			name:    "invalid port format",
			addr:    "invalid-address-string",
			wantErr: true,
		},
		{
			name:    "empty address",
			addr:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			err := api.New(api.Options{Addr: tt.addr}).ListenAndServe(ctx)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
