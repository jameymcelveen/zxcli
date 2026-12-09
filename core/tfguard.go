package core

import (
	"encoding/base64"
	"regexp"
	"strconv"
	"strings"
)

// Terraform support in zx is doctor-only. These helpers keep AI away from it:
// they find Terraform commands in anything an AI wrote, and Terraform files
// in anything that might be sent to an AI.

// TerraformRefusal is what zx prints when an AI path touches Terraform.
const TerraformRefusal = "zx does not let AI write or run Terraform commands. Terraform support in zx is doctor-only: zx doctor checks your setup and zx tfplan summarises a plan you made yourself."

// strongTerraformNames are matched anywhere in the text, so wrappers and
// images such as "hashicorp/terraform", "tfenv exec" or "terraform.exe" all
// count. They are specific enough to make false alarms rare.
var strongTerraformNames = []string{"terraform", "terragrunt", "opentofu", "tfenv", "tgenv", "tofuenv", "tfswitch"}

var (
	continuation = regexp.MustCompile("(?:\\\\|`|\\^)\\r?\\n")
	hexEscape    = regexp.MustCompile(`(?i)\\x([0-9a-f]{2})`)
	octEscape    = regexp.MustCompile(`\\([0-7]{3})`)
	uniEscape    = regexp.MustCompile(`(?i)\\u([0-9a-f]{4})`)
	b64Token     = regexp.MustCompile(`[A-Za-z0-9+/]{8,}={0,2}`)
	nonWord      = regexp.MustCompile(`[^a-z0-9]+`)
	cmdSplit     = regexp.MustCompile("[;&|\\n\\r(){}`<>]|\\$\\(")
	envAssign    = regexp.MustCompile(`^[a-z_][a-z0-9_]*=`)
)

// decodeEscapes turns \x74, \u0074 and \164 into the letters they stand for.
func decodeEscapes(t string) string {
	dec := func(skip, base int) func(string) string {
		return func(m string) string {
			n, err := strconv.ParseInt(m[skip:], base, 32)
			if err != nil {
				return m
			}
			return string(rune(n))
		}
	}
	t = hexEscape.ReplaceAllStringFunc(t, dec(2, 16))
	t = uniEscape.ReplaceAllStringFunc(t, dec(2, 16))
	return octEscape.ReplaceAllStringFunc(t, dec(1, 8))
}

// normalizeShell lowercases text and undoes the usual tricks for hiding a
// word: line continuations, quotes inside a word ("terra""form"), backslashes,
// carets and backticks, and \x74 \164 \u0074 escapes. With keepBackticks the
// backticks stay, so command substitutions can still be told apart.
func normalizeShell(text string, keepBackticks bool) string {
	t := strings.ToLower(decodeEscapes(continuation.ReplaceAllString(text, "")))
	drop := []string{"'", "", `"`, "", `\`, "", "^", ""}
	if !keepBackticks {
		drop = append(drop, "`", "")
	}
	return strings.NewReplacer(drop...).Replace(t)
}

func hasStrongName(t string) bool {
	for _, n := range strongTerraformNames {
		if strings.Contains(t, n) {
			return true
		}
	}
	return false
}

var commandWrappers = map[string]bool{
	"command": true, "exec": true, "sudo": true, "env": true, "nohup": true, "time": true, "builtin": true,
	"nice": true, "xargs": true, "then": true, "do": true, "else": true, "!": true, "doas": true, "watch": true,
	"timeout": true, "call": true, "start": true,
}

// commandName returns the program a command segment runs, skipping env
// assignments, wrapper words and their options.
func commandName(segment string) string {
	for _, f := range strings.Fields(segment) {
		if envAssign.MatchString(f) || commandWrappers[f] || strings.HasPrefix(f, "-") {
			continue
		}
		f = strings.ReplaceAll(f, `\`, "/")
		if i := strings.LastIndex(f, "/"); i >= 0 {
			f = f[i+1:]
		}
		for _, ext := range []string{".exe", ".cmd", ".bat", ".ps1", ".com"} {
			f = strings.TrimSuffix(f, ext)
		}
		return f
	}
	return ""
}

// MentionsTerraform reports whether text (a script, an alias or a request)
// invokes or names terraform, tofu or terragrunt, directly or through a
// wrapper. It reads across pipes, &&, ;, subshells, backticks and line
// continuations, and is not fooled by quotes, escapes, an absolute path,
// "command terraform", env prefixes or upper case.
//
// It is a guard, not a proof: it cannot see a name that is assembled while
// the script runs, such as a=terra; b=form; $a$b apply.
func MentionsTerraform(text string) bool {
	norm := normalizeShell(text, false)
	if hasStrongName(norm) {
		return true
	}
	// Whole words that are too short to match inside other words.
	for _, w := range nonWord.Split(norm, -1) {
		if w == "tofu" {
			return true
		}
	}
	// "tf" and "tg" are common aliases: only when they are the command.
	for _, seg := range cmdSplit.Split(normalizeShell(text, true), -1) {
		switch commandName(seg) {
		case "tf", "tg", "tofu":
			return true
		}
	}
	// Names hidden in base64 text.
	for _, tok := range b64Token.FindAllString(text, -1) {
		for off := 0; off < 4 && off < len(tok); off++ {
			s := strings.TrimRight(tok[off:], "=")
			s = s[:len(s)/4*4]
			if s == "" {
				continue
			}
			if data, err := base64.StdEncoding.DecodeString(s); err == nil && hasStrongName(strings.ToLower(string(data))) {
				return true
			}
		}
	}
	return false
}

var terraformLine = regexp.MustCompile(`(?i)terraform|terragrunt|opentofu|\btofu\b|\btfenv\b|\.tf\b|\.tfvars|\.tfstate|\.tfplan`)

// WithholdTerraformLines drops every line that mentions Terraform, so the
// rest of a file can be sent to an AI.
func WithholdTerraformLines(text string) string {
	lines := strings.Split(text, "\n")
	out := lines[:0]
	for _, l := range lines {
		if !terraformLine.MatchString(l) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// MentionsTerraformMaterial reports whether text names Terraform files or
// tools. It is the last check before a prompt leaves the machine.
func MentionsTerraformMaterial(text string) bool {
	return terraformLine.MatchString(text) || MentionsTerraform(text)
}

// IsTerraformMaterial reports whether a path is a Terraform file that must
// never be sent to an AI: *.tf, *.tf.json, *.tfvars, *.tfvars.json,
// *.tfstate, *.tfstate.*, anything under .terraform, .terraform.lock.hcl,
// terragrunt.hcl and plan files. It is case-insensitive.
func IsTerraformMaterial(path string) bool {
	p := strings.ToLower(strings.ReplaceAll(path, `\`, "/"))
	parts := strings.Split(strings.Trim(p, "/"), "/")
	for _, part := range parts {
		switch part {
		case ".terraform", ".terraform.d", ".terragrunt-cache", ".terragrunt":
			return true
		}
	}
	base := parts[len(parts)-1]
	switch base {
	case ".terraform.lock.hcl", "terragrunt.hcl", "terragrunt.hcl.json", "tfplan", ".terraformrc", "terraform.rc",
		".terraform-version", ".opentofu-version":
		return true
	}
	for _, suffix := range []string{".tf", ".tf.json", ".tfvars", ".tfvars.json", ".tfstate", ".tfplan", ".tfplan.json"} {
		if strings.HasSuffix(base, suffix) {
			return true
		}
	}
	return strings.Contains(base, ".tfstate.") || strings.HasPrefix(base, "tfplan.")
}

// TerraformGitExcludes are git pathspecs that leave Terraform material out of
// a diff.
var TerraformGitExcludes = []string{
	":(exclude,glob,icase)**/*.tf", ":(exclude,glob,icase)**/*.tf.json",
	":(exclude,glob,icase)**/*.tfvars", ":(exclude,glob,icase)**/*.tfvars.json",
	":(exclude,glob,icase)**/*.tfstate", ":(exclude,glob,icase)**/*.tfstate.*",
	":(exclude,glob,icase)**/.terraform/**", ":(exclude,glob,icase)**/.terraform.lock.hcl",
	":(exclude,glob,icase)**/terragrunt.hcl", ":(exclude,glob,icase)**/.terragrunt-cache/**",
	":(exclude,glob,icase)**/*.tfplan", ":(exclude,glob,icase)**/tfplan", ":(exclude,glob,icase)**/tfplan.*",
}
