package core

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestMentionsTerraformCatches(t *testing.T) {
	bad := []string{
		"terraform apply",
		"terraform",
		"TERRAFORM.EXE apply",
		"& 'C:\\Program Files\\Terraform\\terraform.exe' plan",
		"C:\\tools\\TERRAFORM.exe destroy",
		"Start-Process terraform -ArgumentList apply",
		"/usr/local/bin/terraform apply -auto-approve",
		"command terraform apply",
		"exec terraform plan",
		"sudo -E terraform apply",
		"env TF_LOG=debug terraform plan",
		"TF_VAR_x=1 AWS_PROFILE=prod terraform apply",
		"FOO=bar BAZ=\"a b\" terraform apply",
		"cd infra && terraform init",
		"cd infra; terraform init",
		"cat plan | terraform show -json -",
		"echo hi || terraform destroy",
		"echo hi\nterraform apply",
		"(cd infra && terraform apply)",
		"$(terraform output -raw x)",
		"x=`terraform output x`",
		"ter\\\nraform apply",
		"terra\\\r\nform apply",
		"ter\"\"raform apply",
		"'terraform' apply",
		"\"terraform\" apply",
		"t\"e\"rra'f'orm apply",
		"ter\\raform apply",
		"ter`raform apply",
		"ter^raform apply",
		"$'\\x74erraform' apply",
		"$'\\164erraform' apply",
		"terraf\\u006frm apply",
		"tfenv exec apply",
		"tfenv install 1.7.5",
		"tgenv use 0.55",
		"tfswitch 1.7.0",
		"terragrunt run-all apply",
		"tofu apply",
		"TOFU plan",
		"tofu",
		"opentofu plan",
		"tofuenv install",
		"docker run -it hashicorp/terraform:1.7 apply",
		"docker run --rm -v $PWD:/w -w /w ghcr.io/opentofu/opentofu:latest apply",
		"npx terraform apply",
		"xargs -n1 terraform apply",
		"find . -name '*.tf' -execdir terraform fmt {} \\;",
		"tf apply",
		"TF apply -auto-approve",
		"/usr/bin/tf plan",
		"echo go; tg run-all apply",
		"nohup tf apply &",
		"os.system('terraform apply')",
		"subprocess.run([\"terraform\", \"apply\"])",
		"execSync('terraform apply')",
		"spawn('tofu', ['apply'])",
		"sh -c \"cd x && terraform apply\"",
		"bash -c 'terraform apply'",
		"echo " + base64.StdEncoding.EncodeToString([]byte("terraform apply")) + " | base64 -d | sh",
		"echo x" + base64.StdEncoding.EncodeToString([]byte("run terraform apply now")) + " | base64 -d | sh",
		"brew install terraform",
		"make terraform-apply",
	}
	for _, text := range bad {
		if !MentionsTerraform(text) {
			t.Errorf("should have been caught: %q", text)
		}
	}
}

func TestMentionsTerraformLeavesOrdinaryScriptsAlone(t *testing.T) {
	ok := []string{
		"#!/bin/sh\nset -eu\necho renaming\nfor f in *.jpeg; do mv \"$f\" \"${f%.jpeg}.jpg\"; done\n",
		"git status -sb && git log -n 3",
		"docker compose up -d db",
		"kubectl get pods",
		"npm ci && npm test",
		"echo \"tftp server\"",
		"cat notes.txt | grep -i tf-idf",
		"python3 -c 'print(1)'",
		"curl -s https://api.ipify.org",
		"cp a.txt b.txt # copy the stuff",
		"",
	}
	for _, text := range ok {
		if MentionsTerraform(text) {
			t.Errorf("false alarm: %q", text)
		}
	}
}

func TestIsTerraformMaterial(t *testing.T) {
	yes := []string{
		"main.tf", "infra/vars.tf", "MAIN.TF", "main.tf.json", "prod.tfvars", "prod.auto.tfvars", "prod.tfvars.json",
		"terraform.tfstate", "terraform.tfstate.backup", "x.tfstate.123", ".terraform/providers/x", ".terraform", "infra/.terraform/modules/m.json",
		".terraform.lock.hcl", "infra\\.terraform.lock.hcl", "terragrunt.hcl", "live/prod/terragrunt.hcl", "plan.tfplan", "tfplan", "tfplan.json",
		".terragrunt-cache/x", ".terraform-version", ".opentofu-version", ".terraformrc",
	}
	for _, p := range yes {
		if !IsTerraformMaterial(p) {
			t.Errorf("%q should be Terraform material", p)
		}
	}
	no := []string{"README.md", "main.go", "Makefile", "package.json", "tf.txt", "notes/terraforming-mars.md", "stuff.tfx", "src/tfplanner.go"}
	for _, p := range no {
		if IsTerraformMaterial(p) {
			t.Errorf("%q should not be Terraform material", p)
		}
	}
}

func TestWithholdTerraformLines(t *testing.T) {
	in := "build:\n\tgo build\n\nplan:\n\tterraform plan -var-file=prod.tfvars\n\tcp main.tf out\nlint:\n\tgolangci-lint run\n"
	got := WithholdTerraformLines(in)
	if strings.Contains(strings.ToLower(got), "terraform") || strings.Contains(got, "tfvars") || strings.Contains(got, "main.tf") {
		t.Errorf("not withheld:\n%s", got)
	}
	if !strings.Contains(got, "go build") || !strings.Contains(got, "golangci-lint") {
		t.Errorf("other lines should stay:\n%s", got)
	}
}

func TestTerraformRefusalWording(t *testing.T) {
	want := "zx does not let AI write or run Terraform commands. Terraform support in zx is doctor-only: zx doctor checks your setup and zx tfplan summarises a plan you made yourself."
	if TerraformRefusal != want {
		t.Errorf("refusal text changed: %q", TerraformRefusal)
	}
}
