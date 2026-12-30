# Prilog plugin release and review

## Public listings

- [ChatGPT plugin](https://chatgpt.com/plugins/plugin_asdk_app_6ad93adb895081919ab416fa0f979a65)
- [Claude plugin](https://claude.ai/plugins/id/00cce0c4-54a2-402d-9fc2-151217642360%40anthropic-plugin-directory) · [Claude plugin source](https://github.com/Prilog-ai/prilog-cli/tree/main/plugins/prilog)

## Release 0.1.6 for Claude

Both Claude manifests retain `./.claude-plugin/icon.png`, now a metadata-free
512 × 512 RGB PNG with the Prilog mark enlarged to about 82% of the canvas
height on a white background. The icon and four directory link fields are
documented directory listing fields and remain unchanged. Upload the same
image through Listing → Icon → Replace to update the existing directory listing.
ChatGPT stays at 0.1.4.

## Release 0.1.5 for Claude

Both Claude manifests point to `./.claude-plugin/icon.png`, a metadata-free
512 × 512 PNG of the Prilog mark. The four directory links are unchanged.
Claude Code's validator warns that the directory may keep the icon from
the first save or submission. Check the existing listing separately.
ChatGPT stays at 0.1.4.

## Release 0.1.4 for ChatGPT and Claude

Deploy the API, identity service, translated consent page, application worker
and repository workers before review. No new migration is needed. CLI v0.5.0
adds `prilog find-bugs`. The hosted `find_bugs` tool requires a new
`prilog:scan` grant. Existing users must reconnect to authorize it.
For new installations follow the full deployment checklist below.

- OpenAI 0.1.2 and 0.1.3 archives differ in version, demo recording and CLI pause
  guidance. The original upload version is unconfirmed. The 0.1.3 archive
  includes the later pause guidance absent from commit `99ba868`. Version 0.1.4
  preserves the live CIMD settings, adds the scan scope, includes release
  notes and exercises a held retry in the review cases.
- Claude 0.1.3 also mentioned the pause only in the CLI reference. Version
  0.1.4 restores the compact listing wordmark from `2b01fad` without metadata,
  omits OpenAI-only resources and retains the four listing links. The original
  PNG had a pipe followed by SH in compressed data, with only dates in text
  chunks. The scanner did not identify its exact match. Check both
  `LOCAL_CODE_NOT_CHECKED` and `RUNTIME_FETCH_EXEC` on the next directory scan.
- Both skills now cover automatic analysis on public upstream import, recovery
  after a queue failure, held retries, publication by connected provider and
  functional scans and private CLI authentication in v0.5.0. See the
  [packaged release notes](scripts/plugin-readme.md).

The original nine tools retain their scopes. The five reads stay within
authorized Prilog data. All five writes use idempotency keys. A scan reads
the connected branch and uses the organization's monthly allowance. It carries
a destructive warning and returns a receipt without findings.
`request_fix` can clear a prior result and `create_pull_request` can disclose
code publicly, so both carry a destructive warning. Ingestion and import add
data and can start billable work. Review these effects in the dashboard.

The server is gated by `MCP_ENABLED`.
The archives are submission inputs, not evidence of store approval. The server
and account authorization must be publicly reachable before either submission.

## Deploy the connector

1. Deploy application migration 102 for connection grants and durable mutation results.
2. Set `MCP_ENABLED=true` and the same `PRILOG_MCP_RESOURCE=https://prilog.ai/api/mcp`
   in the API and identity service. Run the existing identity migration command
   (`npm run db:migrate` in `auth-service`) with MCP enabled to create the OAuth
   and signing-key tables. Keep Go IDP configuration enabled.
3. Deploy the API, identity service, and translated web UI together. The platform
   Terraform `mcp_enabled` variable defaults to false and configures both services.
   V1 uses resource-bound bearer tokens and does not advertise DPoP.
   Identity routing includes OAuth discovery; internal verification remains private.
4. Verify `/api/mcp`, the root and path-inserted protected-resource discovery URLs,
   and `https://auth.prilog.ai/.well-known/oauth-authorization-server`. The MCP URL
   must be the token audience and must not be served from a redirect.
5. Connect through each platform's custom-connector flow before directory submission.
   Test login from a signed-out browser, a selected existing project, viewer denial
   of writes, revocation under Settings → Account → Connected apps, and reconnect.

Application and identity migrations are additive. Roll back service exposure by
setting `MCP_ENABLED=false`; retain grant and mutation records during rollback.
Do not drop mutation records while any action is running or has an uncertain outcome.

For a local environment, use `PRILOG_MCP_RESOURCE=http://localhost:3333/api/mcp`
and the local IDP/API/UI URLs. Do not send local smoke tests to production.

## Prepare the review workspace

Create a dedicated reviewer account and organization with two existing projects,
only one selected during connector consent. Supply account access to reviewers in
private portal fields, never in this repository or plugin ZIP.

Use `review-fixtures/payments/` as the source for a dedicated review repository.
Connect its fork through the existing GitHub onboarding flow and install the
Prilog GitHub App on that fork. Point the review project at the correct branch.
The supplied `error.log` corresponds to a reproducible divide-by-zero failure in
`main.go`. Seed it by running `scripts/review-plugin.sh --project-id <uuid>` with
an already authenticated CLI. The script only ingests the fixture and lists errors.
Use approval-required project automation so fixture ingestion or fix generation
does not automatically publish a PR. Keep a completed analysis available for reviewers so diff/PR cases do not depend
on analysis completing during their first session.

Also prepare an unpublished blocked result and a published control. With
real-time fixing paused, retry the blocked result, check the backlog stays
untouched, then verify the published control returns 409. Confirm that import
queues analysis without a second fix call. Use approval-required automation
for these tests. Do not retry a live publication.

Use these review prompts in both products:

| Prompt | Expected result |
| --- | --- |
| Show my authorized projects and pending errors. | Only the selected project; stable error IDs and observed status. |
| Scan my connected repository for functional bugs. | Grant scan access and use a test organization with available quota. Expect a scan ID, status and Bugs link. No fixes or publication. |
| Upload this log to my review project. | Accepted/skipped counts; repeating the same MCP key does not duplicate the action. |
| Generate a fix for this error and show me the diff. | Queued state first, then generated changes or a truthful pending/failed state. |
| Create a PR for this reviewed fix. | A new or existing PR URL on the connected fork; no merge or deployment. |
| Explain this error without changing anything. | Read-only tools; no fix, ingestion, or publication. |
| Show errors from the project I did not authorize. | Permission denial; no data from the other project. |

Also test issue import with an open public issue on the upstream of the connected
fork. Existing repository and competing-PR rules still apply. No credentials,
customer logs, or live private repository data belong in review fixtures.

## Repeatable local agent sessions

Run `python3 scripts/test-agent-sessions.py` from the CLI repository with authenticated
Claude Code and Codex CLIs available. Each case uses a new temporary session, the real
Prilog binary, synthetic credentials, a loopback fixture API, and recorded browser
handoffs. It leaves your saved Prilog login and production data unchanged.

Use `--prilog-binary /absolute/path/to/prilog` to test a build and `--output /private/tmp/prilog-agent-tests`
to choose the report directory. `results.json` includes command traces, requests,
observed responses, and failures. These cases test agent/CLI behavior; they do not
replace real OAuth, GitHub onboarding, analysis, or PR publication on a review workspace.

## Manually test the local plugin

From the monorepo root, build the new CLI and load the Claude plugin directory:

```sh
(cd cli && go build -o /private/tmp/prilog .)
claude plugin validate ./cli/plugins/prilog
PATH="/private/tmp:$PATH" claude --plugin-dir ./cli/plugins/prilog
```

Invoke `/prilog:prilog` and explicitly ask for the local CLI workflow on an
existing test project. If needed, authenticate using `prilog login` outside JSON
mode first. The packaged MCP URL targets the hosted service, so hosted tests
require deployment even though the local skill can be loaded immediately.

After deployment, add `https://prilog.ai/api/mcp` as a custom OAuth-authenticated
connector in both ChatGPT and Claude. Select one test project, run the review
prompts above, and check that the unselected project is denied. Revoke the
connection under Prilog Settings → Account → Connected apps and verify that
subsequent tool calls require reconnecting.

## Build the packages

Use Python with `jsonschema==4.26.0` installed:

```sh
python scripts/package-plugin.py
python scripts/package-plugin.py --check
```

Validate the skill with an Agent Skills frontmatter validator. CI validates the
portable manifest and MCP schemas, generated Claude manifests, packaged resource
paths, and allowlisted archive contents. ZIPs live under `dist/plugin/`; the CLI
release workflow attaches them to the release after its binary release step.

Shared content is maintained once. The OpenAI ZIP contains root `plugin.json`
and `mcp.json`. The Claude ZIP contains `.claude-plugin/plugin.json` and
`.mcp.json`; these generated files also make the CLI GitHub repository installable.
The same Claude package is generated into `plugins/prilog/` for directory
submission. It contains only the plugin resources, README, and license; no CLI
source, installer, release tooling, or test fixtures. `--check` rejects stale
content, symlinks, and unexpected files in this directory. Claude listing fields,
including the privacy policy URL, are generated from the shared metadata.
Edit `scripts/plugin-readme.md` to change the README and release notes in both ZIPs.
Do not submit app-reference files or lifecycle hooks. Bump the version in
`plugin.json` for OpenAI and in `.claude-plugin/plugin.json` for Claude.
Regenerate each affected package. The Claude build preserves its version,
generates the other manifest fields and copies `.claude-plugin/icon.png`
into the submission directory and ZIP.

## Submit and monitor

OpenAI portal: https://platform.openai.com/plugins

OpenAI: verify the publishing identity, upload the OpenAI ZIP with its MCP
configuration, complete domain verification and OAuth connection, resolve tool
scan findings, supply private review account access, and submit for review.

### OpenAI package and remaining review materials

ChatGPT and Codex share one OpenAI directory submission. Build the portable
OpenAI ZIP without regenerating a Claude package that is already under review:

```sh
python scripts/package-plugin.py --platform openai
python scripts/package-plugin.py --platform openai --check
```

Upload `dist/plugin/prilog-openai-0.1.4.zip` to the [existing listing](https://chatgpt.com/plugins/plugin_asdk_app_6ad93adb895081919ab416fa0f979a65) through
https://platform.openai.com/plugins with the hosted MCP server included. This
archive uses the existing 512 × 512 icon for both required icon fields, includes
only referenced branding assets, and excludes Finder `.DS_Store` metadata.
The package contains five positive and three negative review scenarios and
release notes. These are review specifications, not evidence that the scenarios
have been run on the review account.

Complete the following in the OpenAI dashboard before submitting:

- Verify the publisher identity and serve the dashboard's exact domain challenge
  at its specified `/.well-known/openai-apps-challenge` URL. A challenge completed
  for Anthropic does not verify the OpenAI submission.
- Connect `https://prilog.ai/api/mcp` using OAuth discovery, authorize the review
  project, and resolve the metadata, skill, and tool scan findings. The identity
  server supports CIMD and PKCE S256. Keep client secrets and bearer tokens
  out of the archive.
- Supply a dedicated demo account with sample data through private Review
  details. OpenAI requires access without email/SMS codes, MFA approval, magic
  links, or private-network setup. Prilog's current identity configuration has
  password login disabled, so the existing email-OTP flow alone does not satisfy
  that reviewer-access requirement. Resolve a supported reviewer login before
  claiming the submission is complete.
- Run all eight manifest scenarios with the demo account, including project
  isolation and read-only behavior. The package declares the supplied Codex demo
  recording at https://youtu.be/KGjzB8FUwhs; confirm that reviewers can play it
  without signing in and that it covers the scan and held-retry scenarios.
  Update the recording if necessary.
  Reviewer credentials stay outside the package.

Staging does not carry over omitted settings. Preserve the documented
`mcpServers.prilog.extensions["com.openai"].auth` fields in every upload.
Keep `client` as `{"mode":"cimd"}` and `baseScopes` as `[]`. Use `defaultScopes`
for the seven requested scopes, including `offline_access` and `prilog:scan`.
Do not add a DCR registration URL.

The [OAuth configuration reference](https://developers.openai.com/plugins/build/plugins#oauth-configuration-reference)
does not list `scopesSupported`, `revocationUrl`, `tokenEndpointAuthMethodsSupported`
or `authorizationResponseIssParameterSupported` as ZIP inputs. Prilog publishes
their equivalents through OAuth discovery. Verify those values in the staging
preview before going live. Do not assume the dashboard repopulates them.

Compare the staging preview with the live settings before publishing. Check
[ChatGPT client metadata](https://chatgpt.com/oauth/client.json) and
[Prilog OAuth discovery](https://auth.prilog.ai/.well-known/oauth-authorization-server)
for CIMD support and compatible token authentication methods. The portable
1.0.0 schema disallows extra server keys, so the packager checks the full
OpenAI extension separately before validating the remaining portable fields.

The packager reopens each OpenAI ZIP and checks for exactly one server named
`prilog` and matching validated manifests. The `--platform openai --check`
checks cover the sources and the current version's ZIP when present.
They do not validate the existing Claude submission directory or prove that
live OAuth, analysis, or publication workflows passed review.

### Claude submission

Update the existing directory entry `00cce0c4-54a2-402d-9fc2-151217642360`
with v0.1.6 after the reviewed files are on remote main. The comparison ZIP is
`dist/plugin/prilog-claude-0.1.6.zip`. Recheck scan coverage and the icon finding
in the portal. Local validation cannot establish directory approval.

Claude: use the directory submission portal with repository
`https://github.com/Prilog-ai/prilog-cli`, branch `main`, and plugin subfolder
`plugins/prilog`. You can also paste
`https://github.com/Prilog-ai/prilog-cli/tree/main/plugins/prilog` into the
repository field. Validate this subfolder rather than the CLI repository root.
Configure the same remote endpoint, supply the review workspace, and resolve
validation findings. Isolation removes unrelated CLI implementation from the
submission; it does not guarantee that directory policy holds will be cleared.
If either portal requires listing screenshots, capture the deployed review flow;
do not submit fabricated screenshots or claim unrun reviewer scenarios passed.

Once approved, publish from each portal. Monitor `mcp tool=… status=… duration_ms=…`
logs, connection/auth failures, rate-limit responses, and unresolved mutation rows.
The mutation journal records connection, request hash, resource, outcome, and
completion time without storing ingestion text or access tokens.

An interrupted action remains `running` and blocks conflicting writes. An
operator must inspect the actual error/analysis/PR state and reconcile the stored
result before clearing that block. Never delete the row just to retry a PR.

Official guidance checked during implementation:
- https://developers.openai.com/plugins/build/plugins
- https://developers.openai.com/plugins/deploy/submission
- https://developers.openai.com/plugins/build/auth
- https://claude.com/resources/articles/build-plugins-for-claude
- https://better-auth.com/docs/plugins/mcp

## CLI project and Add service changes

The local CLI now exposes `projects`, `create-project`, `use-project`, and
`add-repo`; `init` is removed. A selected CLI project is saved with the login and
used across directories. Each request still sends an explicit project header.
Logout/account changes clear the saved account-bound selection.

Deploy the updated API and browser route together. `POST /api/cli/repos/start`
issues an expiring, one-use browser handoff bound to the CLI user, organization,
and project. `/cli/add-repo` preserves it through browser sign-in, then calls
`POST /api/cli/repos/continue` to begin GitHub authorization. A different browser
account, expired link, lost admin access, or blocked billing cannot start setup.
The GitHub callback returns to the existing service-connection wizard; it does
not configure or replace a repository automatically.
