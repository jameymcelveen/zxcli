package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// lockEnv gives a test its own system, user and project config and a clean
// environment. It returns the system file, user config and project folder.
func lockEnv(t *testing.T) (system, user, project string) {
	t.Helper()
	t.Setenv(AILockEnv, "")
	os.Unsetenv(AILockEnv)
	dir := t.TempDir()
	system = filepath.Join(dir, "etc", "zxcli.json")
	user = filepath.Join(dir, "home", "zxcli.json")
	project = filepath.Join(dir, "project")
	os.MkdirAll(project, 0o755)
	t.Setenv("ZX_CONFIG", user)
	old := SystemConfigPath
	SystemConfigPath = func() string { return system }
	t.Cleanup(func() { SystemConfigPath = old })
	return
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

const lockOnJSON = `// comments are fine
{ "ai": { "lock": true, }, }`

func TestAILockLevelsAndOrder(t *testing.T) {
	system, user, project := lockEnv(t)
	if l := AILockStatus(project); l.Locked {
		t.Fatalf("nothing is set, got %+v", l)
	}

	// d. the project
	put(t, filepath.Join(project, ProjectFile), lockOnJSON)
	if l := AILockStatus(project); !l.Locked || !strings.Contains(l.Source, "project config") || !strings.Contains(l.Source, ProjectFile) {
		t.Errorf("project: %+v", l)
	}
	// ... found from a subfolder too.
	sub := filepath.Join(project, "a", "b")
	os.MkdirAll(sub, 0o755)
	if l := AILockStatus(sub); !l.Locked || !strings.Contains(l.Source, "project config") {
		t.Errorf("project from a subfolder: %+v", l)
	}

	// c. the user config wins over the project.
	put(t, user, lockOnJSON)
	if l := AILockStatus(project); !strings.Contains(l.Source, "your user config") {
		t.Errorf("user: %+v", l)
	}
	// b. the system file wins over the user.
	put(t, system, lockOnJSON)
	if l := AILockStatus(project); !strings.Contains(l.Source, "the system config") || !strings.Contains(l.Source, system) {
		t.Errorf("system: %+v", l)
	}
	// a. the environment wins over everything.
	t.Setenv(AILockEnv, "1")
	if l := AILockStatus(project); l.Source != "the ZX_AI_LOCK environment variable" {
		t.Errorf("env: %+v", l)
	}
}

func TestAILockIsAOneWayOR(t *testing.T) {
	system, user, project := lockEnv(t)
	put(t, system, lockOnJSON)
	// A lower level saying "false" or "unlock" changes nothing.
	put(t, user, `{ "ai": { "lock": false } }`)
	put(t, filepath.Join(project, ProjectFile), `{ "ai": { "lock": false } }`)
	t.Setenv(AILockEnv, "0")
	if l := AILockStatus(project); !l.Locked || !strings.Contains(l.Source, "system config") {
		t.Errorf("the system lock must stand: %+v", l)
	}
	// Without the system file, a false everywhere means unlocked.
	os.Remove(system)
	if l := AILockStatus(project); l.Locked {
		t.Errorf("false everywhere is unlocked: %+v", l)
	}
	// The user's own settings file counts as the user level.
	if err := SaveSetting(UserSettingsPath(), "ai.lock", "true"); err != nil {
		t.Fatal(err)
	}
	if l := AILockStatus(project); !l.Locked || !strings.Contains(l.Source, "your zx settings") {
		t.Errorf("settings: %+v", l)
	}
}

func TestAILockValuesAndBrokenFiles(t *testing.T) {
	system, _, project := lockEnv(t)
	for _, v := range []string{"1", "true", "TRUE", "yes", "On", " on "} {
		t.Setenv(AILockEnv, v)
		if !AILockStatus(project).Locked {
			t.Errorf("%q should lock", v)
		}
	}
	for _, v := range []string{"", "0", "false", "no", "off", "maybe"} {
		t.Setenv(AILockEnv, v)
		if AILockStatus(project).Locked {
			t.Errorf("%q should not lock", v)
		}
	}
	t.Setenv(AILockEnv, "")
	for body, want := range map[string]bool{
		`{"ai":{"lock":true}}`:   true,
		`{"ai":{"lock":"yes"}}`:  true,
		`{"ai":{"lock":1}}`:      true,
		`{"ai":{"lock":false}}`:  false,
		`{"ai":{}}`:              false,
		`{"ai":null}`:            false,
		`{"commands":[]}`:        false,
		`{"ai":{"lock":"nope"}}`: false,
	} {
		put(t, system, body)
		if got := AILockStatus(project).Locked; got != want {
			t.Errorf("%s: locked = %v, want %v", body, got, want)
		}
	}
	// A system file that exists but is not valid JSON fails closed.
	put(t, system, `{ this is not json`)
	if l := AILockStatus(project); !l.Locked || !strings.Contains(l.Source, "could not be read") {
		t.Errorf("a broken lock file must keep AI locked: %+v", l)
	}
}

func TestAIGate(t *testing.T) {
	system, _, project := lockEnv(t)
	usable := func(v bool) func() bool { return func() bool { return v } }

	// A chosen provider passes.
	if err := AIGate(AIGateInput{Cwd: project, Provider: "claude"}); err != nil {
		t.Errorf("chosen provider: %v", err)
	}
	// Nothing chosen: only a person at a terminal with something to pick may go on.
	if err := AIGate(AIGateInput{Cwd: project, Interactive: true, Usable: usable(true)}); err != nil {
		t.Errorf("terminal with an AI installed: %v", err)
	}
	for name, in := range map[string]AIGateInput{
		"not a terminal":    {Cwd: project, Interactive: false, Usable: usable(true)},
		"nothing installed": {Cwd: project, Interactive: true, Usable: usable(false)},
		"no probe":          {Cwd: project, Interactive: true},
	} {
		err := AIGate(in)
		if err == nil || err.Error() != "No AI is set up. Run zx ai to choose one." || !IsAIGateError(err) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Locked wins over everything, even a chosen provider.
	put(t, system, lockOnJSON)
	err := AIGate(AIGateInput{Cwd: project, Provider: "claude"})
	want := "AI is locked on this machine (set by the system config " + system + "). zx doctor and the other commands still work."
	if err == nil || err.Error() != want || !IsAIGateError(err) {
		t.Errorf("locked: %v", err)
	}
}
