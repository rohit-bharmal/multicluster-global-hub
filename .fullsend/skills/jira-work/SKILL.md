---
name: jira-work
description: Checks Jira work, existing PRs, and the target branch before Fullsend changes this repository.
---

# Jira work gate

A human-added `fullsend` label on an ACM issue with component `Global Hub`
authorizes the Code agent to assess that issue. The issue may be a public CVE,
bug, or engineering task. Assess whether a change is needed in this fork
before implementing it. The `ready-to-code` label is not required.

## Target branch

This run is for `rohit-bharmal/multicluster-global-hub`, the public fork of
`stolostron/multicluster-global-hub`. If the Jira title names exactly one
Global Hub product version, use this mapping:

| Jira product version | PR base branch |
| --- | --- |
| 5.0 | `release-5.0` |
| 1.8 | `release-2.17` |
| 1.7 | `release-2.16` |
| 1.6 | `release-2.15` |
| 1.5 | `release-2.14` |
| 1.4 | `release-2.13` |
| 1.3 | `release-2.12` |

If the Jira title names no Global Hub product version, use `main`. If it
names multiple versions or an unsupported version, stop with `no_pr_reason`
and request a separate issue for each target version. Do not mistake a CVE
number, dependency version, or Jira description for a product version.

Set the Code result's `target_branch` to the chosen branch. Base the change
and relevant verification on that branch, and confirm the PR targets it.

## Existing work and applicability

Before changing files, search open and merged PRs in both this fork and
`stolostron/multicluster-global-hub` by Jira key and by the requested change.
Inspect the PR base branch and diff, then check the chosen target branch.
If an open PR already addresses this issue on that branch, or the fix is
already present there, leave the working tree clean and set `no_pr_reason`.
An existing PR on another branch does not by itself resolve this branch.

For a CVE, first verify that it is publicly disclosed. Establish the CVE,
affected package or image, vulnerable version range, and fixed version from
public advisories. Compare them with the chosen branch's dependencies and
reachable code. If the component is absent, the version is unaffected, the
path is unreachable, or the fix is present, set `no_pr_reason`.

For a bug or task, verify the requested behavior against the chosen branch
and the issue's acceptance criteria. If the work is already done, belongs in
another repository, or is too ambiguous to implement safely, set
`no_pr_reason` and explain what is missing.

When a change is needed here, make the smallest focused fix, run relevant
checks, and produce the normal Code agent result so the post-script opens a
PR in this fork for human review. For this POC, do not change
`.github/workflows/` or `.fullsend/`; if the fix requires those paths, stop
with `no_pr_reason` for a maintainer to handle.

Use only public information in commits, PR descriptions, and output. Do not
copy internal Jira comments, customer details, or private fields into the
public repository. Keep no-PR explanations concise and evidence-based.
