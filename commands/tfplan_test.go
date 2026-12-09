package commands

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jameymcelveen/zxcli/core"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestTFPlanSummary(t *testing.T) {
	out, _, err := run(t, fixture(t, "tfplan_mixed.json"), "tfplan")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Plan: 2 create, 1 update, 1 replace, 1 delete, 2 no-op",
		"DESTROYS", "delete   module.db.aws_db_instance.old", "replace  aws_instance.web",
		"CREATES", "aws_instance.worker[0]", "UPDATES", "aws_security_group.web",
		"2 to destroy or replace",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
	// DESTROYS comes before the creates and updates.
	if strings.Index(out, "DESTROYS") > strings.Index(out, "CREATES") || strings.Index(out, "CREATES") > strings.Index(out, "UPDATES") {
		t.Errorf("section order:\n%s", out)
	}
	// Data sources being read are not changes, and values are never printed.
	if strings.Contains(out, "aws_ami") || strings.Contains(out, "hunter2") || strings.Contains(out, "aws_s3_bucket") {
		t.Errorf("output has things it should not:\n%s", out)
	}
}

func TestTFPlanNothingDestroyed(t *testing.T) {
	out, _, err := run(t, fixture(t, "tfplan_clean.json"), "tfplan", "--strict")
	if err != nil {
		t.Fatalf("--strict with no destroys must pass: %v", err)
	}
	if strings.Contains(out, "DESTROYS") || !strings.Contains(out, "Nothing is destroyed") {
		t.Errorf("clean plan:\n%s", out)
	}
	out, _, err = run(t, fixture(t, "tfplan_nochange.json"), "tfplan")
	if err != nil || !strings.Contains(out, "No changes.") || !strings.Contains(out, "Plan: 0 create, 0 update, 0 replace, 0 delete, 0 no-op") {
		t.Errorf("no-change plan: %v\n%s", err, out)
	}
}

func TestTFPlanStrictAndJSON(t *testing.T) {
	_, _, err := run(t, fixture(t, "tfplan_mixed.json"), "tfplan", "--strict")
	var ee *core.ExitError
	if err == nil || !asExit(err, &ee) || ee.Code != 1 {
		t.Errorf("--strict with destroys should exit 1, got %v", err)
	}
	out, _, err := run(t, fixture(t, "tfplan_mixed.json"), "tfplan", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got TFPlanSummary
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if got.Counts["create"] != 2 || got.Counts["replace"] != 1 || got.Counts["delete"] != 1 || got.Counts["update"] != 1 || got.Counts["no-op"] != 2 {
		t.Errorf("counts = %v", got.Counts)
	}
	if len(got.Destroys) != 2 || got.Destroys[0].Address != "aws_instance.web" || got.Destroys[0].Action != "replace" || got.Destroys[1].Action != "delete" {
		t.Errorf("destroys = %+v", got.Destroys)
	}
	if strings.Contains(out, "hunter2") {
		t.Error("values from the plan must never be printed")
	}
}

func asExit(err error, target **core.ExitError) bool {
	ee, ok := err.(*core.ExitError)
	if ok {
		*target = ee
	}
	return ok
}

func TestTFPlanReadsAFileArgument(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.json")
	if err := os.WriteFile(path, []byte(fixture(t, "tfplan_clean.json")), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, err := run(t, "x", "tfplan", path)
	if err != nil || !strings.Contains(out, "Plan: 1 create, 1 update") {
		t.Errorf("file argument: %v\n%s", err, out)
	}
}

func TestTFPlanBadInputExitsTwo(t *testing.T) {
	for name, input := range map[string]string{
		"empty":       "  \n",
		"not json":    "\x00\x01 binary plan bytes",
		"state":       fixture(t, "tfplan_state.json"),
		"other json":  `{"hello": "world"}`,
		"json array":  `[1,2,3]`,
		"json string": `"plan"`,
	} {
		app, _, errOut := newApp(t, "x")
		app.Stdin = strings.NewReader(input)
		app.StdinTTY = false
		err := app.Dispatch([]string{"tfplan"})
		if err == nil {
			t.Errorf("%s: expected an error", name)
			continue
		}
		if code := app.Exit(err); code != 2 {
			t.Errorf("%s: exit code %d, want 2 (%v)", name, code, err)
		}
		if !strings.Contains(errOut.String(), "terraform") {
			t.Errorf("%s: the error should say how to make a plan: %q", name, errOut.String())
		}
	}
	// A missing file is an ordinary error.
	if _, _, err := run(t, "x", "tfplan", filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Error("a missing file should be an error")
	}
	// At a terminal with nothing piped in, say what to do.
	if _, _, err := run(t, "", "tfplan"); err == nil {
		t.Error("a terminal with no input should be a usage error")
	}
}

func TestTFPlanNeverRunsTerraform(t *testing.T) {
	// A fake terraform that would leave a marker if it were ever run.
	fakeTools(t, map[string]string{})
	marker := filepath.Join(t.TempDir(), "ran")
	bin := os.Getenv("PATH")
	for _, name := range []string{"terraform", "tofu"} {
		script := "#!/bin/sh\ntouch '" + marker + "'\n"
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := run(t, fixture(t, "tfplan_mixed.json"), "tfplan"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("zx tfplan ran terraform")
	}
}

func TestClassifyTFActions(t *testing.T) {
	cases := map[string]string{
		"no-op": "no-op", "create": "create", "update": "update", "delete": "delete",
		"delete,create": "replace", "create,delete": "replace", "read": "read", "forget": "forget", "": "no-op",
	}
	for in, want := range cases {
		var actions []string
		if in != "" {
			actions = strings.Split(in, ",")
		}
		if got := classifyTFActions(actions); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}
