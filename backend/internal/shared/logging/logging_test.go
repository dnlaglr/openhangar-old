package logging

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home dir")
	}

	var buf bytes.Buffer
	logger := New(&buf).With("auth", "Bearer hng_abc123")
	logger.Info("using key sk-ant-api03-XYZ_789 in "+home+"/repo",
		"err", errors.New("push failed: ghp_0123••••••••••••••••••"),
		"pat", "github_pat_11ABC_def",
		"commit", "3f786850e387550fdab836ed7e6dc881de23001b",
	)

	out := buf.String()
	for _, leaked := range []string{"hng_abc123", "XYZ_789", "ghp_0123", "11ABC_def", home} {
		if strings.Contains(out, leaked) {
			t.Errorf("log leaks %q: %s", leaked, out)
		}
	}

	for _, kept := range []string{"Bearer ***", "sk-ant-***", "ghp_***", "github_pat_***", "~/repo", "3f786850e387550fdab836ed7e6dc881de23001b"} {
		if !strings.Contains(out, kept) {
			t.Errorf("log missing %q: %s", kept, out)
		}
	}
}
