# Workspace Task Operations

List tasks:

```bash
$KANDEV_CLI kandev tasks list
$KANDEV_CLI kandev tasks list --status todo
$KANDEV_CLI kandev tasks list --assignee A-1
$KANDEV_CLI kandev tasks list --project P-12
```

Read a task conversation:

```bash
$KANDEV_CLI kandev tasks conversation --id T-1
```

Use conversation reads sparingly because comments can be long. Prefer the wake payload when it contains the needed context.

For Office task creation, see [`kandev-protocol/SKILL.md`](../../kandev-protocol/SKILL.md) for supported flags, blocker scope, and workspace modes.

When `update_task` is available, use `kandev task update --id <task> --title "New title"` or `--parent <task>`. Title and parent can be set together. Other edits take one property per invocation: `--description`, `--priority`, `--project`, `--agent-assignee`, `--user-assignee`, `--add-label` / `--remove-label`, `--add-blocker` / `--remove-blocker`, `--add-reviewer` / `--remove-reviewer`, and `--add-approver` / `--remove-approver`. An explicit empty assignee, parent or project clears the field. Use `--reopen` or `--resume --comment "..."` for follow-up work. Repeated status or resume comments with the same content in one run share a retry identity. To send a distinct follow-up with the same text, supply a new `--request-id` and reuse that ID if retrying. Assignment and review gates still apply.

Use `kandev task update --status <status>` for signed status changes. Office agents cannot move tasks between workflow steps or archive tasks; ask a human or admin for those actions.
