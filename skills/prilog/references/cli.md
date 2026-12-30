# CLI workflows

Run `prilog --help` first. The installed CLI's help is the source of truth for available commands and flags. Execute Prilog operations through that binary and parse its output as needed. Do not discover its commands or state by reading configuration, inspecting implementation files, or searching the repository.

## Authentication

For private automation only, use Prilog CLI v0.5.0 or later. An operator must inject `PRILOG_ACCESS_TOKEN` through a secret manager into the trusted CLI process. Never ask for its value, inspect it, print it, put it on a command line or pass it to MCP. Require an explicit `--project-id <uuid>` on every project command. Stop if the project ID is missing or authentication fails. This mode skips browser login and refresh and ignores the saved login's default project. Do not switch accounts or endpoints.

## Browser accounts

Use `--json` for automated inspection. Plain `status`, `projects`, or `list` can initiate browser login when signed out; do not use them to check authentication. If JSON mode reports authentication required, stop and report `prilog login` unless sign-in was requested.

For account, active project, available projects, and pending errors, use:

```sh
prilog --help
prilog --json status
prilog --json projects
prilog --json --project-id <project-id-from-status> list pending
```

Use `--json` and `--project-id` only when the installed CLI supports them. With JSON output, obtain the project ID from `project.id` in the status JSON. If the user already supplied a project ID, pass it to `status` too. If the CLI cannot pin the requested project, stop and report the upgrade requirement. If an older CLI lacks noninteractive JSON mode, report its version and the upgrade requirement before authenticated automation. Do not fall back to plain authenticated commands, which may start browser login. Use `prilog version` when an unsupported command or flag needs diagnosis.

Let the CLI read its own saved account, project, endpoint, and credentials. Use `prilog config` only when configuration information is needed. Never open the underlying files, inspect token stores, or search the product for those values.

If the executable is missing, report that Prilog must be installed. Point the user to the [official installation instructions](https://github.com/Prilog-ai/prilog-cli#-install). If authentication is required, report `prilog login`; if repository setup is required, report `prilog add-repo`. Use setup commands only for requested sign-in, project creation or repository setup. Do not silently install dependencies or repeatedly launch login flows. Login requires browser interaction. For an explicitly requested logout or signed-out test, use `prilog logout` when available in help; let the CLI clear its saved login.

Use `prilog projects` to discover all projects in the current organization. Use `prilog use-project <name>` when the user selects one, or its ID if the name is ambiguous. `prilog create-project <name>` creates and switches to the new project; names are required in noninteractive automation. These commands persist a CLI default across working directories. Keep using `--project-id` when a request needs an explicit override.

For first-time setup, use `prilog login`, then `prilog add-repo`. The latter opens Prilog and immediately starts GitHub authorization in the selected project; the browser returns to the existing Add service wizard to finish repository/monitoring onboarding. Wait for the user to finish the browser wizard before ingesting or requesting fixes that need the repository. Run `add-repo` again to connect another repository in the current project. `--json add-repo` returns a browser URL without opening it. If the user wants a named workspace first, use `create-project <name>` before `add-repo`. The old `init` command is removed.

Place global flags before the command. These are examples for the current CLI; use installed help to confirm support:

```sh
prilog --json projects
prilog --json create-project "Payments"
prilog --json use-project "Payments"
prilog add-repo
prilog --json --project-id <project-uuid> status
prilog --json --project-id <project-uuid> list pending
prilog --json --project-id <project-uuid> ingest ./selected-errors.log
prilog --json --project-id <project-uuid> fix <error-uuid>
prilog --json --project-id <project-uuid> diff <error-uuid>
prilog --json --project-id <project-uuid> pr <error-uuid>
```

`--json` returns a structured command response and fails instead of prompting for authentication. Refreshing an existing login remains supported.

## Scan a connected repository

With CLI v0.5.0 or later, check `prilog find-bugs --help`. On request use `prilog --json --project-id <project-uuid> find-bugs`. If multiple connections are listed, ask which repository and branch to use, then append `--connection-id <connection-uuid>`. Never guess an ID. The scan uses the connected branch without uploading local files. Report `scan_id`, `status`, `repository`, `branch`, `reused` and `review_url`. Open the link in the same project. Stop on quota or access errors.

## Analysis and publication

To import an open issue from a public GitHub upstream, use `prilog --json --project-id <project-uuid> issue import owner/repo#123`. The connected fork must target the upstream default branch. An open linked PR blocks import. Import immediately queues analysis. Track the returned ID and skip any older CLI suggestion to run `fix` next. If the server explicitly reports that queueing failed and asks for a retry, repeat the import to resume.

Both import and `fix` queue only the requested error even when real-time fixing is paused. Neither enables automatic analysis or processes the backlog. Billing and usage limits apply. Accepted requests can remain pending through capacity limits, billing constraints or analysis backoff. Project settings can allow automatic publication.

A requested `fix` retry replaces a failed, skipped or eligible held result. For completed results the server checks for an unpublished `blocked` or `needs_human` decision, or a passing result held for publication review under current settings. Published, actively publishing and other ineligible completed results return 409 Conflict. Stop and report the conflict.

Check progress with `list processing` and `list completed` up to six times about ten seconds apart when waiting is supported. Otherwise report the pending state. Review `diff` after the current run completes. An earlier diff may remain visible during a retry. For requested publication, `pr` opens or returns a GitHub or Bitbucket Cloud pull request or a GitLab.com merge request according to the existing connection. Repository setup and issue import remain GitHub-only.

After an interrupted write, check state before retrying. The CLI has no MCP idempotency keys.

Honor the CLI's configured API endpoint and any explicit endpoint the user supplied. Do not infer an endpoint from product files or switch a local test to production on failure.
