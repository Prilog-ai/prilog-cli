# Prilog CLI

[![Latest release](https://img.shields.io/github/v/release/Prilog-ai/prilog-cli?label=release)](https://github.com/Prilog-ai/prilog-cli/releases)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Homebrew](https://img.shields.io/badge/Homebrew-prilog--ai%2Ftap-FBB040?logo=homebrew&logoColor=white)](https://github.com/Prilog-ai/homebrew-tap)
[![License](https://img.shields.io/github/license/Prilog-ai/prilog-cli)](LICENSE)

`prilog` brings Prilog into your terminal: connect a repository, ship logs and traces, review drafted fixes, and open pull requests without leaving your shell.

## ✨ What It Does

- 🔐 Authenticates with Prilog through a browser-based login flow.
- 📁 Links the current Git repository to a Prilog project.
- 📡 Ingests logs, traces, and error files from local files or stdin.
- 🐛 Imports an open issue from a public GitHub upstream for analysis against a connected fork.
- Scans a connected repository for functional bugs with `prilog find-bugs`.
- 🧭 Lists detected errors by status, including pending fixes.
- 🛠️ Starts Prilog analysis for an error and opens the dashboard review.
- 🔎 Prints generated diffs directly in the terminal.
- 🚀 Creates pull requests for generated fixes in the connected repository.

## 📦 Install

### Homebrew

```sh
brew install prilog-ai/tap/prilog
```

### Other platforms

See the [official Prilog CLI releases](https://github.com/Prilog-ai/prilog-cli/releases)
for platform binaries and checksums.

Verify the install:

```sh
prilog version
```

## ⚡ Quick Start

Authenticate once:

```sh
prilog login
```

For private automation, use CLI v0.5.0 or later.
Have an operator inject `PRILOG_ACCESS_TOKEN` into the CLI process through
a secret manager. Never paste its value into a prompt, command or plugin.
Token mode skips browser login and refresh without changing the saved login.
Always pass `--project-id <uuid>` for project operations. The saved account's
default project does not apply. Service tokens retain the user's workspace
permissions and can be revoked by an operator. Keep them out of browser apps
and distributed clients.

Connect the current repository to a Prilog project:

```sh
prilog add-repo
```

Check the active account, organization, project, and fix totals:

```sh
prilog status
```

Ingest a local log, trace, or error file:

```sh
prilog ingest ./logs.log
```

Or import a public GitHub issue after connecting your fork of that repository.
Import queues analysis, so skip the separate `fix` step for this issue.

```sh
prilog issue import https://github.com/medusajs/medusa/issues/16487
```

Review and act on detected errors:

```sh
prilog list pending
prilog fix <error-id>
prilog diff <error-id>
prilog pr <error-id>
```

## 🧰 Commands

| Command | Description |
| --- | --- |
| `prilog login` | Authenticate or switch Prilog accounts. |
| `prilog logout` | Clear the saved CLI login while keeping endpoint and repository settings. |
| `prilog projects` | List all projects in your current organization and mark the selected default. |
| `prilog create-project <project-name>` | Create a project and select it as the CLI default. |
| `prilog use-project <project-name\|id>` | Select an existing default project. |
| `prilog add-repo` | Open Prilog, authorize GitHub, and continue Add service onboarding in the selected project. |
| `prilog find-bugs [--connection-id <uuid>]` | Start or reuse a functional bug scan for the selected project and print its ID, status and Bugs link. |
| `prilog status` | Show the active user, organization, project, log totals, and fix totals. |
| `prilog config` | Show local CLI configuration for the current repository. |
| `prilog config path` | Print global and repository config file paths. |
| `prilog ingest [file]` | Upload logs, traces, or errors from a file or stdin. |
| `prilog issue import <url\|owner/repo#number>` | Import an open public GitHub issue and immediately queue analysis. The connected code repository must be your fork of that upstream. |
| `prilog list [filter]` | List recent logs and errors. Filters: `all`, `pending`, `processing`, `completed`, `failed`, `skipped`. Skipped items were stopped before analysis. |
| `prilog fix <id>` | Queue analysis for one error or retry an eligible unpublished result. |
| `prilog diff <id>` | Print the generated fix diff in the terminal. |
| `prilog pr <id>` | Open or return a GitHub or Bitbucket Cloud pull request or a GitLab.com merge request for the connected repository. |
| `prilog version` | Print the installed CLI version. |

## Find bugs in a connected repository

```sh
prilog use-project Payments
prilog find-bugs
prilog find-bugs --help
```

The same service connection and branch used by the Bugs dashboard are scanned
for functional defects and reliability problems. No local files are uploaded.
No fixes or pull requests are requested. Write access and billing eligibility
are required. Starting a new scan uses the organization's one scan per month.
An active scan returns its existing ID. If several repositories are connected,
the command lists their IDs without starting a scan. Choose one explicitly.

```sh
prilog --json --project-id <project-uuid> find-bugs --connection-id <connection-uuid>
```

Service tokens require the global project flag. JSON returns `scan_id`, `status`,
`project_id`, `connection_id`, `repository`, `branch`, `review_url` and `reused`.
Open the link in the same project to track progress. A queued status is not a
finished report. Check the dashboard before retrying an interrupted request.

## 🧪 Example Workflow

```sh
# Authenticate and connect the first GitHub repository
prilog login
prilog add-repo

# Send telemetry from a local file
prilog ingest ./production-errors.log

# Find pending issues and start a fix
prilog list pending
prilog fix 018f4a2e-7c2b-7b9d-ae4a-0ef5d4f9a101

# Review locally or create a PR
prilog diff 018f4a2e-7c2b-7b9d-ae4a-0ef5d4f9a101
prilog pr 018f4a2e-7c2b-7b9d-ae4a-0ef5d4f9a101
```

### Public upstream contribution

Use one Prilog project per upstream repository. Fork the upstream into the GitHub account connected to Prilog, install the Prilog GitHub App on that fork, and select the upstream default branch during service setup. Then:

```sh
prilog issue import medusajs/medusa#16487
prilog list completed
# Once the imported error completes, review its diff before publication.
prilog diff <error-id>
prilog pr <error-id>
```

Import queues analysis immediately, even if an older CLI suggests running `fix` next. If the server reports a queue failure and asks you to retry, repeat the import to resume. The importer rejects closed issues, pull request URLs, open linked PRs, unrelated forks and forks configured on the wrong base branch. `prilog pr` pushes the generated branch to the connected fork and opens a cross-fork pull request against the issue's upstream repository with the connected GitHub user as the PR author.

### Targeted analysis and retries

`fix` and issue import queue only the requested error even when real-time fixing
is paused. Neither enables automatic analysis or processes the backlog.
Accepted jobs can wait through capacity limits, billing constraints or analysis
backoff. Plan limits and automatic publication settings still apply.

Use `fix` to retry failed or skipped errors, or completed unpublished results
that were blocked, need human input, or have a matching publication review hold.
A retry clears the previous result. Wait for the new run to complete before
reviewing its diff. Published, actively publishing and other ineligible completed
results return HTTP 409 Conflict.

## 🔐 Security

Authentication uses a browser-based Prilog flow. Access and refresh tokens are stored in your operating system's user config directory, while repository project metadata is stored in `.prilog/config.json`.

Every command that reads or mutates Prilog data is authenticated against the Prilog API and authorized against the active organization and project.

Recommended hygiene:

- Do not commit `.prilog/config.json` if your repository policy treats project metadata as private.
- Run `prilog login` again to switch accounts or refresh local credentials.
- Use `prilog config path` to find and remove local config files when testing a clean setup.

## 🧑‍💻 Development

Requirements:

- Go 1.23 or newer
- Git

Common tasks:

```sh
go test ./...
go vet ./...
go build -o prilog .
```

The CLI is intentionally stdlib-only. The source is split around user-facing commands, auth, HTTP transport, repository metadata, config persistence, and output formatting so the command surface stays easy to audit.

## 🤝 Support

- Product and CLI issues: [Prilog-ai/prilog-cli issues](https://github.com/Prilog-ai/prilog-cli/issues)
- Homebrew packaging issues: [Prilog-ai/homebrew-tap issues](https://github.com/Prilog-ai/homebrew-tap/issues)
- Website: [prilog.ai](https://prilog.ai)

## Agent plugin and automation

Install the [ChatGPT plugin](https://chatgpt.com/plugins/plugin_asdk_app_6ad93adb895081919ab416fa0f979a65) or the [Claude plugin](https://claude.ai/plugins/id/00cce0c4-54a2-402d-9fc2-151217642360%40anthropic-plugin-directory).
For setup, see [Use Prilog in ChatGPT](https://prilog.ai/docs/chatgpt/) or [Use Prilog in Claude](https://prilog.ai/docs/claude/).

Both plugins support `find_bugs` in 0.1.4. Reconnect to grant `prilog:scan`
for the selected project. See the [plugin release notes](scripts/plugin-readme.md).
Both hosted plugins use OAuth only. Service tokens are for the private CLI.
The hosted connector operates on existing projects you authorize. Configure it
in ChatGPT or Claude using `https://prilog.ai/api/mcp` and the Prilog account
consent flow; revoke access in Prilog Settings → Account → Connected apps.

For local automation, put `--json` and `--project-id <uuid>` before the command.
`--json` supports status, projects, create-project, use-project, add-repo, find-bugs, list, ingest, issue import, fix, diff, and pr. It returns
a structured response without interactive authentication. For browser accounts, run `prilog login` first.
`PRILOG_CONFIG_DIR` can isolate login configuration in an absolute directory.

See the [plugin publishing guide](PLUGIN_PUBLISHING.md) for release instructions.
Build and validate the release archives in a Python environment with
`jsonschema==4.26.0` installed:

```sh
python scripts/package-plugin.py
python scripts/package-plugin.py --check
```

The generator uses root `plugin.json`, `mcp.json`, `skills/`, and `assets/` as
shared sources. It maintains `.claude-plugin/plugin.json` and `.mcp.json` for
Claude repository installation and writes both ZIPs under `dist/plugin/`.
The archives contain only plugin resources and the license. The plugin has its
own version in `plugin.json`; update it when releasing skill or package changes.
For Claude directory submission, use repository `Prilog-ai/prilog-cli`, branch
`main`, and subfolder `plugins/prilog`. This generated folder contains the Claude
package and a plugin README, without the CLI source or installer. The validator
checks that it matches the shared sources and contains no unexpected files.
See `PLUGIN_PUBLISHING.md` for deployment, review fixtures, and store submission.
Use `python scripts/package-plugin.py --platform openai` to build only the
ChatGPT/Codex upload ZIP without regenerating the Claude submission folder;
add `--check` to validate its schema, square icons, resources, and review cases.

## Project selection and repository setup

`prilog create-project "Payments"` creates and selects a project. Run
`prilog projects` to see your organization's projects and `prilog use-project
"Payments"` to switch the CLI default. Selection persists across directories;
`--project-id <uuid>` overrides it for one command. Names match exactly without
case sensitivity. If a name is duplicated, select its ID from `prilog projects`.
An interactive `create-project` with no name prompts for one; automation must
supply the name.

`prilog add-repo` uses the selected project and opens a browser handoff to Prilog,
which redirects to GitHub authorization and returns to the existing Add service
repository wizard. Run it again to add another repository/service in the same
project. The browser must sign in as the CLI's Prilog account. If no project is
selected, the first Add service flow uses the account's current/default project.
`--json add-repo` returns the handoff URL without opening a browser.

The `init` command has been removed. Project/repository setup now uses
`create-project`, `use-project`, and `add-repo`. The new API and web changes must
be deployed before using `add-repo` against a hosted Prilog instance.
