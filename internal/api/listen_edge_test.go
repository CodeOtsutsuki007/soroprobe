package api

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestListenAndServeRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		opts Options
	}{
		{name: "invalid listen address", opts: Options{Addr: "not-an-address"}},
		{name: "port out of range", opts: Options{Addr: "127.0.0.1:70000"}},
		{name: "TLS certificate without key", opts: Options{Addr: "127.0.0.1:0", TLSCert: "cert.pem"}},
		{name: "TLS key without certificate", opts: Options{Addr: "127.0.0.1:0", TLSKey: "key.pem"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Error(t, New(tt.opts).ListenAndServe(context.Background()))
		})
	}
}
