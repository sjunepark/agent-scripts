---
name: teach-project
description: "Create or refresh a standalone HTML lesson about a project's architecture, technology stack, data structures and design at a specific Git commit. Excludes routine documentation maintenance and chat-only explanations. Explicit invocation only."
disable-model-invocation: true
---

# Teach Project

Write in English by default for someone who can read code but knows nothing
about this project. Aim for a reader who can close the page, sketch the system
from memory, trace a change through it and explain the design choices behind
the behavior. Start at a high level, then teach how the implementation works.

## Choose the source commit

Resolve the requested revision once, defaulting to HEAD. From the repository
root, use `git rev-parse --verify --end-of-options '<rev>^{commit}'` with the
actual revision safely quoted. If it fails, report the missing revision and
leave the lesson untouched.

Use that full commit ID for all evidence, even on a dirty checkout. Inspect
the tree with `git ls-tree -r --name-only <sha>`, search with
`git grep -e <pattern> <sha> --` and read with `git show <sha>:<path>`.
Never switch revisions or stage changes. Use docs for orientation, then check
boundaries, state ownership and behavior against entry points, wiring, tests
and configuration at the same commit. Distinguish what the code does from
proposals and inferred motives.

## Build a lesson around the design

- Open with a question a user of the project might have. Draw a compact map
  of the whole system unless the reader requested a narrower scope. Name the
  entry points, important boundaries, owners of state and outside services.
  Label connections with what crosses them.
- Teach the technology stack in context. Verify the languages, frameworks,
  libraries, storage and communication mechanisms against manifests and
  actual entry points. Show which parts run together, which are optional and
  which belong only to tooling or an older implementation.
- Carry a concrete example through the important subsystems. Show how the same
  information looks at different stages, who changes it and what survives a
  restart. Include another path when the first misses a major responsibility.
- Open up the core data structures and algorithms. Show actual type or schema
  names, keys and values, how a lookup or update works, and the invariant it
  preserves. Explain why a representation fits its workload and what it costs.
  Choose examples that reveal the project's design, such as one edit that
  splits a range or a retry that leaves a record unchanged.
- Work through a failure, edge case or competing design. Trace the mechanism
  that determines the outcome, and show how the project tests it. Explain
  observable tradeoffs without attributing undocumented intent. Let the
  reader predict a result, then reveal the reasoning.
- Scale the depth to the project's substance. A stack list, directory tour or
  single usage walkthrough alone leaves the design unexplained. Group chapters
  by the questions they answer. Make the main text and diagrams sufficient
  on their own. Keep annotated source links and occasional short excerpts
  in collapsible notes near the relevant explanation. Use permalinks to the
  pinned commit when the host is known. Never expose credentials.

## Choose how to teach each idea

Aim for an illustrated technical textbook. If the reader has to draw a
diagram mentally to follow a paragraph, draw it for them.

- Show structure in the project's own terms. Put a file tree beside what it
  represents, draw the ranges an index covers or group components by process.
- Demonstrate behavior. Align concurrent actions on a common timeline. For
  a non-obvious algorithm, let the reader change an input or step through
  the work and see what changes, what stays put and why. Prefer a static
  comparison when both states are easier to understand side by side.
- Use prose for reasoning, consequences, exceptions and tradeoffs. Give it
  room when the explanation needs it. Let a figure replace the part it shows.
  A caption should point out what to notice. Avoid repeating the same lesson
  in a diagram, a caption and a paragraph.

## Deliver one reading page

Default to `docs/learning/architecture.html`. Treat the page as a historical
snapshot. Show the full commit ID, commit date and scope near the title and
say that later changes are outside the lesson. Refresh only on invocation,
rechecking the whole explanation before updating the commit. Preserve unrelated
files and local edits. Leave active docs, navigation, agent instructions and
automation alone. If the project automatically publishes that directory,
choose a private project-local location outside the published tree and say why.

Make the file readable offline from disk. Inline styles and diagrams and keep
the main story visible without scripts. Use one system sans-serif family
throughout. Have headings, code, formulas, diagram labels and controls inherit
it. Use spacing, size and weight for hierarchy and tabular figures for numbers.
Use a calm reading column, descriptive headings and linked chapters with a
contents list for longer lessons. Reflow diagrams on small screens or provide
an equivalent linear view. Keep diagrams readable without color. Escape source
text and use illustrative data in place of sensitive values.

Verify diagrams, type names, excerpts and example outcomes against the pinned
sources. Run small synthetic examples where practical. Check the commit, date, source
paths, internal links and absence of network dependencies. Where rendering is
available, inspect wide and narrow views for clipped labels and overflow.
Exercise interactive examples by keyboard, check each outcome and confirm
the lesson still makes sense without scripts. Report the file, target commit
and any verification gaps.
