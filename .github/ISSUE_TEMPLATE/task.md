---
name: Task
about: One PR-sized unit of work
title: "[S2.22] "
labels: ["type:task", "product:POS"]
type: Task
---

<!-- Search all issue states first; use the next free ID (never reuse). Add label stage:<id>. Set parent story, blocked-by links, Project #1 Status Todo. -->

## Summary

## Scope

<!-- Files / packages touched, e.g. apps/api/services/sales. Out of scope. -->

## Expected outcome

## Requirements

<!-- FR ids, e.g. FR-POS-04.2. Quote them in the commit body. -->

## Acceptance criteria

<!-- Each names its proof. -->

## Definition of Done

- [ ] PR merged via review, `Closes #N`
- [ ] RED test then GREEN commit; hash recorded (or `n/a (reason)`)
- [ ] CI jobs `image`, `go`, `web` green
- [ ] Acceptance criteria met with the named proof
- [ ] No secrets, tokens or PII in code, logs or fixtures
- [ ] Migration added with Up and Down if schema changed
- [ ] `ponytail:` comment and issue for any deliberate ceiling

## Dependencies

<!-- Use "blocked by" links. -->
