---
status: active
system: office
created: 2026-12-02
owners:
  - kandev
---

# Updating Office tasks

## Overview

Managers can delegate maintenance of a task card to an Office agent. The contract covers ordinary Office task edits listed below. Run control, decisions and retirement have their own authority.

## Requirements

### REQ-OFFICE-TASK-ORGANIZATION-001: Update Office task properties from a scoped run

As a manager, I can enable **Update tasks** for any Office agent and know which edits it can make.

- **AC-OFFICE-TASK-ORGANIZATION-001.1:** A single permission controls the signed task update command. Inherit preserves the existing role default of status updates only. Allow enables supported property edits, subject to the agent's other permissions. Deny blocks task updates including status. A manager can restore Inherit. Agents configured before the feature keep their current status access until configured otherwise.
- **AC-OFFICE-TASK-ORGANIZATION-001.2:** An authorized agent can update title, description, priority, agent assignee, human assignee, project and parent. It can attach or remove labels, blockers, reviewers and approvers, mirroring the editable properties on the Office card. Explicit clearing follows the corresponding editor's rules and omitted fields retain their values.
- **AC-OFFICE-TASK-ORGANIZATION-001.3:** An authorized agent can update status with an optional comment, reopen work and resume with the required follow-up comment. Existing agent workflow transitions, approval gates, assignment rights and participant-management permissions apply. Submitting a review verdict and administering workflow steps are separate actions.
- **AC-OFFICE-TASK-ORGANIZATION-001.4:** Only tasks within the authenticated run's mutation scope and workspace can be updated. Destination resources must be accessible and compatible with the requested edit. An inaccessible target, invalid relation, insufficient permission or revoked grant cannot cause a partial property change or enqueue new work.
- **AC-OFFICE-TASK-ORGANIZATION-001.5:** The existing command advertises the supported edits, gives an actionable refusal and identifies pending workflow gates. Successful edits persist and reach Office subscribers. The run activity identifies the actual agent. Repeating an edit after a lost response must not duplicate comments or wakeups.

## Scope

Private chats can later use this same contract. This change adds no authority for retiring, archiving or deleting work, overriding a required decision, arbitrary workflow-step jumps or managing a running process. Existing standalone comments, reviews and other commands keep their own contracts.
