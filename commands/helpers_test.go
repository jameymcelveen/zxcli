package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jameymcelveen/zxcli"
	"github.com/jameymcelveen/zxcli/core"
)

// newApp builds an App on the real manifest with captured output and no
// user or project config.
func newApp(t *testing.T, stdin string) (*core.App, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	if os.Getenv("ZX_CONFIG") == "" {
		t.Setenv("ZX_CONFIG", filepath.Join(t.TempDir(), "zxcli.json"))
	}
	app, err := core.New(zxcli.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	app.Stdin = strings.NewReader(stdin)
	app.Stdout = &out
	app.Stderr = &errOut
	app.StdinTTY = stdin == ""
	app.Color = false
	return app, &out, &errOut
}

// run executes "zx <args>" and returns stdout, stderr and the error.
func run(t *testing.T, stdin string, args ...string) (string, string, error) {
	t.Helper()
	app, out, errOut := newApp(t, stdin)
	err := app.Dispatch(args)
	return out.String(), errOut.String(), err
}

// mustRun is run for commands that are expected to succeed. It returns
// stdout with surrounding whitespace trimmed.
func mustRun(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	out, _, err := run(t, stdin, args...)
	if err != nil {
		t.Fatalf("zx %s: %v", strings.Join(args, " "), err)
	}
	return strings.TrimSpace(out)
}

// isolateAI keeps this machine's real AI lock out of a test: no ZX_AI_LOCK
// and an empty system config. A test that wants a lock sets one afterwards.
func isolateAI(t *testing.T) (systemFile string) {
	t.Helper()
	t.Setenv(core.AILockEnv, "")
	os.Unsetenv(core.AILockEnv)
	systemFile = filepath.Join(t.TempDir(), "etc", "zx", "zxcli.json")
	old := core.SystemConfigPath
	core.SystemConfigPath = func() string { return systemFile }
	t.Cleanup(func() { core.SystemConfigPath = old })
	return systemFile
}
