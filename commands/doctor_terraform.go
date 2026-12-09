package commands

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/jameymcelveen/zxcli/core"
)

// The terraform stack is doctor-only. It looks at a folder and at this
// machine and reports. It never plans, applies, destroys, imports or touches
// state, and it contains no AI calls. The one command it ever offers to run
// is "<tool> init -input=false".

// detectTerraform says which .tf file makes a folder a Terraform folder.
func detectTerraform(dir string) string {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".tf") {
			return e.Name()
		}
	}
	return ""
}

// tfSources reads every *.tf file in dir with its comments removed.
func tfSources(dir string) []string {
	var out []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".tf") {
			if text := readText(dir, e.Name()); text != "" {
				out = append(out, stripTFComments(text))
			}
		}
	}
	return out
}

// stripTFComments removes #, // and /* */ comments, leaving strings alone.
func stripTFComments(in string) string {
	var b strings.Builder
	inStr := false
	for i := 0; i < len(in); i++ {
		c := in[i]
		switch {
		case inStr:
			b.WriteByte(c)
			if c == '\\' && i+1 < len(in) {
				i++
				b.WriteByte(in[i])
			} else if c == '"' || c == '\n' {
				inStr = false
			}
		case c == '"':
			inStr = true
			b.WriteByte(c)
		case c == '#' || (c == '/' && i+1 < len(in) && in[i+1] == '/'):
			for i < len(in) && in[i] != '\n' {
				i++
			}
			b.WriteByte('\n')
		case c == '/' && i+1 < len(in) && in[i+1] == '*':
			i += 2
			for i+1 < len(in) && !(in[i] == '*' && in[i+1] == '/') {
				i++
			}
			i++
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

var tfBlockStart = regexp.MustCompile(`(?m)^\s*terraform\s*\{`)

// tfBlocks returns the inside of every terraform { ... } block in text.
func tfBlocks(text string) []string {
	var out []string
	for _, loc := range tfBlockStart.FindAllStringIndex(text, -1) {
		start := loc[1]
		depth, inStr := 1, false
		for i := start; i < len(text); i++ {
			c := text[i]
			switch {
			case inStr:
				if c == '\\' {
					i++
				} else if c == '"' || c == '\n' {
					inStr = false
				}
			case c == '"':
				inStr = true
			case c == '{':
				depth++
			case c == '}':
				depth--
				if depth == 0 {
					out = append(out, text[start:i])
					i = len(text)
				}
			}
		}
	}
	return out
}

var tfRequiredVersion = regexp.MustCompile(`\brequired_version\s*=\s*"([^"]*)"`)

// tfConstraints lists the required_version strings the .tf files declare.
func tfConstraints(sources []string) []string {
	var out []string
	for _, src := range sources {
		for _, block := range tfBlocks(src) {
			for _, m := range tfRequiredVersion.FindAllStringSubmatch(block, -1) {
				if s := strings.TrimSpace(m[1]); s != "" {
					out = append(out, s)
				}
			}
		}
	}
	return out
}

var tfPinFile = regexp.MustCompile(`^v?\d+(?:\.\d+){0,2}(?:[-+][0-9A-Za-z.-]+)?$`)

// tfPinned reads a .terraform-version or .opentofu-version file. The tool's
// own file wins. A pin such as "latest" says nothing, so it is skipped.
func tfPinned(dir, tool string) string {
	files := []string{".terraform-version", ".opentofu-version"}
	if tool == "tofu" {
		files = []string{".opentofu-version", ".terraform-version"}
	}
	for _, f := range files {
		if line := firstLineOf(readText(dir, f)); tfPinFile.MatchString(line) {
			return strings.TrimPrefix(line, "v")
		}
	}
	return ""
}

// tfPrefersTofu says whether the folder asks for OpenTofu, and why.
func tfPrefersTofu(dir string) (bool, string) {
	if ifFile(dir, ".opentofu-version") != "" {
		return true, ".opentofu-version"
	}
	if strings.Contains(readText(dir, ".terraform.lock.hcl"), "registry.opentofu.org") {
		return true, "initialised by tofu"
	}
	if st, err := os.Stat(filepath.Join(dir, ".terraform", "providers", "registry.opentofu.org")); err == nil && st.IsDir() {
		return true, "initialised by tofu"
	}
	return false, ""
}

// tfPickTool chooses terraform or tofu and says why when it is not the plain
// default. A project that asks for tofu gets tofu. Otherwise terraform, or
// tofu when that is the only one installed.
func tfPickTool(dir string) (tool, note string) {
	has := func(name string) bool { _, err := doctorLookPath(name); return err == nil }
	if prefer, why := tfPrefersTofu(dir); prefer {
		return "tofu", "OpenTofu, " + why
	}
	if !has("terraform") && has("tofu") {
		return "tofu", "OpenTofu, terraform is not installed"
	}
	return "terraform", ""
}

// ---------------------------------------------------------------- versions

type tfClause struct {
	op  string
	ver []int
}

var tfClauseRe = regexp.MustCompile(`^(=|!=|>=|<=|>|<|~>)?\s*v?(\d+(?:\.\d+){0,2})(?:-[0-9A-Za-z.-]+)?$`)

// parseTFConstraint reads ">= 1.5, < 2.0" style text. ok is false for
// anything it does not fully understand.
func parseTFConstraint(s string) ([]tfClause, bool) {
	var out []tfClause
	for _, part := range strings.Split(s, ",") {
		m := tfClauseRe.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil {
			return nil, false
		}
		op := m[1]
		if op == "" {
			op = "="
		}
		var ver []int
		for _, n := range strings.Split(m[2], ".") {
			v, _ := strconv.Atoi(n)
			ver = append(ver, v)
		}
		out = append(out, tfClause{op, ver})
	}
	return out, len(out) > 0
}

func cmpVer(a, b []int) int {
	for i := 0; i < 3; i++ {
		x, y := 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Results of checking a version against a constraint.
const (
	tfPass    = "pass"
	tfLow     = "low"     // the installed version is older than allowed
	tfHigh    = "high"    // newer than allowed
	tfUnknown = "unknown" // the constraint is too complex to evaluate
)

var tfInstalled = regexp.MustCompile(`^(\d+)\.(\d+)(?:\.(\d+))?`)

// evalTFConstraint checks an installed version against every constraint.
func evalTFConstraint(installed string, constraints []string) string {
	m := tfInstalled.FindStringSubmatch(installed)
	if m == nil {
		return tfUnknown
	}
	have := []int{}
	for _, s := range m[1:] {
		n, _ := strconv.Atoi(s)
		have = append(have, n)
	}
	result := tfPass
	for _, text := range constraints {
		clauses, ok := parseTFConstraint(text)
		if !ok {
			return tfUnknown
		}
		for _, cl := range clauses {
			c := cmpVer(have, cl.ver)
			bad := ""
			switch cl.op {
			case "=":
				if c < 0 {
					bad = tfLow
				} else if c > 0 {
					bad = tfHigh
				}
			case "!=":
				if c == 0 {
					bad = tfHigh
				}
			case ">=":
				if c < 0 {
					bad = tfLow
				}
			case ">":
				if c <= 0 {
					bad = tfLow
				}
			case "<=":
				if c > 0 {
					bad = tfHigh
				}
			case "<":
				if c >= 0 {
					bad = tfHigh
				}
			case "~>":
				upper := append([]int{}, cl.ver...)
				if len(upper) == 1 {
					upper[0]++
				} else {
					upper = upper[:len(upper)-1]
					upper[len(upper)-1]++
				}
				if c < 0 {
					bad = tfLow
				} else if cmpVer(have, upper) >= 0 {
					bad = tfHigh
				}
			}
			if bad != "" && result == tfPass {
				result = bad
			}
		}
	}
	return result
}

// ------------------------------------------------------------- credentials

var (
	tfBackendRe  = regexp.MustCompile(`\bbackend\s+"(s3|azurerm|gcs)"`)
	tfProviderRe = regexp.MustCompile(`(?m)^\s*provider\s+"(aws|azurerm|google|google-beta)"`)
	tfSourceRe   = regexp.MustCompile(`\bsource\s*=\s*"(?:[\w.:-]+/)*(?:hashicorp|opentofu)/(aws|azurerm|google|google-beta)"`)
)

// tfClouds lists the clouds the .tf files talk to, in a steady order.
func tfClouds(sources []string) []string {
	seen := map[string]bool{}
	for _, src := range sources {
		for _, m := range tfBackendRe.FindAllStringSubmatch(src, -1) {
			seen[map[string]string{"s3": "aws", "azurerm": "azure", "gcs": "gcp"}[m[1]]] = true
		}
		for _, re := range []*regexp.Regexp{tfProviderRe, tfSourceRe} {
			for _, m := range re.FindAllStringSubmatch(src, -1) {
				seen[map[string]string{"aws": "aws", "azurerm": "azure", "google": "gcp", "google-beta": "gcp"}[m[1]]] = true
			}
		}
	}
	var out []string
	for _, c := range []string{"aws", "azure", "gcp"} {
		if seen[c] {
			out = append(out, c)
		}
	}
	return out
}

// envSet reports whether any of the variables exists. It never uses the value.
func envSet(names ...string) bool {
	for _, n := range names {
		if _, ok := os.LookupEnv(n); ok {
			return true
		}
	}
	return false
}

// anyFile reports whether any of the paths exists.
func anyFile(paths ...string) bool {
	for _, p := range paths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

func homeJoin(parts ...string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(append([]string{home}, parts...)...)
}

// The credential tests only ask whether the usual environment variables or
// profile files exist. They never read, print or send a value or a file.

func awsCredentialsFound() bool {
	if envSet("AWS_ACCESS_KEY_ID", "AWS_PROFILE", "AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "AWS_CONTAINER_CREDENTIALS_FULL_URI", "AWS_ROLE_ARN") {
		return true
	}
	return anyFile(os.Getenv("AWS_SHARED_CREDENTIALS_FILE"), os.Getenv("AWS_CONFIG_FILE"), homeJoin(".aws", "credentials"), homeJoin(".aws", "config"))
}

func azureCredentialsFound() bool {
	if envSet("ARM_CLIENT_ID", "ARM_USE_MSI", "ARM_USE_OIDC", "ARM_ACCESS_KEY", "ARM_SAS_TOKEN", "ARM_OIDC_TOKEN", "AZURE_CLIENT_ID") {
		return true
	}
	dir := os.Getenv("AZURE_CONFIG_DIR")
	if dir == "" {
		dir = homeJoin(".azure")
	}
	return dir != "" && anyFile(filepath.Join(dir, "azureProfile.json"), filepath.Join(dir, "msal_token_cache.json"), filepath.Join(dir, "accessTokens.json"))
}

func gcpCredentialsFound() bool {
	if envSet("GOOGLE_APPLICATION_CREDENTIALS", "GOOGLE_CREDENTIALS", "GOOGLE_OAUTH_ACCESS_TOKEN", "GOOGLE_BACKEND_CREDENTIALS") {
		return true
	}
	dir := os.Getenv("CLOUDSDK_CONFIG")
	if dir == "" {
		dir = homeJoin(".config", "gcloud")
	}
	return dir != "" && anyFile(filepath.Join(dir, "application_default_credentials.json"))
}

func credentialCheck(cloud string) core.DoctorCheck {
	name, found, why := "", awsCredentialsFound, ""
	switch cloud {
	case "aws":
		name, found, why = "AWS credentials", awsCredentialsFound, "looks for AWS_* variables or ~/.aws files; instance roles are not checked"
	case "azure":
		name, found, why = "Azure credentials", azureCredentialsFound, "looks for ARM_* variables or ~/.azure files; managed identity is not checked"
	default:
		name, found, why = "Google Cloud credentials", gcpCredentialsFound, "looks for GOOGLE_* variables or gcloud's application default file"
	}
	return core.DoctorCheck{Name: name, Why: why, Test: func() (bool, string) {
		if found() {
			return true, "found"
		}
		return false, "not found"
	}}
}

// ------------------------------------------------------------------ checks

func terraformChecks(dir, rel string) []core.DoctorCheck {
	tool, note := tfPickTool(dir)
	sources := tfSources(dir)
	tc := core.DoctorCheck{Tool: tool, Note: note}
	if cons := tfConstraints(sources); len(cons) > 0 {
		tc.Constraint = strings.Join(cons, ", ")
	}
	if tc.Constraint == "" {
		tc.Min = tfPinned(dir, tool)
	} else if pin := tfPinned(dir, tool); pin != "" {
		tc.Min = pin
	}
	if tool == "tofu" {
		tc.Why = "install guide: https://opentofu.org/docs/intro/install/"
	} else {
		tc.Why = "install guide: https://developer.hashicorp.com/terraform/install"
	}
	initCmd := tool + " init -input=false"
	checks := []core.DoctorCheck{
		tc,
		fileCheck(rel, ".terraform", ".terraform", initCmd),
		fileCheck(rel, ".terraform.lock.hcl", ".terraform.lock.hcl", initCmd),
	}
	for _, cloud := range tfClouds(sources) {
		checks = append(checks, credentialCheck(cloud))
	}
	return checks
}
