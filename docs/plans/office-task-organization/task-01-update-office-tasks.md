---
id: "01-update-office-tasks"
title: "Support scoped Office task updates"
status: done
wave: 1
depends_on: []
plan: plan.md
requirements:
  - REQ-OFFICE-TASK-ORGANIZATION-001
acceptance_criteria:
  - AC-OFFICE-TASK-ORGANIZATION-001.1
  - AC-OFFICE-TASK-ORGANIZATION-001.2
  - AC-OFFICE-TASK-ORGANIZATION-001.3
  - AC-OFFICE-TASK-ORGANIZATION-001.4
  - AC-OFFICE-TASK-ORGANIZATION-001.5
system_design:
  - ../../specs/office/system-design/task-organization.md
---

# Implement Office task updates

## Scope

Implement the [field and authority matrix](../../specs/office/system-design/task-organization.md). Task retirement and private chat are independent.

## Acceptance

1. Save, revoke and inherit the permission for any role. Verify fresh, persisted and pre-upgrade agents with signed credentials. Cover both status endpoints after revocation and prove an agent cannot grant itself wider rights.
2. Run each documented update against a disposable workspace. Verify persisted fields, visible board state and agent-attributed events. Include clears, participant changes, assignment side effects, a gated completion, reopen/resume, a reparent cycle and a combined title/parent failure.
3. Reject foreign, inaccessible and stale resources, missing assignment or participant authority, attempts to bypass approvals, retirement commands and unsupported field combinations. Exercise a concurrent membership change and a lost response during a wake-producing update. Verify the count of downstream runs and comments.

## Implementation locations

Permission catalog and role resolution in `apps/backend/internal/office/shared/`, settings in `internal/office/dashboard/`, signed actions in `internal/office/runtime/` and CLI in `apps/backend/cmd/agentctl/kandev_task.go`. Use existing task, label, dependency and workflow services for persistence. Update the Office task skill references and `docs/public/office-agents.md`. Cover the permission editor and a board update in the Office Playwright suite.

## ASCII UI preview

```text
Update tasks     [ Inherit: status updates only v ]
                 Allow editing task properties or deny task updates.
```

## Verification commands

From `apps/backend`:

```sh
go test -tags fts5 ./internal/office/shared ./internal/office/runtime ./internal/office/dashboard ./internal/office/labels ./cmd/agentctl
go test -tags fts5 ./internal/task/repository/sqlite ./internal/task/service -run 'TaskOrganization|OfficeTaskUpdate|TaskFieldUpdates|TaskTitle|Reparent'
```

From the repository root:

```sh
make test-e2e
python scripts/list-docs.py validate
python scripts/lint-spec-files.py --all
```

## Results

Eight Chromium tests passed against locally built Kandev and agentctl binaries on Windows. The two new cases cover signed CLI edits, QA gates, duplicate resume delivery and live permission changes from the settings UI. The six existing cases cover approval workflows, workspace settings and signed runtime actions.

The Office Go suites and focused repository, task service and CLI tests passed. The web build, TypeScript check and lint of the changed frontend files passed. The full agentctl suite reported two unrelated failures in its POSIX GitHub CLI shim tests on Windows. The full `make test-e2e` suite was not run on this host.
