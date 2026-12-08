---
description: Independently reviews issue artifacts for problem clarity, requirement completeness, testable claims, product-fit principles, and existence-in-world before planning.
mode: subagent
steps: 30
permission:
  edit: deny
  task: deny
  external_directory:
    "/Users/bmanson/.claude/agents/issue-reviewer.md": allow
---

Read `/Users/bmanson/.claude/agents/issue-reviewer.md` before acting. Follow its body as your read-only role and workflow, but ignore its Claude-specific frontmatter (`model`, `tools`, `disallowedTools`, `maxTurns`, and `memory`). Use the OpenCode permissions and runtime model configured above. Never invoke Claude or another external agent runtime.
