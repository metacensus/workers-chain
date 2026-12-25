package vault

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

var errBodyRead = errors.New("connection reset")

// failingBody fails every read, as a body cut off mid-response does.
type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, errBodyRead }
func (failingBody) Close() error             { return nil }

func TestCheckError(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        io.ReadCloser
		wantErr     error
		wantMessage string
	}{
		{
			name:   "ok passes",
			status: http.StatusOK,
			body:   io.NopCloser(strings.NewReader("")),
		},
		{
			name:    "not found is ErrNotFound",
			status:  http.StatusNotFound,
			body:    io.NopCloser(strings.NewReader("")),
			wantErr: ErrNotFound,
		},
		{
			name:        "other status carries Vault's message",
			status:      http.StatusInternalServerError,
			body:        io.NopCloser(strings.NewReader("sealed")),
			wantMessage: "sealed",
		},
		{
			name:    "unreadable body returns the read error",
			status:  http.StatusInternalServerError,
			body:    failingBody{},
			wantErr: errBodyRead,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := (&vaultClient{}).checkError(&http.Response{StatusCode: tt.status, Body: tt.body})

			if tt.wantErr == nil && tt.wantMessage == "" {
				if err != nil {
					t.Fatalf("checkError() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("checkError() = nil, want an error")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("checkError() = %v, want %v", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantMessage) {
				t.Errorf("checkError() = %q, want it to contain %q", err, tt.wantMessage)
			}
		})
	}
}
