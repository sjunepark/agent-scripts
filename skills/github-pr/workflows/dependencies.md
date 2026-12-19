# Monthly dependency maintenance

Run on request. For cpaikr, read the [dependency policy](https://github.com/cpaikr/.github/blob/main/docs/dependency-policy.md)
and each target project's instructions. A maintenance or triage request alone
is read-only. Keep the user's repository and merge scope throughout the run.

## Find the work

1. For an organization request, enumerate accessible non-archived repositories
   with paginated GitHub results. For named projects, inspect only those.
   Report inaccessible repositories and incomplete queries as coverage gaps.
2. Collect open Renovate and Dependabot PRs by verified bot identity. Inspect
   open security alerts where permitted, including projects without Renovate.
   Prioritize security fixes even outside the monthly window. Flag alerts
   without fixes and identify duplicate proposals for the same vulnerability.
3. Check each participating project's Dependency Dashboard for blocked updates,
   pending majors and configuration errors. Distinguish scheduled work from
   failed scans. Leave dashboard approvals, forced updates and app permissions
   unchanged unless specifically requested.

## Decide per PR

- Inspect the exact base and head, changed manifests, lockfile and transitive
  changes. Review release notes and compatibility for each grouped update.
  Check new install scripts, sources, action pins and workflow permissions.
  A patch can change release behavior or financial calculations.
- Verify relevant tests actually ran on the candidate. Flag missing or skipped
  bot jobs. If a required check is owner-only, hold the PR until a maintainer
  runs the existing approved validation on the exact reviewed head. Never
  bypass the gate or automatically dispatch privileged jobs.
  Use an isolated checkout without credentials for additional tests
  when safe. Never expose secrets or weaken trust checks to run a bot PR.
- Apply the skill's review policy per PR. Report high-risk changes separately
  from routine updates. A dashboard approval allows proposal creation only.
- Merge only within an explicit landing request. Follow the feedback and merge
  route for each eligible PR, matching the verified head. After a merge,
  refresh any remaining PRs against the changed base and verify post-merge
  checks. Continue independent projects if another PR is blocked.

Summarize coverage, urgent gaps, merged and ready PRs, blocked items and
decisions needed. Include links and test evidence. Keep private findings
out of public repositories and comments.
