# Prilog for ChatGPT and Claude

Investigate errors in an existing Prilog project, review generated changes and
request publication. Start with “Show pending errors in my Prilog project.”

Connect to `https://prilog.ai/api/mcp` through Prilog OAuth. Select the
organization and projects to share and review the requested permissions.
Revoke access under Prilog Settings → Account → Connected apps. Never paste
tokens or credentials into chat. Only upload redacted log text intended for
the selected project. Project automation applies to uploaded logs.

## Release notes for 0.1.4

- Ask “Scan my connected repository for functional bugs.” The hosted
  `find_bugs` tool needs `prilog:scan`. Reconnect to grant it. A new scan
  uses the organization's one scan per month. Active scans are reused.
  Choose the repository if prompted. Follow the returned Bugs link for results.
  Scanning does not request fixes or publish changes.
- In [CLI v0.5.0](https://github.com/Prilog-ai/prilog-cli/releases/tag/v0.5.0),
  run `prilog find-bugs` for the selected project. Use `--connection-id` to
  choose among connected repositories.
- Importing an open public GitHub issue from the upstream of a connected fork
  immediately queues analysis. Track the returned error instead of requesting
  another fix. A confirmed queue failure can be resumed by repeating the import.
- Imports and explicit fixes target one error even when real-time fixing is
  paused. Automatic analysis and the backlog stay unchanged. Analysis may use
  plan allowance and trigger publication under existing project settings.
- Retry eligible unpublished fixes held as blocked, needing human input or
  awaiting publication review. A retry replaces the result. Published or
  ineligible completed fixes return a conflict.
- Review the new diff before requesting a GitHub or Bitbucket Cloud pull request
  or a GitLab.com merge request. The connected repository determines the provider.

The optional [Prilog CLI](https://github.com/Prilog-ai/prilog-cli#-install)
handles project setup and GitHub onboarding locally. The CLI reference covers
operator-managed automation in v0.5.0 with an explicit project ID.
Hosted plugins use OAuth only. No CLI, installer or hooks are bundled.

[Privacy policy](https://prilog.ai/privacy-policy/) ·
[Terms of service](https://prilog.ai/terms-of-service/) ·
[Support](mailto:support@prilog.ai)
