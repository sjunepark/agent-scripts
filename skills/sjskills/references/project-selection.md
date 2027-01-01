## Project selections

Profiles are named collections defined centrally in `agent-scripts`'s
`skill-registry.json`; `sjskills profiles` lists them. A project selects those
names, but cannot define new profiles in its manifest. It can independently add
skills from other repositories, or skills it develops in its own tree, with
`[[direct]]`, without changing the central registry or publishing those skills
in `agent-scripts`.

Inspect the access policy in `sjskills profiles` before selecting a profile.
`kicpa` is public; `kicpa-private` uses the enrolled private GitHub catalog.
Select both only when requested. Authenticated profiles and direct entries use
`access = "github-authenticated"`; omission means public. Use a CLI build that
supports access metadata; older executables can reject it. Declared source
names and URLs are public metadata, never a place for credentials.

Authenticated fetching requires Git, gh, and an existing login with repository
access. It accepts only GitHub.com shorthand or credential-free HTTPS sources.
The CLI uses controlled Git staging and the original gh configuration without
copying credentials. It refuses legacy/unsupported gh configuration before gh
can migrate it. On that error, report the requested `gh auth status` setup step;
do not start login, change accounts, or modify authentication configuration
without user authorization. Existing `GH_TOKEN`/`GITHUB_TOKEN` login also works.
A private fetch failure blocks its selected scope; do not omit that selection,
retry anonymously, or use status cache evidence to bypass it.

For example, using a placeholder source and skill name:

```toml
version = 1
profiles = ["dev"]

[[direct]]
name = "team-review"
source = "your-org/team-skills"
```

Use the source's actual skill name, not an alias. Repeat `[[direct]]` for more
skills, sorting entries by name and profile names alphabetically. Direct names
must be unique. Avoid redundant entries. A global selection or project profile
wins a name conflict and the plan reports `direct-shadowed`. Leave unrelated
entries alone. A profile also selected in this machine's `local.toml`
reports `profile-shadowed`. Keep it in the manifest for other machines.
Verify each global replacement before retiring a project copy.
A direct-only copy with no trusted record still needs an
explicit override to replace it.

For an intentional project exception, put a sorted, unique list such as
`preserve = ["team-tool"]` above any `[[direct]]` tables. The named skills
remain untouched in both project roots, even with `--override`. Missing
copies stay absent. Existing provenance stays in place. This never changes
the global baseline. Older clients reject the field.

Sources accept Git shorthand (`owner/repo[/path]`), credential-free
HTTPS, or a local skill directory; embedded credentials, URL queries, npm
specifiers, and other schemes are unsupported. Set optional `full_depth = true` only when deeper
source discovery is needed. Direct skills use copy mode and the registry's
default targets, currently project `.agents/skills` and `.claude/skills`;
per-entry manager, mode, target, and workflow fields are unsupported.

For a skill the project develops itself, point `source` at its directory with
a forward-slash path relative to `sjskills.toml`, such as
`source = "./skills/team-tool"`, and use its `SKILL.md` name. `apply` copies
the current tree; after editing it, `plan` reports an update. Prefer in-repo
paths: `../` and absolute paths work but warn as machine-specific. Do not point
at a generated `.agents/skills` or `.claude/skills` copy, and do not set
`access` or `full_depth`. A missing source or mismatched name makes `plan`
fail as invalid input; restore the directory or remove the entry. Switching an
installed skill between a remote and local source blocks as
`provenance-source-mismatch`: remove the entry and apply, then re-add it.
A renamed or transferred registry source migrates only through its registry
`formerIdentities`; never edit `.sjskills/state.json` or managed copies to
clear a mismatch.

For a direct-only project, omit `profiles` or use `profiles = []`, and include
at least one `[[direct]]` entry. Create that manifest directly when adoption is
requested: `sjskills init` requires a profile and cannot initialize this case.
For an existing manifest, edit the requested selection in place rather than
rerunning `init`. Keep the manifest as committed project configuration; commit
only when authorized. Review `sjskills plan` after configuration, and apply
only when installation or synchronization was requested.
