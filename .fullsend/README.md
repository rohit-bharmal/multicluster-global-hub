# Fullsend Jira POC in this fork

Have a different Jira user add `fullsend` to an ACM CVE, bug, or task with
component `Global Hub`. The scheduled poller runs the Fullsend Code agent
against this fork. It checks the target branch, existing PRs, and whether
work is needed here. A false positive, duplicate, completed fix, or issue
for another repository gets a no-PR reason on Jira. When a change is needed
here, Fullsend opens a PR in this fork.

The Code agent adds `ready-for-review` to its PR, but this POC does not use
that label to launch review. Add `fullsend-review` to a same-repository PR
when you want Fullsend Review to run. Before adding it, check that the PR did
not change `.github/workflows/` or `.fullsend/`, since same-repository PR
workflows can access Actions secrets.

The Code agent reads a Global Hub product version from the Jira title and
targets its mapped release branch. For example, `(v1.7)` targets
`release-2.16`. With no version in the title, it targets `main`; multiple
or unsupported versions produce no PR. The mappings for `glo-grafana` and
`postgres_exporter` will be applied when those repositories are onboarded.

## One-time fork setup

1. Enable GitHub Actions on the fork. Install the
   [Fullsend coder app](https://github.com/apps/fullsend-ai-coder/installations/new)
   and [Fullsend review app](https://github.com/apps/fullsend-ai-review/installations/new)
   for `rohit-bharmal/multicluster-global-hub`.
2. Add these **repository secrets** under Settings → Secrets and variables →
   Actions:
   - `FULLSEND_JIRA_CLIENT_ID`: the Jira service account OAuth client ID.
   - `FULLSEND_JIRA_CLIENT_SECRET`: the matching OAuth client secret.
   - `FULLSEND_INFERENCE_GATEWAY_API_KEY`: EnMaaS API token.
   Add both OAuth secrets before merging the workflow change. The existing
   Jira token and email secrets remain in use until that merge. After a
   successful OAuth poll, delete `FULLSEND_JIRA_TOKEN` and
   `FULLSEND_JIRA_EMAIL`; the two Jira credential types must not be passed
   to Fullsend together. Never commit the client ID or secret.
3. Add `FULLSEND_MINT_URL` as a repository **variable** with value
   `https://mint.fullsend.sh`. The gateway URL and model are in
   `config.yaml`; do not put tokens in that file or in Actions variables.
4. Create the GitHub PR label `fullsend-review` in the fork.
5. Merge these files into the fork's default branch. Scheduled workflows
   run from that branch. Use the `fullsend Jira poll` workflow's manual
   dispatch for the first check, then have another Jira user add `fullsend`
   to one suitable issue. Only use issues whose Jira title,
   description, comments, and fields are appropriate for a public PR or
   workflow log.

The EnMaaS model is configured as an OpenAI Chat Completions model. Confirm
that `rits/zai-org/glm-5-3` supports tool calls on that endpoint before the
first live run. Fullsend's inference gateway URL omits `/v1` because Fullsend
adds that suffix.

Fullsend's Jira integration is pre-alpha. This POC uses the Code harness for
both applicability triage and optional implementation, because a bot-added
Jira label does not start Fullsend's separate Code stage. The GitHub Actions
workflows are pinned to Fullsend v0.58.0's commit. The Code harness base is
pinned to a Fullsend agents commit and content hash.
