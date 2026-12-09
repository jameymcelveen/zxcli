package commands

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/jameymcelveen/zxcli/core"
)

const lockedJSON = `{ "ai": { "lock": true } }`

func lockedMessage(source string) string {
	return "AI is locked on this machine (set by " + source + "). zx doctor and the other commands still work."
}

// ---------------------------------------------------------------- the lock

func TestEnvLockStopsEveryAIEntryPoint(t *testing.T) {
	ai, _, project, run := aiFixture(t, true, commandReply("mark", "Write a marker", "js", markerScript), "unused")
	t.Setenv(core.AILockEnv, "1")
	want := lockedMessage("the ZX_AI_LOCK environment variable")

	// zx ai shows the lock, refuses to choose or test, and probes nothing.
	out, _, err := run("", "ai")
	if err != nil || !strings.Contains(out, "locked (set by the ZX_AI_LOCK environment variable)") || strings.Contains(out, "Found on this machine") {
		t.Errorf("zx ai: %v\n%s", err, out)
	}
	for _, args := range [][]string{{"ai", "pick"}, {"ai", "use", "fake"}, {"ai", "test"}} {
		if _, _, err := run("1\n", args...); err == nil || err.Error() != want {
			t.Errorf("zx %s: %v", strings.Join(args, " "), err)
		}
	}
	// zx new "...", zx "<sentence>" and --ai all refuse, before asking anything.
	for _, args := range [][]string{{"new", "list the files", "--yes"}, {"new", "--ai", "list"}, {"list the files please"}} {
		if _, _, err := run("y\ny\n", args...); err == nil || err.Error() != want {
			t.Errorf("zx %q: %v", args, err)
		}
	}
	if len(ai.prompts) != 0 {
		t.Errorf("a locked machine must never reach the AI, got %d prompts", len(ai.prompts))
	}
	if fileExists(filepath.Join(project, "marker.txt")) || fileExists(filepath.Join(project, ".zx", "commands")) {
		t.Error("nothing may be written or run while locked")
	}
	// Everything that is not AI still works, and AI can be turned off.
	if _, _, err := run("", "guid"); err != nil {
		t.Errorf("guid: %v", err)
	}
	if _, _, err := run("", "ai", "off"); err != nil {
		t.Errorf("ai off: %v", err)
	}
	// The exit status is non-zero.
	app, _, errOut := newApp(t, "y\n")
	app.StdinTTY = true
	cfg, _ := core.LoadConfig(project)
	app.SetConfig(cfg)
	if code := app.Exit(app.Dispatch([]string{"new", "list the files"})); code == 0 || !strings.Contains(errOut.String(), want) {
		t.Errorf("exit code %d, stderr %q", code, errOut)
	}
}

func TestLockLevelsNameTheirSource(t *testing.T) {
	_, home, project, run := aiFixture(t, true)
	system := core.SystemConfigPath()
	userFile := filepath.Join(home, "zxcli.json")
	projFile := filepath.Join(project, core.ProjectFile)
	original, _ := os.ReadFile(projFile)

	check := func(label, want string) {
		t.Helper()
		out, _, err := run("", "ai")
		if err != nil || !strings.Contains(out, "locked (set by "+want) {
			t.Errorf("%s: %v\n%s", label, err, out)
		}
		_, _, err = run("y\n", "new", "do a thing please")
		if err == nil || !strings.Contains(err.Error(), "(set by "+want) {
			t.Errorf("%s: zx new: %v", label, err)
		}
	}
	// Project first, then each higher level on top of it.
	if err := os.WriteFile(projFile, []byte(lockedJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	check("project", "the project config "+projFile)
	if err := os.WriteFile(userFile, []byte(lockedJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	check("user", "your user config "+userFile)
	if err := os.MkdirAll(filepath.Dir(system), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(system, []byte(lockedJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	check("system", "the system config "+system)
	t.Setenv(core.AILockEnv, "yes")
	check("env", "the ZX_AI_LOCK environment variable")

	// One-way: a lower file saying false changes nothing while a higher one locks.
	if err := os.WriteFile(projFile, []byte(`{ "ai": { "lock": false } }`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv(core.AILockEnv, "0")
	check("system over a false project", "the system config "+system)
	// Take everything away and AI works again.
	os.Remove(system)
	os.Remove(userFile)
	os.WriteFile(projFile, original, 0o644)
	if out, _, err := run("", "ai"); err != nil || strings.Contains(out, "locked") {
		t.Errorf("unlocked: %v\n%s", err, out)
	}
}

func TestAILockAndUnlockCommands(t *testing.T) {
	ai, home, _, run := aiFixture(t, true, "ready", "ready")
	out, _, err := run("", "ai", "lock")
	if err != nil || !strings.Contains(out, "AI is locked for you") {
		t.Fatalf("ai lock: %v\n%s", err, out)
	}
	settings := filepath.Join(home, "settings.json")
	if core.ReadSettings(settings)["ai.lock"] != "true" {
		t.Errorf("lock was not written to the user settings: %v", core.ReadSettings(settings))
	}
	if _, err := os.Stat(filepath.Join(home, "zxcli.json")); err == nil {
		t.Error("zx must not create or edit the hand-written user config")
	}
	if _, _, err := run("", "ai", "test"); err == nil || !strings.Contains(err.Error(), "your zx settings "+settings) {
		t.Errorf("locked by ai lock: %v", err)
	}
	out, _, err = run("", "ai", "unlock")
	if err != nil || !strings.Contains(out, "unlocked") {
		t.Fatalf("ai unlock: %v\n%s", err, out)
	}
	if out, _, err := run("", "ai", "test"); err != nil || !strings.Contains(out, "OK: fake answered: ready") {
		t.Errorf("after unlock: %v\n%s", err, out)
	}
	if len(ai.prompts) != 1 {
		t.Errorf("prompts = %d", len(ai.prompts))
	}

	// Unlock cannot beat a higher level, and says so.
	run("", "ai", "lock")
	t.Setenv(core.AILockEnv, "1")
	app, _, errOut := newApp(t, "")
	cfg, _ := core.LoadConfig(t.TempDir())
	app.SetConfig(cfg)
	err = app.Dispatch([]string{"ai", "unlock"})
	var ee *core.ExitError
	if !errors.As(err, &ee) || ee.Code != 1 {
		t.Errorf("unlock under the env lock should exit 1, got %v", err)
	}
	for _, want := range []string{"still locked", "ZX_AI_LOCK", "cannot override", "system config"} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("explanation is missing %q:\n%s", want, errOut)
		}
	}
	if core.ReadSettings(settings)["ai.lock"] != "" {
		t.Error("the user's own lock should still have been removed")
	}
}

func TestDiscoverWhenLockedIsNoAIPlusOneLine(t *testing.T) {
	ai, _, project, _ := aiFixture(t, true)
	writeFiles(t, project, map[string]string{"go.mod": "module x\n\ngo 1.22\n", "README.md": "hello"})
	t.Setenv(core.AILockEnv, "true")
	cfg, _ := core.LoadConfig(project)
	a, out, errOut := newApp(t, "y\ny\n")
	a.StdinTTY = true
	a.SetConfig(cfg)
	if err := a.Dispatch([]string{"doctor", "--discover"}); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	line := "AI is locked on this machine (set by the ZX_AI_LOCK environment variable), so the AI step is skipped."
	if strings.Count(text, "AI is locked") != 1 || !strings.Contains(text, line) {
		t.Errorf("expected exactly one locked line:\n%s", text)
	}
	if !strings.Contains(text, "Found:") || !strings.Contains(text, "Stack: go") {
		t.Errorf("the local discovery must still work:\n%s", text)
	}
	if len(ai.prompts) != 0 || strings.Contains(errOut.String(), "Send them?") || strings.Contains(text, "It would send") {
		t.Errorf("no AI step may run: prompts=%d\n%s", len(ai.prompts), errOut)
	}
	// --no-ai on a locked machine is silent about it.
	b, out2, _ := newApp(t, "")
	b.SetConfig(cfg)
	if err := b.Dispatch([]string{"doctor", "--discover", "--no-ai"}); err != nil || strings.Contains(out2.String(), "AI is locked") {
		t.Errorf("--no-ai: %v\n%s", err, out2)
	}
}

func TestGitMessageWhenLocked(t *testing.T) {
	f := newGitFixture(t, "unused")
	t.Setenv(core.AILockEnv, "1")
	for _, n := range []string{"a.go", "docs/b.md", "x/y.go", "z.txt"} {
		f.write(t, n, "hi\n")
	}
	// Asking for AI outright is refused, and nothing is committed.
	_, _, err := f.run(map[string]string{"ai.provider": "fake"}, "", "git", "save", "--ai")
	if err == nil || !strings.Contains(err.Error(), "AI is locked on this machine") {
		t.Fatalf("git save --ai: %v", err)
	}
	if exec.Command("git", "-C", f.dir, "rev-parse", "--verify", "-q", "HEAD").Run() == nil {
		t.Error("nothing should have been committed")
	}
	// Plain "save" does not need AI: it falls back to the pattern message.
	_, errOut, err := f.run(map[string]string{"ai.provider": "fake"}, "", "git", "save")
	if err != nil || !strings.Contains(errOut, "AI is locked") {
		t.Fatalf("git save: %v\n%s", err, errOut)
	}
	if got := f.git(t, "log", "-1", "--format=%s"); got != "Add 4 files" {
		t.Errorf("subject = %q", got)
	}
	if len(f.ai.prompts) != 0 {
		t.Error("the AI must not be asked")
	}
}

// ------------------------------------------------------------- no LLM, no AI

func TestNoAISetUpRefusesInsteadOfGuessing(t *testing.T) {
	const want = "No AI is set up. Run zx ai to choose one."
	old := aiTestTTY
	defer func() { aiTestTTY = old }()

	// Not a terminal: refuse, never prompt, never pick, never write a setting.
	aiTestTTY = false
	ai, home, project, run := aiFixture(t, false, commandReply("mark", "Write a marker", "js", markerScript))
	for _, args := range [][]string{{"new", "write a marker file"}, {"write a marker file here"}, {"ai", "test"}} {
		out, errOut, err := run("1\n1\ny\n", args...)
		if err == nil || err.Error() != want {
			t.Errorf("zx %q: %v", args, err)
		}
		if strings.Contains(out+errOut, "Which AI should zx use?") {
			t.Errorf("zx %q prompted without a terminal:\n%s", args, errOut)
		}
	}
	if len(ai.prompts) != 0 || fileExists(filepath.Join(home, "settings.json")) || fileExists(filepath.Join(project, ".zx", "commands")) {
		t.Error("with no AI set up nothing may be asked, chosen or saved")
	}
	// A chosen provider that is missing is still reported as before.
	// And git save --ai says so rather than quietly using something else.
	f := newGitFixture(t, "unused")
	for _, n := range []string{"a.go", "docs/b.md", "x/y.go", "z.txt"} {
		f.write(t, n, "hi\n")
	}
	if _, _, err := f.run(nil, "x\n", "git", "save", "--ai"); err == nil || err.Error() != want {
		t.Errorf("git save --ai with no AI: %v", err)
	}

	// At a terminal but with nothing installed: the same message.
	aiTestTTY = true
	_, _, _, run = aiFixture(t, false)
	aiProviders = []aiProvider{{ID: "none", Label: "Nothing", Detect: func(core.Config) (bool, string) { return false, "not installed" }}}
	if _, _, err := run("1\n", "new", "do a thing please"); err == nil || err.Error() != want {
		t.Errorf("nothing installed: %v", err)
	}

	// At a terminal with something installed, the picker still appears.
	ai, _, _, run = aiFixture(t, false, commandReply("mark", "Write a marker", "js", markerScript))
	_, errOut, err := run("1\n1\nn\n", "new", "write a marker file")
	if err != nil || !strings.Contains(errOut, "Which AI should zx use?") || len(ai.prompts) != 1 {
		t.Errorf("interactive pick: %v\n%s", err, errOut)
	}
}

func TestAITestMustGetAnAnswer(t *testing.T) {
	_, _, _, run := aiFixture(t, true, "   ")
	if out, _, err := run("", "ai", "test"); err == nil || strings.Contains(out, "OK") {
		t.Errorf("an empty reply must not be reported as OK: %v %q", err, out)
	}
	_, _, _, run = aiFixture(t, true) // the stand-in has nothing to say and errors
	if out, _, err := run("", "ai", "test"); err == nil || strings.Contains(out, "OK") {
		t.Errorf("an error must not be reported as OK: %v %q", err, out)
	}
	_, _, _, run = aiFixture(t, true, "ready")
	if out, _, err := run("", "ai", "test"); err != nil || !strings.HasPrefix(out, "OK: fake answered: ready") {
		t.Errorf("a real answer: %v %q", err, out)
	}
}

// ---------------------------------------------------- the gate cannot be skipped

func TestProviderAskRunsTheGate(t *testing.T) {
	isolateAI(t)
	t.Setenv("ZX_CONFIG", filepath.Join(t.TempDir(), "zxcli.json"))
	called := 0
	p := aiProvider{ID: "fake", call: func(core.Config, string) (string, error) { called++; return "hi", nil }}
	if out, err := p.Ask(core.Config{}, "hello"); err != nil || out != "hi" || called != 1 {
		t.Fatalf("unlocked: %v %q %d", err, out, called)
	}
	t.Setenv(core.AILockEnv, "on")
	if _, err := p.Ask(core.Config{}, "hello"); err == nil || !strings.Contains(err.Error(), "AI is locked") || called != 1 {
		t.Errorf("a locked Ask must not call the model: %v (calls %d)", err, called)
	}
}

// No Go file may reach a provider except through aiProvider.Ask, which runs
// the lock gate. This fails if a new caller bypasses it.
func TestNoCallerBypassesTheGate(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	callRe := regexp.MustCompile(`\.call\(`)
	direct := regexp.MustCompile(`\b(runAITool|postJSON|ollamaModels)\(`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(data)
		if f != "ai.go" {
			if callRe.MatchString(src) {
				t.Errorf("%s calls a provider's model directly: use provider.Ask, which runs the AI gate", f)
			}
			if direct.MatchString(src) {
				t.Errorf("%s talks to a model directly: go through aiProvider.Ask", f)
			}
			continue
		}
		if n := len(callRe.FindAllString(src, -1)); n != 1 {
			t.Errorf("ai.go should call a provider's model in exactly one place (Ask), found %d", n)
		}
	}
	// Ask itself is the gate.
	data, _ := os.ReadFile("ai.go")
	src := string(data)
	i := strings.Index(src, "func (p *aiProvider) Ask(")
	if i < 0 || !strings.Contains(src[i:i+400], "aiGate(") {
		t.Error("aiProvider.Ask must call aiGate before anything else")
	}
	// Every other file that asks goes through ensureProvider or Ask.
	if !strings.Contains(src, "aiGate(id, c.App.StdinTTY") {
		t.Error("ensureProvider must call aiGate")
	}
}

// ------------------------------------------------- Terraform is doctor-only

func TestAIRefusesTerraformCommands(t *testing.T) {
	refusal := core.TerraformRefusal
	cases := map[string]string{
		"plain":          "#!/bin/sh\nset -eu\nterraform apply -auto-approve\n",
		"quoted":         "#!/bin/sh\nter\"\"raform apply\n",
		"abs path":       "#!/bin/sh\n/usr/local/bin/terraform plan\n",
		"env prefix":     "#!/bin/sh\nTF_LOG=debug command terraform apply\n",
		"subshell":       "#!/bin/sh\n(cd infra && tofu apply)\n",
		"wrapper":        "#!/bin/sh\ndocker run --rm hashicorp/terraform:1.7 apply\n",
		"continuation":   "#!/bin/sh\nterra\\\nform apply\n",
		"terragrunt":     "#!/bin/sh\nterragrunt run-all apply\n",
		"short alias":    "#!/bin/sh\ncd x; tf apply\n",
		"in a js script": "require('child_process').execSync('terraform apply');\n",
	}
	for name, script := range cases {
		lang := "sh"
		if strings.HasPrefix(script, "require") {
			lang = "js"
		}
		ai, _, project, run := aiFixture(t, true, commandReply("ship", "Ship it", lang, script), commandReply("ship", "Ship it", lang, script))
		// zx new ... --yes saves without asking, so the guard has to stop it.
		_, errOut, err := run("y\n", "new", "ship the stack to production", "--yes")
		var ee *core.ExitError
		if !errors.As(err, &ee) || ee.Code != 1 || !strings.Contains(errOut, refusal) {
			t.Errorf("%s (new): %v\n%s", name, err, errOut)
		}
		if strings.Contains(errOut, "terraform apply") && !strings.Contains(refusal, "terraform apply") && strings.Contains(errOut, "Save it") {
			t.Errorf("%s: the script must not be shown as a candidate to save", name)
		}
		if fileExists(filepath.Join(project, ".zx", "commands")) {
			t.Errorf("%s (new): nothing may be saved", name)
		}
		// zx "<sentence>" never shows or runs it either.
		_, errOut, err = run("y\ny\n", "ship the stack to production now")
		if !errors.As(err, &ee) || ee.Code != 1 || !strings.Contains(errOut, refusal) || strings.Contains(errOut, "Run it now?") {
			t.Errorf("%s (sentence): %v\n%s", name, err, errOut)
		}
		if len(ai.prompts) != 2 {
			t.Errorf("%s: prompts = %d", name, len(ai.prompts))
		}
	}
}

func TestAIRefusesTerraformRequestsBeforeAsking(t *testing.T) {
	ai, _, _, run := aiFixture(t, true, "unused")
	for _, args := range [][]string{
		{"new", "run terraform apply for me"},
		{"run terraform plan in the infra folder"},
		{"new", "--ai", "tofu destroy everything"},
	} {
		_, errOut, err := run("y\n", args...)
		var ee *core.ExitError
		if !errors.As(err, &ee) || ee.Code != 1 || !strings.Contains(errOut, core.TerraformRefusal) {
			t.Errorf("zx %q: %v\n%s", args, err, errOut)
		}
	}
	if len(ai.prompts) != 0 {
		t.Error("a Terraform request must not be sent to the AI")
	}
}

func TestOrdinaryGeneratedScriptsStillWork(t *testing.T) {
	_, _, project, run := aiFixture(t, true, commandReply("mark", "Write a marker", "js", markerScript))
	if _, _, err := run("", "new", "write a marker file", "--yes"); err != nil {
		t.Fatal(err)
	}
	if !fileExists(filepath.Join(project, ".zx", "commands", "mark.js")) {
		t.Error("the guard must not stop ordinary scripts")
	}
}

func TestTerraformFilesAreNeverSentToTheAI(t *testing.T) {
	// zx new and zx "<sentence>"
	ai, _, project, run := aiFixture(t, true, commandReply("mark", "Write a marker", "js", markerScript))
	writeFiles(t, project, map[string]string{
		"main.tf": "terraform {}", "prod.tfvars": "x = 1", "terraform.tfstate": "{}", "terraform.tfstate.backup": "{}",
		".terraform/x": "", ".terraform.lock.hcl": "", "terragrunt.hcl": "", "plan.tfplan": "", "vars.tf.json": "{}",
		"README.md": "hi",
	})
	if _, _, err := run("n\n", "new", "write a marker file"); err != nil {
		t.Fatal(err)
	}
	if len(ai.prompts) != 1 {
		t.Fatalf("prompts = %d", len(ai.prompts))
	}
	prompt := ai.prompts[0]
	for _, bad := range []string{"main.tf", "tfvars", "tfstate", ".terraform", "terragrunt", "plan.tfplan", "vars.tf"} {
		if strings.Contains(prompt, bad) {
			t.Errorf("the prompt names Terraform material %q:\n%s", bad, prompt)
		}
	}
	if !strings.Contains(prompt, "README.md") {
		t.Errorf("ordinary files should still be listed:\n%s", prompt)
	}
}

func TestPromptTripwireStopsTerraformMaterial(t *testing.T) {
	isolateAI(t)
	t.Setenv("ZX_CONFIG", filepath.Join(t.TempDir(), "zxcli.json"))
	called := 0
	p := aiProvider{ID: "fake", call: func(core.Config, string) (string, error) { called++; return "x", nil }}
	for _, prompt := range []string{"files: main.tf, README.md", "diff of prod.tfvars", "run terraform", "state: terraform.tfstate"} {
		if _, err := p.Ask(core.Config{}, prompt); !errors.Is(err, errTerraformRefused) {
			t.Errorf("%q: %v", prompt, err)
		}
	}
	if called != 0 {
		t.Error("nothing with Terraform material may reach the model")
	}
}

func TestDiscoverKeepsTerraformFromTheAI(t *testing.T) {
	ai, _, project, _ := aiFixture(t, true, `{"tools": [
		{"tool": "terraform", "why": "main.tf", "install": {"darwin": "brew install terraform"}},
		{"tool": "tofu", "why": "x"},
		{"tool": "psql", "why": "runs terraform apply in CI", "install": {}},
		{"tool": "redis-server", "min": "7", "why": "docker-compose.yml runs redis", "install": {"darwin": "brew install redis"}}]}`)
	writeFiles(t, project, map[string]string{
		"go.mod":             "module x\n\ngo 1.22\n",
		"docker-compose.yml": "services:\n  redis:\n    image: redis:7\n",
		"Makefile":           "build:\n\tgo build\nplan:\n\tterraform plan -var-file=prod.tfvars\n",
		"infra/main.tf":      "terraform {\n  required_version = \">= 1.6\"\n}\n",
		"main.tf":            "provider \"aws\" {}\n",
		"prod.tfvars":        "secret = \"x\"\n",
		"terraform.tfstate":  "{}",
	})
	cfg, _ := core.LoadConfig(project)
	a, out, errOut := newApp(t, "y\nn\n")
	a.StdinTTY = true
	a.SetConfig(cfg)
	if err := a.Dispatch([]string{"doctor", "--discover"}); err != nil {
		t.Fatal(err)
	}
	if len(ai.prompts) != 1 {
		t.Fatalf("prompts = %d\n%s\n%s", len(ai.prompts), out, errOut)
	}
	prompt := strings.ToLower(ai.prompts[0])
	for _, bad := range []string{"terraform", "tofu", "main.tf", "tfvars", "tfstate", "terragrunt", ".tf"} {
		if strings.Contains(prompt, bad) {
			t.Errorf("the discover prompt mentions %q:\n%s", bad, ai.prompts[0])
		}
	}
	if !strings.Contains(prompt, "go build") || !strings.Contains(prompt, "docker-compose.yml") {
		t.Errorf("other files should still be sent:\n%s", ai.prompts[0])
	}
	text := out.String()
	for _, want := range []string{"not sent:", "main.tf", "prod.tfvars", "terraform.tfstate", "infra/main.tf", "Stack: terraform"} {
		if !strings.Contains(text, want) {
			t.Errorf("the report is missing %q:\n%s", want, text)
		}
	}
	// Whatever the AI says about Terraform is dropped; the rest is kept.
	if !strings.Contains(text, "redis-server") || strings.Contains(text, "Suggested by AI\n") && strings.Contains(text, "psql") {
		t.Errorf("suggestions:\n%s", text)
	}
	for _, bad := range []string{"missing  tofu", "brew install terraform  (an AI"} {
		if strings.Contains(text, bad) {
			t.Errorf("an AI suggestion about Terraform got through: %q", bad)
		}
	}
}

func TestGitDiffSentToTheAILeavesTerraformOut(t *testing.T) {
	f := newGitFixture(t, "Add the starter pages and tidy the folders")
	for _, n := range []string{"a.go", "docs/b.md", "x/y.go", "z.txt"} {
		f.write(t, n, "hi\n")
	}
	f.write(t, "infra/main.tf", "terraform {\n  required_version = \">= 1.6\"\n}\n")
	f.write(t, "infra/prod.tfvars", "db_password = \"hunter2\"\n")
	f.write(t, "terraform.tfstate", "{\"secret\": 1}\n")
	f.write(t, "Infra/UPPER.TF", "resource \"x\" \"y\" {}\n")
	if _, _, err := f.run(map[string]string{"ai.provider": "fake"}, "", "git", "save"); err != nil {
		t.Fatal(err)
	}
	if len(f.ai.prompts) != 1 {
		t.Fatalf("prompts = %d", len(f.ai.prompts))
	}
	p := f.ai.prompts[0]
	for _, bad := range []string{"main.tf", "prod.tfvars", "hunter2", "tfstate", "required_version", "UPPER", "terraform"} {
		if strings.Contains(p, bad) {
			t.Errorf("the commit prompt carries %q:\n%s", bad, p)
		}
	}
	if !strings.Contains(p, "a.go") {
		t.Errorf("other files should be there:\n%s", p)
	}
	// The files are still committed: only the AI is kept from them.
	if got := f.git(t, "ls-files"); !strings.Contains(got, "infra/main.tf") {
		t.Errorf("the commit should still include the Terraform files: %q", got)
	}
}
