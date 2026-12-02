---
created: 2026-12-02
status: implemented
requirements:
  - REQ-OFFICE-TASK-ORGANIZATION-001
system_design:
  - ../../specs/office/system-design/task-organization.md
---

# Office task updates

Deliver the permission and signed CLI support in a standalone PR. The field inventory and permission matrix are in the [system design](../../specs/office/system-design/task-organization.md). The [requirements](../../specs/office/requirements/task-organization.md) define the outcomes.

## Delivery order

[Implement and verify task updates](task-01-update-office-tasks.md). First establish legacy and explicit permission behavior on both signed routes. Then connect field groups to their existing services and test the command through the board. No private chat dependency.

## ASCII UI preview

```text
Update tasks     [ Inherit: status updates only v ]
                 Allow editing task properties or deny task updates.
```

Use the same control and help text on desktop and phone. Show Allow, Deny and the inherited status-only behavior explicitly (AC-OFFICE-TASK-ORGANIZATION-001.1).

## Risks and verification

The highest-impact regressions are changing every existing agent's access on upgrade, weakening a QA gate or dispatching duplicate work after a retry. The [work order](task-01-update-office-tasks.md) covers each with disposable signed runs.
