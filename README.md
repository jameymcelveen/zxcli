# zx

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="site/zx-logo-dark.svg"><img src="site/zx-logo-light.svg" alt="zx" width="200"></picture></p>

**One CLI to rule them all.**

<details><summary>The poem</summary>

> *A stack of tools you must install,*  
> *Before a line of code can fall,*  
> *In this land of script-file sprawl,*  
> *One CLI takes that call:*  
> *One tool to rule them all,*  
> *One tool to find them,*  
> *zx will tame your daily crawl—*  
> *And with this tool, you bind them.*

</details>

**Clone a project. Run one command. Your machine is ready.**

```console
$ zx doctor --discover
Looked at ~/dev/shop
Found:
  laravel       composer.json requires laravel/framework
  react (web/)  package.json lists react
  docker        docker-compose.yml

Stack: laravel
ok       php       8.4.1    /usr/local/bin/php
ok       composer  2.8.3    /usr/local/bin/composer
missing  vendor    not found
missing  .env      not found

Stack: react
ok       node      22.11.0  /usr/local/bin/node
missing  web/node_modules  not found

Suggested by AI
missing  redis-server  not installed  (docker-compose.yml runs redis)

5 of 12 checks need attention
$ zx doctor --fix        # shows every command, asks once, installs, checks again
```

`zx doctor` knows 17 stacks: .NET, React, Next.js, Vue, Angular, Node, Laravel, PHP, Python, Go, Rust, Java, Ruby, Rails, Terraform, Docker and make. Name a stack (`zx doctor laravel`) or let zx look at the folder (`zx doctor --discover`).

zx is also a pluggable command-line toolbox for everyday developer chores. One small binary, no runtime, no dependencies.

```console
$ zx guid
3f2b8c1e-9d47-4a6b-8e21-5c0f7a9d1b34

$ zx guid --copy          # any command can put its output on the clipboard
$ zx now 1700000000       # epoch -> local, UTC and ISO time
$ zx port 3000 -k         # see what is on port 3000 and stop it
$ curl -s api.example.com | zx json
$ zx new "bump the version, update the readme, tag the repo"   # the AI writes the command
```

Run `zx` on its own to see every command, and `zx help <command>` for details.

## Install

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/jameymcelveen/zxcli/main/scripts/install.sh | sh
```

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/jameymcelveen/zxcli/main/scripts/install.ps1 | iex
```

**Installers** are attached to each [release](https://github.com/jameymcelveen/zxcli/releases/latest):

| System | File | Installs to |
| --- | --- | --- |
| macOS (Intel and Apple silicon) | `zx_darwin_universal.pkg` | `/usr/local/bin/zx` |
| Windows | `zx_windows_amd64_setup.exe` | `%LOCALAPPDATA%\Programs\zx`, added to your PATH |
| Debian, Ubuntu | `zx_linux_amd64.deb` | `/usr/bin/zx` |
| Fedora, RHEL | `zx_linux_amd64.rpm` | `/usr/bin/zx` |

The installers are not code-signed. macOS asks you to confirm the `.pkg` (right-click it and choose Open), and Windows SmartScreen shows a "More info" prompt for the setup program. The install scripts above avoid both prompts and verify the download against the release checksums.

**From source** (needs Go 1.22 or newer): `make install`

## Commands

| Command | What it does |
| --- | --- |
| `zx guid` | Generate GUIDs / UUIDs: `zx guid 5`, `-u` uppercase, `-7` time-ordered v7, `--bare`, `-b` braces |
| `zx pw` | Strong random passwords with no look-alike characters: `zx pw 32`, `--no-symbols` |
| `zx lorem` | Placeholder text: `zx lorem 3` paragraphs, `-w 12` words |
| `zx now` | The time in local, UTC, ISO and epoch form, or convert one: `zx now 1700000000` |
| `zx caff` | Keep the machine awake with a quiet screen saver; any key wakes it, Esc stops it, the screen goes off after 10 minutes |
| `zx b64` | Base64 encode, or decode with `-d` |
| `zx url` | URL-encode, decode with `-d`, or take a URL apart with `-p` |
| `zx case` | Convert naming styles: `zx case snake HelloWorld` |
| `zx slug` | `"Hello, World!"` becomes `hello-world` |
| `zx json` | Pretty-print, minify (`-m`) or validate JSON |
| `zx jwt` | Decode a JWT and show when it expires |
| `zx tfplan` | Summarise a Terraform plan from its JSON: counts, then what is destroyed, created and updated. Never runs terraform. See [Terraform](#terraform) |
| `zx hash` | SHA-256 (or `-a md5`, `sha1`, `sha512`) of files, text or stdin |
| `zx git` | Everyday git in one word: `save`, `ship`, `sync`, `tag`, `merge`, `undo`. See [zx git](#zx-git) |
| `zx repos` | Which git repos under `~/dev` have uncommitted, unpushed or unfetched work |
| `zx init` | Starter files for a project: `.editorconfig`, `.gitignore`, MIT license, Makefile, CI workflow, `.zx.json` |
| `zx doctor` | Is this machine ready for the project? Knows 17 stacks (Terraform too, checks only), `--discover` looks at a folder, `--fix` installs what is missing |
| `zx port` | What is listening on a port, and `-k` to stop it |
| `zx ip` | Local IP addresses |
| `zx serve` | Serve a folder over HTTP: `zx serve ./dist -p 3000` |
| `zx clip`, `zx paste` | The clipboard as a pipe, the same on every OS: `zx paste \| zx json \| zx clip` |
| `zx upgrade` | Update zx to the latest release, verified against its checksums (`--snooze` quiets the new-version notice for a week, `--days N` to change that) |
| `zx global` | Make your aliases and commands runnable without the `zx` prefix |
| `zx ai` | Choose which AI writes commands for you. `zx ai lock` switches AI off for good on a machine; see [AI safety](#ai-safety) |
| `zx config` | Show, create (`init`) or edit your config |
| `zx completion` | Shell completion for bash, zsh, fish and PowerShell |

Text commands take their input as arguments or from a pipe. `--copy` works on every command, including your own. `repos`, `doctor`, `port`, `now` and `ip` take `--json` for scripting.

`zx init` detects Go, .NET and Node projects and never overwrites a file that is already there. `zx repos` only reads: it runs `git status` in each repo, and `git fetch` only when you pass `--fetch`.

## Make it yours

There are five ways to add a command. Pick the lightest one that does the job.

### 0. Describe it, and let the AI write it

```console
$ zx new "bump the version, update the readme, tag the repo"
asking claude...
? Patch, minor or major by default?
> patch

zx bump  Bump the version, update the README and tag the repo  (sh, 31 lines)
------------------------------------------------------------
#!/bin/sh
...
------------------------------------------------------------
Save it as zx bump? [y/N] y
saved .zx/commands/bump.sh
read it over, then run it with: zx bump
```

For a one-off job, skip the name and just say it:

```console
$ zx "rename every .jpeg in this folder to .jpg"
...the script is shown...
Run it now? [y/N]
It worked. Save it as zx fix-jpegs for next time? [y/N/never]
```

- **You choose the AI.** `zx ai` shows what is installed (Claude Code, Ollama, an Anthropic API key, or your own command) and remembers your pick for the machine, or with `--local` for one project. The first AI command asks if you have not picked yet. `zx ai test` checks that it answers.
- **Questions get answers.** Ask how something works, `zx "how do I make an alias"`, and zx prints the answer instead of writing a script. Nothing is saved or run.
- **zx always shows the script first.** `zx new` saves and never runs. A sentence runs only after you answer yes, every time. `never` turns off the offer to save, not the question about running.
- **What is sent:** your request, the names of the files in the current folder, and your command names. File contents are not sent, and zx stores no keys. Terraform files are never sent, and AI may not write Terraform commands; see [AI safety](#ai-safety).
- **It is still a script someone else wrote.** Read it before you run it, the same as you would a script from the internet.

### Script files

A generated command is an ordinary file, and you can write them by hand too. Any script in `.zx/commands/` (for a project) or `~/.config/zx/commands/` (for you) is a command named after the file:

| File | Runs with |
| --- | --- |
| `deploy.sh` | `sh` (bash from Git for Windows on Windows) |
| `report.js` | Node.js, Bun or Deno |
| `sync.ts` | Bun, Deno, tsx, or Node.js 23.6 or newer |
| `clean.py` | `python3` |
| `setup.ps1` | PowerShell |

Put `# summary: what it does` (or `// summary:`) near the top and it shows in `zx` help. Project scripts run from the project root. If the tool for a file type is not installed, zx says which one is needed.

### 1. Your own commands and aliases (no code)

Run `zx config init` to create `~/.config/zx/zxcli.json` (`%AppData%\zx\zxcli.json` on Windows). Comments and trailing commas are allowed.

```jsonc
{
  "aliases": { "g": "guid", "id": "guid --copy" },
  "commands": [
    { "name": "gs", "summary": "git status, short form", "run": "git status -sb" },
    { "name": "deploy", "summary": "ship it", "run": "./scripts/deploy.sh \"$1\"" }
  ],
  "disabled": ["lorem"],
  "settings": {
    "repos.dir": "~/dev",
    "doctor.tools": "git, gh, go, dotnet, node, docker"
  }
}
```

`run` is a shell line. Extra arguments are appended to it, or placed where the line uses `$1`, `$2` or `"$@"`.

#### Global commands

Mark an alias or command `"global": true` and it also works without the `zx` prefix, anywhere on the machine:

```jsonc
"aliases": {
  "bootstrap": { "run": "doctor --fix", "global": true }
}
```

```console
$ zx global sync
linked bootstrap
$ bootstrap          # same as: zx doctor --fix
```

`zx global` lists each one as `linked`, `not linked` or `taken`. A name is taken when a program with that name is already on your PATH, or when it is a shell built-in such as `cd`; zx leaves those alone and tells you to pick another name. It cannot see aliases and functions defined inside your shell profile, so check those yourself.

The launchers are small files in one folder (`zx global path`), which has to be on your PATH; `zx global` prints the line to add if it is not. zx only ever overwrites or deletes launchers it created. Only your own config can make a command global. A project's `.zx.json` cannot.

### 2. Project commands

Put a `.zx.json` in a project folder, using the same format. Its commands appear whenever you are in that folder or below it, and they run from the folder that holds the file. This repo has one: inside it, `zx check` runs lint and tests.

### 3. Plugins in any language

Any program on your PATH named `zx-<name>` becomes `zx <name>`, the way git plugins work. Write it in bash, Python, C#, anything.

### 4. Built-in commands in Go

Every built-in command is one Go file in [`commands/`](commands) plus one entry in [`zxcli.json`](zxcli.json), the command registry that is compiled into the binary. The scaffolder writes both, along with a test:

```console
$ zx new dice -s "Roll some dice" -g Generate
wrote commands/dice.go
wrote commands/dice_test.go
wrote zxcli.json
```

The Go file registers the behavior:

```go
func init() { core.Register("dice", runDice) }

func runDice(c *core.Context) error {
	fs := c.Flags()
	sides := fs.Int("sides", 6, "number of sides")
	args, err := c.Parse(fs) // flags may come before or after arguments
	if err != nil {
		return err
	}
	// ...
	c.Println(result)
	return nil
}
```

The manifest entry supplies everything help needs:

```json
{
  "name": "dice",
  "summary": "Roll some dice",
  "usage": "zx dice [count] [flags]",
  "group": "Generate",
  "aliases": ["roll"],
  "examples": ["zx dice 2 --sides 20"]
}
```

A test fails the build if the two ever disagree: a registered command with no manifest entry, an entry with no code, or a name used twice. Set `"disabled": true` on an entry to switch a built-in off without deleting it.

## zx doctor

`zx doctor` answers one question: can this machine do the work? It checks two lists and reports them separately.

- **This machine:** the `"doctor"` list in your own config. With no list, it checks a default set (git, gh, go, dotnet, node, npm, python3, docker, make).
- **This project:** the `"doctor"` list in the nearest `.zx.json`. A project's entry for a tool replaces your machine's entry for the same tool.

```jsonc
// .zx.json
{
  "doctor": [
    "git",
    { "tool": "dotnet", "min": "10.0" },
    { "tool": "terraform",
      "install": { "mac": "brew install terraform", "windows": "winget install -e --id Hashicorp.Terraform" } },
    { "name": "database is up", "run": "pg_isready -q", "install": "docker compose up -d db" },
    { "name": "API key is set", "run": "test -n \"$API_KEY\"" }
  ]
}
```

```console
$ zx doctor
This machine  ~/.config/zx/zxcli.json
ok       git           2.50.1    /usr/bin/git
ok       gh signed in

This project  ~/dev/api/.zx.json
too old  dotnet        9.0.100 (needs 10.0+)
missing  terraform     not installed
failed   database is up

3 of 5 checks need attention

Fixes  run them all with: zx doctor --fix
  brew upgrade --cask dotnet-sdk
  brew install terraform
  docker compose up -d db
```

A check is either a **tool** (with an optional minimum version) or a **named command** that must exit 0. `install` and `upgrade` are one command for every OS, or one each for `mac`, `windows` and `linux`. For common tools zx already knows the command for Homebrew, winget and apt, so most entries need no `install` line.

| | |
| --- | --- |
| `zx doctor` | Report only. It installs nothing. |
| `zx doctor laravel react` | Add stacks to the check (also `--stack`). `zx doctor --list` shows them all. A stack reads your project's files for the versions it needs. `name@folder` points at a subfolder, such as `react@web`. |
| `zx doctor --discover` | Look at this folder and list every stack it finds, then check them. Optionally asks an AI what else the project needs; see below. |
| `zx doctor --fix` | Show every install command, ask once, run them, then check again. `--yes` skips the question. |
| `zx doctor --trust` | Approve a project's custom `run` checks. |
| `zx doctor --strict` | Exit 1 if anything needs attention, for CI or a setup script. |
| `zx doctor --json` | The report as JSON. |

### Stacks and discovery

A stack is a ready-made set of checks. `laravel` checks PHP at the version `composer.json` asks for, Composer, that `vendor/` is installed and that `.env` exists, and Node too when there is a `package.json`. `dotnet` reads the SDK version from `global.json` or the project files, `go` from `go.mod`, and so on. Fixes for a subfolder run in that subfolder.

`zx doctor --discover` finds the stacks in the current folder and its immediate subfolders without any AI, then shows what it found and checks it. When you are at a terminal and an AI is set up (`zx ai`), it can also ask that AI what else the project needs, such as redis or a database client. Before anything is sent, zx lists exactly which files it would send, and which Terraform files it will not send, and asks. `.env` is never read, `.env.example` is sent as variable names only, secret-looking lines are redacted, and the total is capped at about 20 KB. `--no-ai` skips the question.

Afterwards zx offers to save the result so a plain `zx doctor` checks it every time. It writes only its own files, `.zx/settings.json` (`doctor.stacks`) and `.zx/doctor.json`, and never touches your `.zx.json`. Commit them to share the setup with your team.

A project's `.zx.json` is written by whoever wrote the repo, so zx is careful with it. Its custom `run` checks are shown as `skipped` until you approve them with `--trust`, and they need approving again whenever they change. Install commands never run without `--fix`, and `--fix` always prints them first.

## Terraform

`zx doctor terraform` checks that your machine and folder are ready for Terraform or OpenTofu. `zx tfplan` summarises a plan you made yourself. That is all zx does with Terraform.

> **NOTE:** Terraform support in zx is doctor-only. `zx doctor` checks that your machine and folder are ready, and `zx tfplan` summarises a plan you made yourself. zx never runs `plan`, `apply` or `destroy`, and AI features cannot be used with Terraform: AI may not write or run Terraform commands, and Terraform files, variables, state and plans are never sent to an AI.

```console
$ zx doctor terraform
Stack: terraform
ok       terraform            1.7.5   /usr/local/bin/terraform
missing  .terraform           not found
missing  .terraform.lock.hcl  not found
missing  AWS credentials      not found

3 of 4 checks need attention

Fixes  run them all with: zx doctor --fix
  terraform init -input=false
```

The stack is found by any `*.tf` file in the folder, or in an immediate subfolder such as `infra/` (`zx doctor --discover`, or `zx doctor terraform@infra`). It checks:

- **The tool.** `terraform` or `tofu` (OpenTofu), and which one is reported. A folder with a `.opentofu-version` file, or one that tofu initialised, gets `tofu`. Otherwise `terraform`, or `tofu` when that is the only one installed.
- **The version.** From `.terraform-version` or `.opentofu-version`, otherwise from `required_version` in the `terraform { }` block. These forms are checked: `">= 1.6"`, `"~> 1.7.0"`, `"1.8.5"` and `">= 1.5, < 2.0"`. A constraint that is too complex to evaluate is not a failure: zx shows the installed version and `wants <constraint>`.
- **`.terraform` and `.terraform.lock.hcl`.** Present means the folder was initialised.
- **Cloud credentials,** only when your `.tf` files declare an S3, Azure or GCS backend or an `aws`, `azurerm` or `google` provider. A check named `AWS credentials` (or `Azure credentials`, `Google Cloud credentials`) says `found` or `not found`. It only asks whether the usual environment variables or profile files exist. It never reads or prints their values.

The one fix zx offers for this stack is `<tool> init -input=false`, run in that folder, shown first and run only with `zx doctor --fix`. zx never offers `plan`, `apply`, `destroy`, `import`, `state` or `workspace`. The tool itself is installed with the usual package manager (Homebrew, winget); on Linux zx shows the install guide, because there is no apt package.

`zx tfplan` reads the JSON that `terraform show -json` prints, from a pipe or a file, and never runs terraform itself:

```console
$ terraform plan -out plan.out
$ terraform show -json plan.out | zx tfplan
Plan: 1 create, 0 update, 1 replace, 1 delete, 3 no-op

DESTROYS
  - delete   module.db.aws_db_instance.old
  - replace  aws_instance.web  (destroyed, then created again)

CREATES
  + create   aws_instance.api

2 to destroy or replace. Read the DESTROYS list before you apply.

$ zx tfplan plan.json --strict      # exit 1 if anything is deleted or replaced
$ zx tfplan plan.json --json        # the summary as JSON
```

Empty, unreadable or non-plan input prints what to do and exits 2.

## zx git

`git status`, `git add .`, `git commit -m "..."` as one word:

```bash
zx git save              # stage everything and commit, with a message zx writes
zx git save -n           # show what it would commit and the message, change nothing
zx git save "fix login"  # or write it yourself
zx git ship              # save, then push
zx git sync              # pull --rebase, then push
zx git tag               # run the tests, tag the next patch version, push it (also: minor, major, 1.2.3)
zx git merge --delete    # merge this branch into main, push, delete the branch
zx git undo              # take back the last commit, keep your changes staged
```

**Messages.** One changed file is `Update README.md` with `+200 -55` in the body. A few files are listed by name, and a pile of files in one folder becomes `Update 12 files in site/`. When the change is too mixed for a pattern to say anything useful, zx asks your AI (`zx ai`) and sends it the file list and a trimmed diff with secret-looking values hidden. Terraform files (`*.tf`, `*.tfvars`, state, plans) are left out of what is sent. If no AI is set up or it fails, you get the plain pattern message and the commit still happens. Set `git.message` to `pattern` to never use AI, or `ai` to always use it.

**Safe by default.** `save` stops before committing anything that looks like a secret (`.env`, `*.pem`, `id_rsa`, ...) unless you pass `--force`. `undo` refuses a commit that is already pushed. `tag` and `merge` refuse a dirty tree, and `tag` runs your tests first and stops if they fail. Commands that touch the network or switch branches print the git command they run.

**Make it your own.** Everyone's flow differs, so flows are settings. Chain steps (`save`, `push`, `sync`, `test`, `tag`, `merge`) in `.zx.json` or your user config:

```jsonc
"settings": {
  "git.flow.land": "test, save, push",   // zx git land "message"
  "git.test": "make test",               // otherwise zx guesses: make, go, npm, dotnet, cargo, pytest
  "git.main": "develop"                  // the branch merge uses
}
```

**As git aliases.** `zx git alias` makes `git save`, `git ship`, `git sync` and `git undo` (for every repo; `--local` for one). Name your own with `zx git alias ac=save land=land`, list them with `--list`, remove with `--remove`. It will not take over a real git command like `git tag` without `--force`.

## AI safety

zx never uses an AI unless you set one up, and a machine can be locked so that no AI feature runs at all, which suits production boxes.

### The AI lock

AI is locked when any one of these is true. They are checked in this order, and the message names which one locked it:

| Order | Where | How |
| --- | --- | --- |
| 1 | Environment | `ZX_AI_LOCK=1` (also `true`, `yes`, `on`) |
| 2 | System config | `"ai": { "lock": true }` in `/etc/zx/zxcli.json` (macOS and Linux) or `%ProgramData%\zx\zxcli.json` (Windows) |
| 3 | Your user config | `"ai": { "lock": true }` in your own `zxcli.json`, or `zx ai lock` |
| 4 | The project | `"ai": { "lock": true }` in the nearest `.zx.json` |

A lock is a one-way OR. A lower level can never unlock a higher one: a project cannot unlock your machine, you cannot unlock the system file, and `ZX_AI_LOCK=0` does not undo a lock in a file. A lock file that exists but cannot be read keeps AI locked.

```console
$ ZX_AI_LOCK=1 zx ai
AI: locked (set by the ZX_AI_LOCK environment variable)
$ ZX_AI_LOCK=1 zx new "list files"
zx: AI is locked on this machine (set by the ZX_AI_LOCK environment variable). zx doctor and the other commands still work.
```

When locked, every AI feature (`zx new "..."`, `zx "<a sentence>"`, `zx ai test`, the AI step of `zx doctor --discover`, `zx git save --ai`) exits with that message and a non-zero status, and nothing is sent anywhere. `zx ai` shows `locked (set by ...)` and will not choose or test a provider. `zx doctor --discover` carries on as if you had passed `--no-ai`, with one line saying AI is locked. `zx git save` in its default mode writes the plain message instead. Every other command works as usual.

`zx ai lock` and `zx ai unlock` set and clear your own lock. They write only zx's own settings file beside your user config (`settings.json`), never your hand-written config. `zx ai unlock` cannot override the environment variable, the system file, or a lock written in a config file: it says which one is still locking AI and exits 1. zx never writes the system file. An administrator creates it:

```sh
# macOS and Linux
sudo mkdir -p /etc/zx
echo '{ "ai": { "lock": true } }' | sudo tee /etc/zx/zxcli.json >/dev/null
sudo chown -R root:root /etc/zx          # root:wheel on macOS
sudo chmod 755 /etc/zx && sudo chmod 644 /etc/zx/zxcli.json
```

```powershell
# Windows, in an elevated PowerShell
New-Item -ItemType Directory -Force "$env:ProgramData\zx" | Out-Null
'{ "ai": { "lock": true } }' | Set-Content "$env:ProgramData\zx\zxcli.json"
icacls "$env:ProgramData\zx" /inheritance:r /grant:r "Administrators:(OI)(CI)F" "SYSTEM:(OI)(CI)F" "Users:(OI)(CI)RX"
```

The file should be owned by root (or Administrators), readable by everyone so zx can see it, and writable by no one else. Only the system file holds up against the people who use the machine: a user can unset an environment variable or edit their own config. The lock stops zx. It does not stop other programs on the machine.

### No AI set up, no AI used

zx never falls back to an AI it was not told to use, and never guesses a provider. If no AI is chosen and either there is no terminal or nothing usable is installed, every AI feature exits non-zero with `No AI is set up. Run zx ai to choose one.` and does not prompt. zx asks you to pick one only when you are at a terminal and at least one AI is really available. `zx ai test` reports OK only after the AI has answered.

### Terraform and AI

AI may not write or run Terraform. Anything an AI writes for `zx new` or `zx "<a sentence>"` is scanned before it is shown, saved or run. If it invokes `terraform`, `tofu`, `terragrunt` or a wrapper such as `tfenv exec` or `docker run hashicorp/terraform` (across pipes, `&&`, `;`, subshells, quotes, escapes, absolute paths and line continuations), zx refuses, prints the message below, and exits 1:

> zx does not let AI write or run Terraform commands. Terraform support in zx is doctor-only: zx doctor checks your setup and zx tfplan summarises a plan you made yourself.

A request that mentions Terraform is refused the same way before the AI is asked. Terraform material (`*.tf`, `*.tf.json`, `*.tfvars`, `*.tfstate`, `.terraform/`, `.terraform.lock.hcl`, `terragrunt.hcl`, plan files) is never part of anything sent to an AI: it is left out of file lists, `zx doctor --discover` shows it as `not sent`, and `zx git` leaves it out of the diff. The scan is a guard, not a proof: it cannot see a command name that a script builds while it runs.

## Shell completion

```sh
source <(zx completion zsh)        # or bash; add it to your shell profile
zx completion fish > ~/.config/fish/completions/zx.fish
zx completion powershell | Out-String | Invoke-Expression
```

Completion includes your own commands, project commands and plugins.

## Develop

```console
$ make            # list the targets
$ make check      # gofmt, go vet (including for Windows), tests
$ make install    # build and copy to /usr/local/bin
$ make installers # every archive and installer this machine can build, into dist/
```

| Layout | |
| --- | --- |
| `cmd/zx/` | `main`, a few lines |
| `core/` | registry, dispatcher, config, help |
| `commands/` | one file per command, plus tests |
| `zxcli.json` | the built-in command registry |
| `packaging/`, `scripts/` | installers and install scripts |

To release, push a tag: `git tag v0.2.0 && git push origin v0.2.0`. GitHub Actions builds every installer, installs each one on a real Linux, macOS and Windows machine, runs `zx`, and only then publishes the release. The macOS `.pkg` is built, test-installed and attached by a follow-up job. If GitHub has no macOS machine free, run `make upload-pkg VERSION=v0.2.0` on a Mac.

## License

[MIT](LICENSE)


## Update notices

Once a day zx quietly checks for a newer release. If there is one, it prints a short notice on stderr when you run a command in a terminal. It never appears in pipes, `--json` output, `zx upgrade`, or dev builds.

- Dismiss for a while: `zx upgrade --snooze` (7 days) or `zx upgrade --snooze --days 30`
- Turn off for good: set `update.check` to `off` in your settings, or export `ZX_NO_UPDATE_CHECK=1`
