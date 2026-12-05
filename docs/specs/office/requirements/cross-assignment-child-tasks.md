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

### Choosing a handoff

**Ask the current owner** when they need to decide what work is warranted,
choose an approach, or define what would count as success. For example, ask
the owner of a failing test to investigate and report back when the cause is
unknown. Project access in chat and **Assign tasks** already support this
[request and report-back flow](agent-chat.md#req-office-agent-chat-002-send-and-follow-a-message).

**Create the child directly** when the scope, acceptance criteria and intended
assignee are already agreed. For example, once the team has agreed on a fix,
the coordinating agent can assign its implementation under the original task.
The owner continues to oversee the parent and its review.

## Requirements

### REQ-OFFICE-CROSS-ASSIGNMENT-CHILD-001: Scoped child creation

We propose using the existing combination of **Project access in chat** for
the selected project, **Create tasks**, and **Assign tasks** to authorize
direct creation across assignments. This expands what that combination
permits today. The handoff choice above is workflow guidance. The service
enforces authorization when it processes the request.

#### Acceptance criteria

- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.1:** Given all three grants and an
  open, unarchived delivery task assigned to a teammate, creating a child shall
  record the requested parent, project, assignee and originating run. Either
  supported child-creation entry point shall enforce the same checks.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.2:** The parent shall retain its
  owner, status, reviewers and approvers. Existing assignment, dependency and
  nesting limits shall apply to the child.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.3:** The service shall reject the
  direct creation request when the caller lacks any required grant at the
  time of creation, including one revoked after the chat run started.
  A rejected request shall persist no child.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.4:** The service shall reject a
  parent in another project or workspace, a completed or archived parent,
  or an internal chat task, even if its identifier is known.
- **AC-OFFICE-CROSS-ASSIGNMENT-CHILD-001.5:** An agent with project chat
  access and **Assign tasks** shall still be able to ask the current owner
  to act and report back, even when the requesting agent lacks **Create tasks**.

## Open question

Do teams need to grant all three existing permissions while reserving
cross-assignment child creation for a smaller group? If so, a separate
project-level opt-in could express that distinction. The proposed starting
point uses the existing controls.

## Scope

The proposed authorization applies only to child creation. Editing or reassigning
the parent and recording review decisions use their existing permissions. Agents can
continue creating children under their own tasks according to existing rules.
