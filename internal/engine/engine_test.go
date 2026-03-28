package engine

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/anishbista/platctl/internal/config"
)

type stubInstaller struct{}

func (stubInstaller) Install(context.Context, config.ResolvedApp) error   { return nil }
func (stubInstaller) Uninstall(context.Context, config.ResolvedApp) error { return nil }

func TestInstallPrintsPerAppSuccessLines(t *testing.T) {
	eng := &Engine{
		helmInstaller:     stubInstaller{},
		manifestInstaller: stubInstaller{},
	}

	output := captureStdout(t, func() {
		if err := eng.Install(context.Background(), []config.ResolvedApp{
			{ID: "argocd", Method: "helm"},
			{ID: "cert-manager", Method: "helm"},
		}); err != nil {
			t.Fatalf("Install() error = %v", err)
		}
	})

	if !strings.Contains(output, "✓ argocd\n") {
		t.Fatalf("Install() output = %q, want argocd success line", output)
	}
	if !strings.Contains(output, "✓ cert-manager\n") {
		t.Fatalf("Install() output = %q, want cert-manager success line", output)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	defer func() {
		os.Stdout = oldStdout
	}()

	os.Stdout = w
	fn()
	_ = w.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, r); err != nil {
		t.Fatalf("io.Copy() error = %v", err)
	}
	_ = r.Close()
	return buf.String()
}
