package commands

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jameymcelveen/zxcli/core"
)

// fakeTools puts small shell scripts on PATH (and nothing else), each
// printing the given version line, so a test controls what is "installed".
func fakeTools(t *testing.T, tools map[string]string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake tools are shell scripts")
	}
	bin := t.TempDir()
	for name, out := range tools {
		script := "#!/bin/sh\necho '" + out + "'\n"
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
}

// noCloudEnv clears every variable the credential checks look at and points
// HOME at an empty folder.
func noCloudEnv(t *testing.T) string {
	t.Helper()
	for _, n := range []string{
		"AWS_ACCESS_KEY_ID", "AWS_PROFILE", "AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_CONTAINER_CREDENTIALS_RELATIVE_URI",
		"AWS_CONTAINER_CREDENTIALS_FULL_URI", "AWS_ROLE_ARN", "AWS_SHARED_CREDENTIALS_FILE", "AWS_CONFIG_FILE",
		"ARM_CLIENT_ID", "ARM_USE_MSI", "ARM_USE_OIDC", "ARM_ACCESS_KEY", "ARM_SAS_TOKEN", "ARM_OIDC_TOKEN", "AZURE_CLIENT_ID", "AZURE_CONFIG_DIR",
		"GOOGLE_APPLICATION_CREDENTIALS", "GOOGLE_CREDENTIALS", "GOOGLE_OAUTH_ACCESS_TOKEN", "GOOGLE_BACKEND_CREDENTIALS", "CLOUDSDK_CONFIG",
	} {
		t.Setenv(n, "")
		os.Unsetenv(n)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	return home
}

func tfCheckByLabel(checks []core.DoctorCheck, label string) *core.DoctorCheck {
	for i := range checks {
		if checks[i].Label() == label {
			return &checks[i]
		}
	}
	return nil
}

func TestTerraformDetectionAndDiscover(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"infra/main.tf":     `terraform { required_version = ">= 1.6" }`,
		"modules/x/vars.tf": ``,   // two folders down: not looked at
		"app/main.tf.json":  `{}`, // not a .tf file
		"docs/readme.md":    "",
	})
	found := findStacks(dir)
	if got := foundNames(found); got != "terraform@infra" {
		t.Errorf("found %q", got)
	}
	if found[0].why != "main.tf" {
		t.Errorf("why = %q", found[0].why)
	}
	writeFiles(t, dir, map[string]string{"main.tf": "# nothing"})
	if got := foundNames(findStacks(dir)); got != "terraform terraform@infra" {
		t.Errorf("root and subfolder: %q", got)
	}
	if st := findStack("tf"); st == nil || st.Name != "terraform" {
		t.Error("tf should be an alias")
	}
	if st := findStack("opentofu"); st == nil || st.Name != "terraform" {
		t.Error("opentofu should be an alias")
	}
}

func TestStackCountAndList(t *testing.T) {
	if len(stacks) != 17 {
		t.Errorf("zx doctor should know 17 stacks, has %d", len(stacks))
	}
	if !strings.Contains(stackNames(), "terraform") {
		t.Error("terraform is missing from the stack names")
	}
}

func TestTerraformVersionAndConstraintForms(t *testing.T) {
	cases := []struct {
		have string
		cons string
		want string
	}{
		{"1.7.5", ">= 1.6", tfPass},
		{"1.5.7", ">= 1.6", tfLow},
		{"1.7.5", "~> 1.7.0", tfPass},
		{"1.8.0", "~> 1.7.0", tfHigh},
		{"1.6.9", "~> 1.7.0", tfLow},
		{"1.9.2", "~> 1.7", tfPass},
		{"2.0.0", "~> 1.7", tfHigh},
		{"1.8.5", "1.8.5", tfPass},
		{"1.8.4", "1.8.5", tfLow},
		{"1.8.6", "= 1.8.5", tfHigh},
		{"1.6.0", ">= 1.5, < 2.0", tfPass},
		{"2.1.0", ">= 1.5, < 2.0", tfHigh},
		{"1.4.0", ">= 1.5, < 2.0", tfLow},
		{"1.9.0-dev", ">= 1.9", tfPass},
		{"1.7.0", "!= 1.7.0", tfHigh},
		{"1.7.0", "> 1.7.0", tfLow},
		{"1.7.5", ">= 1.6 || < 1.0", tfUnknown},
		{"1.7.5", "latest", tfUnknown},
		{"1.7.5", "", tfUnknown},
		{"garbage", ">= 1.6", tfUnknown},
	}
	for _, tc := range cases {
		if got := evalTFConstraint(tc.have, []string{tc.cons}); got != tc.want {
			t.Errorf("%q against %q = %s, want %s", tc.have, tc.cons, got, tc.want)
		}
	}
}

func TestTerraformRequiredVersionFromFiles(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"versions.tf": `
# required_version = ">= 9.9"
terraform {
  // required_version = ">= 8.8"
  required_providers {
    aws = { source = "hashicorp/aws", version = "~> 5.0" }
  }
  required_version = "~> 1.7.0" # the real one
  backend "local" {}
}
`,
		"other.tf": `terraform { required_version = ">= 1.5, < 2.0" }`,
	})
	got := tfConstraints(tfSources(dir))
	if len(got) != 2 || got[0] != ">= 1.5, < 2.0" || got[1] != "~> 1.7.0" {
		t.Errorf("constraints = %q", got)
	}
}

func TestTerraformChecksReportVersions(t *testing.T) {
	noCloudEnv(t)
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.tf": "terraform {\n  required_version = \">= 1.6\"\n}\n"})

	fakeTools(t, map[string]string{"terraform": "Terraform v1.7.5\non darwin_arm64"})
	ck := stackFor(findStack("terraform"), dir, "")
	got := evalCheck(ck[0], true)
	if !got.OK || got.Detail != "1.7.5" || got.Name != "terraform" {
		t.Errorf("new enough: %+v", got)
	}

	fakeTools(t, map[string]string{"terraform": "Terraform v1.5.7"})
	got = evalCheck(stackFor(findStack("terraform"), dir, "")[0], true)
	if got.OK || got.Status != "too old" || got.Detail != "1.5.7 (needs >= 1.6)" {
		t.Errorf("too old: %+v", got)
	}

	// Too complex to evaluate: not a failure, and the constraint is shown.
	writeFiles(t, dir, map[string]string{"main.tf": "terraform {\n  required_version = \">= 1.6 || < 1.0\"\n}\n"})
	got = evalCheck(stackFor(findStack("terraform"), dir, "")[0], true)
	if !got.OK || got.Detail != "1.5.7 (wants >= 1.6 || < 1.0)" {
		t.Errorf("complex constraint: %+v", got)
	}

	// A version file wins over nothing, and "latest" says nothing.
	writeFiles(t, dir, map[string]string{"main.tf": "", ".terraform-version": "1.9.0\n"})
	if c := terraformChecks(dir, "")[0]; c.Min != "1.9.0" {
		t.Errorf(".terraform-version: min = %q", c.Min)
	}
	writeFiles(t, dir, map[string]string{".terraform-version": "latest\n"})
	if c := terraformChecks(dir, "")[0]; c.Min != "" {
		t.Errorf("latest should not set a minimum, got %q", c.Min)
	}

	// Missing tool.
	fakeTools(t, map[string]string{})
	got = evalCheck(stackFor(findStack("terraform"), dir, "")[0], true)
	if got.OK || got.Status != "missing" {
		t.Errorf("missing: %+v", got)
	}
}

func TestTerraformInitAndLockChecks(t *testing.T) {
	noCloudEnv(t)
	fakeTools(t, map[string]string{"terraform": "Terraform v1.7.5"})
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.tf": "# empty", "infra/main.tf": "# empty"})

	for _, rel := range []string{"", "infra"} {
		checks := stackFor(findStack("terraform"), dir, rel)
		wantFix := "terraform init -input=false"
		prefix := ""
		if rel != "" {
			wantFix, prefix = "cd infra && "+wantFix, "infra/"
		}
		for _, name := range []string{".terraform", ".terraform.lock.hcl"} {
			ck := tfCheckByLabel(checks, prefix+name)
			if ck == nil {
				t.Fatalf("%s: no %s check in %+v", rel, name, checks)
			}
			got := evalCheck(*ck, true)
			if got.OK || got.Status != "missing" || got.Fix != wantFix {
				t.Errorf("%s %s: %+v", rel, name, got)
			}
		}
		// The only commands a terraform stack ever offers: init, nothing else.
		for _, ck := range checks {
			for _, cmd := range ck.Install {
				if !strings.HasSuffix(cmd, " init -input=false") {
					t.Errorf("unexpected command offered: %q", cmd)
				}
			}
			if ck.Run != "" {
				t.Errorf("a terraform check must not run commands: %+v", ck)
			}
		}
	}

	// Once initialised, both checks pass.
	writeFiles(t, dir, map[string]string{".terraform/x": "", ".terraform.lock.hcl": "# lock"})
	checks := stackFor(findStack("terraform"), dir, "")
	for _, name := range []string{".terraform", ".terraform.lock.hcl"} {
		if got := evalCheck(*tfCheckByLabel(checks, name), true); !got.OK {
			t.Errorf("%s should pass: %+v", name, got)
		}
	}
}

func TestTerraformPrefersTofu(t *testing.T) {
	noCloudEnv(t)
	both := map[string]string{"terraform": "Terraform v1.7.5", "tofu": "OpenTofu v1.8.1"}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.tf": ""})

	fakeTools(t, both)
	if tool, _ := tfPickTool(dir); tool != "terraform" {
		t.Errorf("default should be terraform, got %s", tool)
	}

	// .opentofu-version asks for tofu.
	writeFiles(t, dir, map[string]string{".opentofu-version": "1.8.1\n"})
	tool, note := tfPickTool(dir)
	if tool != "tofu" || !strings.Contains(note, ".opentofu-version") {
		t.Errorf("tool=%s note=%q", tool, note)
	}
	checks := terraformChecks(dir, "")
	if checks[0].Tool != "tofu" || checks[0].Min != "1.8.1" {
		t.Errorf("checks[0] = %+v", checks[0])
	}
	got := evalCheck(checks[0], true)
	if got.Name != "tofu" || !got.OK || !strings.Contains(got.Detail, "1.8.1") || !strings.Contains(got.Detail, "OpenTofu") {
		t.Errorf("reported %+v", got)
	}
	if checks[1].Install.For("linux") != "tofu init -input=false" {
		t.Errorf("fix should use tofu: %+v", checks[1].Install)
	}
	os.Remove(filepath.Join(dir, ".opentofu-version"))

	// A folder that tofu initialised.
	writeFiles(t, dir, map[string]string{".terraform.lock.hcl": `provider "registry.opentofu.org/hashicorp/aws" {}`})
	if tool, _ := tfPickTool(dir); tool != "tofu" {
		t.Errorf("a tofu lock file should pick tofu, got %s", tool)
	}
	os.Remove(filepath.Join(dir, ".terraform.lock.hcl"))
	writeFiles(t, dir, map[string]string{".terraform/providers/registry.opentofu.org/hashicorp/aws/x": ""})
	if tool, _ := tfPickTool(dir); tool != "tofu" {
		t.Errorf("a tofu providers folder should pick tofu, got %s", tool)
	}
	os.RemoveAll(filepath.Join(dir, ".terraform"))

	// Only tofu installed: fall back to it. Only terraform: plain terraform.
	fakeTools(t, map[string]string{"tofu": "OpenTofu v1.8.1"})
	if tool, note := tfPickTool(dir); tool != "tofu" || !strings.Contains(note, "terraform is not installed") {
		t.Errorf("fallback: %s %q", tool, note)
	}
	fakeTools(t, map[string]string{})
	if tool, _ := tfPickTool(dir); tool != "terraform" {
		t.Errorf("nothing installed should ask for terraform, got %s", tool)
	}
}

func TestTerraformCredentialChecks(t *testing.T) {
	home := noCloudEnv(t)
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"main.tf": `
terraform {
  backend "s3" { bucket = "state" }
  required_providers {
    azurerm = { source = "hashicorp/azurerm" }
  }
}
provider "google" { project = "p" }
`,
	})
	fakeTools(t, map[string]string{"terraform": "Terraform v1.7.5"})
	checks := stackFor(findStack("terraform"), dir, "")
	aws, az, gcp := tfCheckByLabel(checks, "AWS credentials"), tfCheckByLabel(checks, "Azure credentials"), tfCheckByLabel(checks, "Google Cloud credentials")
	if aws == nil || az == nil || gcp == nil {
		t.Fatalf("expected three credential checks: %+v", checks)
	}
	for _, ck := range []*core.DoctorCheck{aws, az, gcp} {
		got := evalCheck(*ck, true)
		if got.OK || got.Detail != "not found" || got.Fix != "" {
			t.Errorf("%s with nothing set: %+v", ck.Name, got)
		}
	}

	t.Setenv("AWS_PROFILE", "SECRET-VALUE-MUST-NOT-APPEAR")
	got := evalCheck(*aws, true)
	if !got.OK || got.Detail != "found" || strings.Contains(got.Detail+got.Name+got.Why, "SECRET") {
		t.Errorf("aws via env: %+v", got)
	}
	os.Unsetenv("AWS_PROFILE")
	writeFiles(t, home, map[string]string{".azure/azureProfile.json": "{}", ".config/gcloud/application_default_credentials.json": "{}"})
	if got := evalCheck(*az, true); !got.OK {
		t.Errorf("azure via profile file: %+v", got)
	}
	if got := evalCheck(*gcp, true); !got.OK {
		t.Errorf("gcp via adc file: %+v", got)
	}

	// No cloud in the files, no credential check.
	plain := t.TempDir()
	writeFiles(t, plain, map[string]string{"main.tf": `resource "null_resource" "x" {}`})
	for _, ck := range stackFor(findStack("terraform"), plain, "") {
		if strings.Contains(ck.Label(), "credentials") {
			t.Errorf("unexpected %s", ck.Label())
		}
	}
	// Comments do not count.
	writeFiles(t, plain, map[string]string{"main.tf": "# provider \"aws\" {}\n/* backend \"s3\" {} */\n"})
	for _, ck := range stackFor(findStack("terraform"), plain, "") {
		if strings.Contains(ck.Label(), "credentials") {
			t.Errorf("commented-out cloud found: %s", ck.Label())
		}
	}
}

func TestDoctorTerraformEndToEnd(t *testing.T) {
	noCloudEnv(t)
	fakeTools(t, map[string]string{"terraform": "Terraform v1.7.5"})
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.tf": "terraform {\n  required_version = \"~> 1.7.0\"\n}\n"})
	t.Setenv("ZX_CONFIG", filepath.Join(t.TempDir(), "zxcli.json"))
	old := workDir
	workDir = func() (string, error) { return dir, nil }
	t.Cleanup(func() { workDir = old })

	out, _, err := run(t, "", "doctor", "terraform")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Stack: terraform", "terraform", "1.7.5", ".terraform  ", "terraform init -input=false"} {
		if !strings.Contains(out, want) {
			t.Errorf("output is missing %q:\n%s", want, out)
		}
	}
	for _, bad := range []string{"plan", "apply", "destroy"} {
		if strings.Contains(out, "terraform "+bad) {
			t.Errorf("doctor must never mention terraform %s:\n%s", bad, out)
		}
	}
	out, _, _ = run(t, "", "doctor", "--list")
	if !strings.Contains(out, "terraform") {
		t.Errorf("--list should show terraform:\n%s", out)
	}
}

func TestBuiltinFixKnowsTerraformAndTofu(t *testing.T) {
	fakeTools(t, map[string]string{"brew": "x", "winget": "x"})
	if i, _ := BuiltinFix("terraform", "darwin"); i != "brew install hashicorp/tap/terraform" {
		t.Errorf("darwin terraform: %q", i)
	}
	if i, _ := BuiltinFix("tofu", "darwin"); i != "brew install opentofu" {
		t.Errorf("darwin tofu: %q", i)
	}
	if i, _ := BuiltinFix("terraform", "windows"); i != "winget install -e --id Hashicorp.Terraform" {
		t.Errorf("windows terraform: %q", i)
	}
	if i, _ := BuiltinFix("tofu", "windows"); i != "winget install -e --id OpenTofu.Tofu" {
		t.Errorf("windows tofu: %q", i)
	}
}
