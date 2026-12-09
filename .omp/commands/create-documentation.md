---
description: Create a documentation page that is accurate, readable, and written for humans.
argument-hint: "<path> [focus]"
---

# Create documentation

Target: `$ARGUMENTS`

Goal: produce a page a human can read once and act on. Every claim matches the code, every term is clear where it appears, and the reader reaches the task before a schema.

Read the target end to end, then read the code, config, and commands it describes. Record the real behavior before judging the text.

Use `multi-persona-document-review` for the accuracy loop: dispatch the ten reader perspectives, verify every finding against the repository, and separate documentation fixes from code gaps.

Rewrite once. Keep the verified claims, put the first practical task before the glossary, use tables for lookup and prose for the why, and keep the page to one job.

Then read `skill://humanize-reference-docs`. Address the reader as `you`, use contractions in the prose, keep table cells neutral, explain surprising behavior, and fix the heading hierarchy.

Run the writing audit:

```bash
python3 ~/.omp/agent/skills/writing-guidelines/scripts/audit.py <path>
```

Check every in-page anchor and heading level. Report the reviewers, findings, fixes, and code gaps. Do not commit.
