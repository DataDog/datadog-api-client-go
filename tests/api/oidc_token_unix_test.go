//go:build unix

package api

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	oidctoken "github.com/DataDog/datadog-api-client-go/v2/auth/oidc/token"
)

func TestOIDCTokenReadFileRefusesFIFOWithoutBlocking(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := oidctoken.ReadFile(path)
		result <- err
	}()
	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Fatalf("ReadFile(FIFO) error = %v, want a not-a-regular-file error", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("ReadFile blocked opening a FIFO")
	}
}
