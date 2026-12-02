import { execFile } from "node:child_process";
import path from "node:path";
import { promisify } from "node:util";
import { test, expect } from "../../fixtures/office-fixture";

const runFile = promisify(execFile);

test("the signed CLI edits a card, preserves assignment and review gates, and deduplicates a resume", async ({
  apiClient,
  officeApi,
  officeSeed,
  backend,
}) => {
  const agent = await officeApi.createAgent(officeSeed.workspaceId, {
    name: "Task editor",
    role: "worker",
  });
  const agentId = String(agent.id);
  await officeApi.updateAgent(agentId, {
    permissions: JSON.stringify({
      can_update_tasks: true,
      can_assign_tasks: false,
      can_approve: false,
    }),
  });
  const makeCard = (title: string) =>
    apiClient.createTask(officeSeed.workspaceId, title, { workflow_id: officeSeed.workflowId });
  const card = await makeCard("Original");
  const parent = await makeCard("Milestone");
  const blocker = await makeCard("Dependency");
  const run = await apiClient.seedRun({
    agentProfileId: agentId,
    status: "claimed",
    reason: "task_assigned",
    taskId: card.id,
  });
  const { token } = await apiClient.mintRuntimeToken({
    workspaceId: officeSeed.workspaceId,
    agentProfileId: agentId,
    runId: run.run_id,
    taskId: card.id,
    capabilities: JSON.stringify({
      update_task_status: true,
      list_projects: true,
      allowed_task_ids: [card.id, blocker.id],
    }),
  });
  const bin = path.resolve(
    __dirname,
    "../../../../../apps/backend/bin",
    process.platform === "win32" ? "agentctl.exe" : "agentctl",
  );
  const cmd = (...args: string[]) =>
    runFile(bin, ["kandev", "task", "update", ...args], {
      env: {
        ...process.env,
        KANDEV_API_URL: backend.baseUrl,
        KANDEV_API_KEY: token,
        KANDEV_TASK_ID: card.id,
        KANDEV_RUN_ID: run.run_id,
      },
      windowsHide: true,
    });
  const read = async () => (await officeApi.getTask(card.id)).task as Record<string, unknown>;
  await cmd("--description", "Play through the encounter");
  await cmd("--priority", "high");
  await cmd("--title", "First playable", "--parent", parent.id);
  expect(await read()).toMatchObject({
    title: "First playable",
    description: "Play through the encounter",
    priority: "high",
    parentId: parent.id,
  });
  await expect(cmd("--title", "Invalid move", "--parent", card.id)).rejects.toThrow();
  expect((await read()).title).toBe("First playable");
  for (const [field, value] of [
    ["label", "playtest"],
    ["blocker", blocker.id],
  ]) {
    await cmd("--add-" + field, value);
    await cmd("--remove-" + field, value);
  }
  for (const field of ["agent-assignee", "add-reviewer", "add-approver"]) {
    await expect(cmd("--" + field, officeSeed.agentId)).rejects.toThrow();
  }
  await expect(cmd("--user-assignee", "")).rejects.toThrow();
  await cmd("--parent", "");
  const project = await officeApi.createProject(officeSeed.workspaceId, "Milestone tracking");
  await cmd("--project", String(project.id));
  expect((await read()).projectId).toBe(project.id);
  await cmd("--project", "");
  await officeApi.updateAgent(agentId, {
    permissions: JSON.stringify({ can_update_tasks: true, can_assign_tasks: true, can_approve: true }),
  });
  await cmd("--user-assignee", "");
  await cmd("--agent-assignee", "");
  await cmd("--add-reviewer", officeSeed.agentId);
  await cmd("--remove-reviewer", officeSeed.agentId);
  await cmd("--add-approver", officeSeed.agentId);
  await expect(cmd("--status", "done")).rejects.toThrow();
  expect((await read()).status).toBe("in_review");
  await cmd("--remove-approver", officeSeed.agentId);
  await cmd("--reopen");
  await cmd("--status", "in_review");
  await cmd("--resume", "--comment", "Retest the Windows build");
  await cmd("--resume", "--comment", "Retest the Windows build");
  const comments = (await fetch(
    backend.baseUrl + "/api/v1/office/tasks/" + card.id + "/comments",
  ).then((r) => r.json())) as { comments: { body: string }[] };
  expect(comments.comments.filter((c) => c.body === "Retest the Windows build")).toHaveLength(1);
});

test("a saved task update permission controls a scoped run and survives reload", async ({
  testPage,
  apiClient,
  backend,
  officeSeed,
}) => {
  const task = await apiClient.createTask(officeSeed.workspaceId, "Before update", {
    workflow_id: officeSeed.workflowId,
  });
  const { token } = await apiClient.mintRuntimeToken({
    workspaceId: officeSeed.workspaceId,
    agentProfileId: officeSeed.agentId,
    runId: "permission-round-trip",
    taskId: task.id,
  });
  const edit = () =>
    fetch(`${backend.baseUrl}/api/v1/office/runtime/tasks/${task.id}`, {
      method: "PATCH",
      headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" },
      body: JSON.stringify({ property: "title", value: "Updated from the run" }),
    });
  const path = `/office/agents/${officeSeed.agentId}/permissions`;
  await testPage.goto(path);
  const control = testPage.getByRole("combobox", { name: "Update tasks" });
  await expect(control).toHaveValue("inherit");
  const save = async (value: string) => {
    await control.selectOption(value);
    const button = testPage.getByRole("button", { name: "Save Permissions" });
    await button.click();
    await expect(button).toBeHidden();
  };
  try {
    expect((await edit()).status).toBe(403);
    await save("true");
    const result = await edit();
    expect(result.status, await result.text()).toBe(200);
    await testPage.goto(`/office/tasks/${task.id}`);
    await expect(testPage.getByText("Updated from the run", { exact: true }).first()).toBeVisible();
    await testPage.goto(path);
    await expect(control).toHaveValue("true");
    await save("false");
    expect((await edit()).status).toBe(403);
    expect((await apiClient.runtimeUpdateTaskStatus(token, task.id, "in_review")).status).toBe(403);
  } finally {
    await testPage.goto(path);
    if ((await control.inputValue()) !== "inherit") await save("inherit");
  }
  expect((await edit()).status).toBe(403);
  expect((await apiClient.runtimeUpdateTaskStatus(token, task.id, "in_review")).status).toBe(200);
});
