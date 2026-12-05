---
status: draft
system: office
created: 2026-12-05
owners:
  - kandev
---

# Child tasks across assignments

## Overview

An agent coordinating work in project chat may need to create a child under an
open task assigned to a teammate. Today, even with task creation enabled, the
request can fail with `task out of scope` because the parent falls outside the
agent’s writable tasks. Reassigning the parent would interrupt its owner’s work.

This proposal gives a project manager a way to authorize that specific action
for an agent. The existing [project chat requirements](agent-chat.md) define
project selection, visibility and caller attribution.

## Requirements

### REQ-OFFICE-CROSS-ASSIGNMENT-CHILD-001: Scoped child creation

An agent with task creation enabled and a grant to create children across
assignments in the selected project can delegate a child while the teammate
continues to own the parent.

#### Acceptance criteria

- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.1:** Given both permissions and an
  open, unarchived delivery task assigned to a teammate, creating a child shall
  record the requested parent, project, assignee and originating run. Either
  supported child-creation entry point shall enforce the same checks.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.2:** The parent shall retain its
  owner, status, reviewers and approvers. Existing assignment, dependency and
  nesting limits shall apply to the child.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.3:** The service shall reject the
  request when the caller has only project read access, lacks task creation,
  or loses the cross-assignment grant before the request is processed.
  A rejected request shall persist no child.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.4:** The service shall reject a
  parent in another project or workspace, a completed or archived parent,
  or an internal chat task, even if its identifier is known.

## Scope

The grant applies only to child creation. Editing or reassigning the parent
and recording review decisions use their existing permissions. Agents can
continue creating children under their own tasks according to existing rules.
