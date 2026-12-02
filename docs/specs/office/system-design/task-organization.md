---
status: current
system: office
requirements:
  - REQ-OFFICE-TASK-ORGANIZATION-001
---

# Office task update authority

## Permission resolution

Expose `can_update_tasks` as **Update tasks** in the existing agent permission editor. Resolve three cases before evaluating either the existing signed status route or the expanded signed update route.

| Effective setting | Existing status command | Expanded edits |
| --- | --- | --- |
| Inherit (no override) | Current role behavior | Off |
| Allow | Current agent workflow rules | Allowed subject to task and action guards |
| Deny | Denied | Denied |

Keep explicit false distinguishable from an absent key through API, config import/export, save, reset and restart. Existing roles inherit status-only access. Old run tokens do not gain broader rights merely because they contain `update_task_status`. Recheck current settings on each mutation, including the legacy status URL. Retain the existing restrictions on granting capabilities to other agents.

## CLI and field contract

Extend `kandev task update`. Preserve its existing `--id` fallback and `--status ... [--comment ...]` interface. Use one signed property-update endpoint alongside the compatibility status route. Keep the payload closed. Reject unknown or incompatible fields before the first side effect. Support one edit per invocation, plus the combinations the operation requires (status with comment, resume with comment) and an atomic title/parent edit per the original proposal. This avoids composing a sequence of independently committing workflow operations as one apparent transaction.

| Edit supported by the Office card | CLI flags | Mutation contract |
| --- | --- | --- |
| Title and description | `--title`, `--description` | Apply existing content-edit validation, current task state restrictions and board updates. Keep the original conversation. |
| Priority | `--priority` | Use the Office priority service and its accepted values. |
| Human and agent assignees | `--user-assignee`, `--agent-assignee` | Distinguish clear from omitted, check workspace membership and assignment authority. Set only the selected assignee field. |
| Project and parent | `--project`, `--parent` | Honor supported clear and detach paths. Require access to the destination and preserve project/hierarchy consistency. Reject a project change that would strand a parent or child across the project boundary. Use the existing hierarchy lock, cycle validation and workspace inheritance behavior. |
| Labels and blockers | `--add-label` / `--remove-label`, `--add-blocker` / `--remove-blocker` | Use existing task-label and dependency services. Validate workspace and relation visibility. Refuse blocker cycles. |
| Reviewers and approvers | `--add-reviewer` / `--remove-reviewer`, `--add-approver` / `--remove-approver` | Supply the authenticated agent ID to the existing participant mutators. Their `can_approve` check, workflow seat and session handling remain authoritative. |
| Status, reopen and resume | `--status`, `--reopen`, `--resume`, `--comment` | Use the agent status path. Preserve the existing legacy command's behavior. Carry reopen/resume intent and enforce the required resume comment. Return pending QA gates to the caller. |

The supported fields come from the [Office task properties](../../../../apps/web/components/task/simple/task-properties.tsx), the [Office task content editing tests](../../../../apps/web/e2e/tests/office/task-content-editing.spec.ts) and the [dashboard update handler](../../../../apps/backend/internal/office/dashboard/handler.go). A new field in a human-facing DTO requires explicit review before it becomes writable by agents.

## Authority, writes and recovery

Derive caller, workspace and source task scope from the signed run. Reuse `CanMutateTask` and the existing [run authority contract](taskless-coordinator-authority-01.md). Check each referenced resource, including project destinations, agent profiles and users. Workspace membership alone cannot expand project-specific run authority. Recheck mutable membership at the write boundary. Use agent-aware assignment, participant and status services. Human administrative paths are inappropriate for signed runs.

Use the existing field writer for atomic content/parent edits and the canonical Office handlers' underlying services for other operations. Do not copy the dashboard's sequential multi-write dispatcher. Emit the normal board events only for committed changes. Preserve existing status-gate outcomes such as a transition to review. Where an edit can create a comment or schedule a run, preserve the operation identity across retries and test for a single side effect. Return one scope refusal for missing and inaccessible IDs.

## Verification mapping

| Criteria | Evidence |
| --- | --- |
| AC-OFFICE-TASK-ORGANIZATION-001.1, AC-OFFICE-TASK-ORGANIZATION-001.4 | Stored settings round-trip, legacy token, live revocation and cross-scope fixtures |
| AC-OFFICE-TASK-ORGANIZATION-001.2, AC-OFFICE-TASK-ORGANIZATION-001.3 | Table-driven coverage of every edit above and negative tests of assignment, participant and workflow guards |
| AC-OFFICE-TASK-ORGANIZATION-001.5 | Signed CLI-to-board fixture, workflow refusal and lost-response retry |
