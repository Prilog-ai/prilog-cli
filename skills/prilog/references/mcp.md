# Hosted MCP workflows

Connect through Prilog OAuth. Choose one organization, the existing projects to share and the requested permissions. Reconnect for different access. Revoke access in Prilog Settings → Account → Connected apps. Never provide a CLI token to a hosted plugin.

Start with `list_projects`. Pass the selected `project_id` on every other call. Resolve ambiguous names with the user. Successful results contain `http_status` and `data`. Error summaries truncate messages over 1,000 characters and set `message_truncated`. Use `get_error` for details.

| Tool | Required inputs | Optional inputs |
| --- | --- | --- |
| list_projects | none | none |
| get_status | project_id | none |
| list_errors | project_id | status, search, page, page_size (1–100) |
| get_error / get_diff | project_id, error_id | none |
| find_bugs | project_id, idempotency_key | connection_id (required for multiple repositories) |
| ingest_logs | project_id, text, idempotency_key | filename |
| import_github_issue | project_id, issue_url, idempotency_key | none |
| request_fix / create_pull_request | project_id, error_id, idempotency_key | none |

Choose a unique 8–128 character key per requested action, such as a UUID. For a delivery retry use the same key and identical inputs. Completed responses, including failures, are replayed. Never change keys for running, interrupted or uncertain outcomes. Check state first and contact Prilog support if reconciliation is needed.

## Scan a connected repository

Use `find_bugs` only with the user's explicit request and `prilog:scan` permission. Reconnect through OAuth if needed. If a 409 lists multiple choices, ask the user to select a repository and branch. Use the returned `connection_id` with a fresh key for the selected action. Stop on a 429 monthly limit. Report `data.scan_id`, `data.status`, `data.repository`, `data.branch`, `data.reused` and `data.review_url`. Direct the user to the Bugs dashboard in the same project for results. Never call the tool to poll.

## Upload or import

`ingest_logs` accepts up to 1 MiB of supplied text. The filename is a label. The connector cannot read paths or URLs. Project automation applies.

`import_github_issue` takes a public GitHub issue URL or `owner/repo#number`. Check the connected fork, upstream default branch and absence of an open linked PR. Import immediately queues analysis even during a pause. Track `data.id` with `get_error` without calling `request_fix`. If the server explicitly reports “failed to queue imported issue” and asks for a retry, check project state first. Once failure is confirmed, resume with a new import action and fresh key for the same issue.

## Request or retry a fix

`request_fix` queues only the selected error, even during a pause. It leaves automatic analysis and the backlog unchanged. Both imports and fixes can consume plan allowance and trigger configured publication. Accepted jobs can remain pending through capacity limits, billing constraints or analysis backoff. Do not resubmit to speed them up.

For an explicit new retry, use a fresh key. Eligible completed results include unpublished `blocked`, `needs_human`, or passing results with a matching publication review hold. Published, actively publishing or otherwise ineligible completed results return 409 Conflict. Stop and report the current state. On acceptance report `data.id`, `data.review_url` and whether `data.requeued` is true.

Check `get_error` up to six times about ten seconds apart if waiting is supported. Otherwise share the review link and pending state. Call `get_diff` after completion. An older run may still be visible during a retry. If the latest changes are missing or unclear, stop before publication.

For requested publication only, review the current diff and use `create_pull_request`. The connected repository determines whether this opens a GitHub or Bitbucket Cloud pull request or a GitLab.com merge request. Return the new or existing URL from `data.pr_url`, `data.resolution_url` or resolution metadata. Repository setup and provider selection are outside the hosted tools.
