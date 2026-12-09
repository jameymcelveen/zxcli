package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The AI lock is a switch for machines where nobody wants an AI to run, such
// as production boxes. It is a one-way OR: if any level says "locked", AI is
// locked, and a lower level can never unlock a higher one. The levels, in the
// order they are checked:
//
//  1. the ZX_AI_LOCK environment variable (1, true, yes or on)
//  2. the system config file: "ai": { "lock": true }
//  3. the user's own config (and the settings file zx writes beside it)
//  4. the nearest project .zx.json
//
// Every AI entry point goes through AIGate. zx never writes the system file.

// AILockEnv is the environment variable that locks AI.
const AILockEnv = "ZX_AI_LOCK"

// SystemConfigPath is where an administrator puts the machine-wide config:
// /etc/zx/zxcli.json on macOS and Linux, %ProgramData%\zx\zxcli.json on
// Windows. Tests replace it.
var SystemConfigPath = func() string {
	if runtime.GOOS == "windows" {
		dir := os.Getenv("ProgramData")
		if dir == "" {
			dir = `C:\ProgramData`
		}
		return filepath.Join(dir, "zx", "zxcli.json")
	}
	return "/etc/zx/zxcli.json"
}

// AILock says whether AI is locked, and which level said so.
type AILock struct {
	Locked bool
	Source string // for example "the ZX_AI_LOCK environment variable"
}

// truthyText is the set of words that switch a flag on.
func truthyText(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// lockState is what one config file says about the lock.
type lockState int

const (
	lockOff lockState = iota
	lockOn
	lockBroken // the file is there but cannot be read or parsed: fail closed
)

// readLockFile looks for "ai": { "lock": true } in a config file. A file that
// is missing says nothing. A file that exists but cannot be read counts as
// locked, because an unreadable lock file must not quietly unlock AI.
func readLockFile(path string) lockState {
	if path == "" {
		return lockOff
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return lockOff
		}
		return lockBroken
	}
	var f struct {
		AI *struct {
			Lock json.RawMessage `json:"lock"`
		} `json:"ai"`
	}
	if err := json.Unmarshal(StripJSONC(data), &f); err != nil {
		return lockBroken
	}
	if f.AI == nil || len(f.AI.Lock) == 0 {
		return lockOff
	}
	var b bool
	if json.Unmarshal(f.AI.Lock, &b) == nil {
		if b {
			return lockOn
		}
		return lockOff
	}
	var s string
	if json.Unmarshal(f.AI.Lock, &s) == nil && truthyText(s) {
		return lockOn
	}
	var n float64
	if json.Unmarshal(f.AI.Lock, &n) == nil && n == 1 {
		return lockOn
	}
	return lockOff
}

func lockedBy(state lockState, what, path string) AILock {
	switch state {
	case lockOn:
		return AILock{true, what + " " + path}
	case lockBroken:
		return AILock{true, what + " " + path + " (it could not be read, so zx stays locked)"}
	}
	return AILock{}
}

// AILockStatus checks every level, highest first, and reports the first that
// locks AI. cwd is where the nearest project config is searched from.
func AILockStatus(cwd string) AILock {
	if truthyText(os.Getenv(AILockEnv)) {
		return AILock{true, "the " + AILockEnv + " environment variable"}
	}
	sys := SystemConfigPath()
	if l := lockedBy(readLockFile(sys), "the system config", sys); l.Locked {
		return l
	}
	user := UserConfigPath()
	if l := lockedBy(readLockFile(user), "your user config", user); l.Locked {
		return l
	}
	if p := UserSettingsPath(); p != "" && truthyText(ReadSettings(p)["ai.lock"]) {
		return AILock{true, "your zx settings " + p}
	}
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	if proj := FindProjectConfig(cwd); proj != "" && proj != user {
		if l := lockedBy(readLockFile(proj), "the project config", proj); l.Locked {
			return l
		}
	}
	return AILock{}
}

// AILockedError is returned by AIGate when AI is locked.
type AILockedError struct{ Source string }

func (e *AILockedError) Error() string {
	return fmt.Sprintf("AI is locked on this machine (set by %s). zx doctor and the other commands still work.", e.Source)
}

// ErrNoAI is returned by AIGate when no AI is set up.
var ErrNoAI = errors.New("No AI is set up. Run zx ai to choose one.")

// IsAIGateError reports whether err came from AIGate.
func IsAIGateError(err error) bool {
	var locked *AILockedError
	return errors.As(err, &locked) || errors.Is(err, ErrNoAI)
}

// AIGateInput describes who is asking to use AI.
type AIGateInput struct {
	Cwd string
	// Provider is the AI that was chosen, or "" when none is.
	Provider string
	// Interactive is true when a person is at a terminal and could be asked
	// to pick an AI.
	Interactive bool
	// Usable reports whether any AI is actually installed. It is only called
	// when no provider is chosen.
	Usable func() bool
}

// AIGate is the one gate every AI entry point goes through before it does
// anything. It refuses when AI is locked, and when no AI is set up and there
// is no person at a terminal with something to pick. It never guesses a
// provider and never falls back to anything.
func AIGate(in AIGateInput) error {
	if lock := AILockStatus(in.Cwd); lock.Locked {
		return &AILockedError{Source: lock.Source}
	}
	if in.Provider != "" {
		return nil
	}
	if in.Interactive && in.Usable != nil && in.Usable() {
		return nil
	}
	return ErrNoAI
}
