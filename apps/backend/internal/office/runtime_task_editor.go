package office

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/kandev/kandev/internal/office/dashboard"
	rt "github.com/kandev/kandev/internal/office/runtime"
	"github.com/kandev/kandev/internal/office/shared"
	"github.com/kandev/kandev/internal/task/models"
	"github.com/kandev/kandev/internal/task/repository/repoerrors"
	taskservice "github.com/kandev/kandev/internal/task/service"
)

type runtimeTaskEditor struct{ *Services }

func (e runtimeTaskEditor) EditOfficeTask(ctx context.Context, run rt.RunContext, id string, edit rt.TaskEdit) error {
	project, err := e.Repo.EditableTaskProject(ctx, run.WorkspaceID, id)
	if err != nil {
		return err
	}
	value := *edit.Value
	switch edit.Property {
	case "title", "description", "parent":
		return e.editContent(ctx, run.WorkspaceID, project, id, edit)
	case "priority":
		switch value {
		case "critical", "high", "medium", "low":
		default:
			return fmt.Errorf("%w: invalid priority", rt.ErrInvalidTaskEdit)
		}
		return e.Dashboard.UpdateTaskPriority(ctx, id, value)
	case "project":
		if value != "" && !run.Capabilities.CanListProjects {
			return rt.ErrCapabilityDenied
		}
		if err := e.Repo.MoveEditableTaskProject(ctx, run.WorkspaceID, id, project, value); err != nil {
			return err
		}
		e.Dashboard.ProjectMembershipUpdated(ctx, id, run.WorkspaceID, value, project != value)
	case "user-assignee", "agent-assignee", "add-reviewer", "remove-reviewer", "add-approver", "remove-approver":
		return e.editParticipant(ctx, run, id, edit.Property, value)
	case "add-label", "remove-label":
		if edit.Property == "add-label" {
			_, err = e.Labels.AddLabelToTask(ctx, id, run.WorkspaceID, value)
		} else {
			err = e.Labels.RemoveLabelFromTask(ctx, id, run.WorkspaceID, value)
		}
		if err == nil {
			e.Dashboard.PublishTaskEdit(ctx, id, "labels")
		}
		return err
	case "add-blocker", "remove-blocker":
		if value == id {
			return fmt.Errorf("%w: a task cannot block itself", rt.ErrInvalidTaskEdit)
		}
		if _, err := e.Repo.EditableTaskProject(ctx, run.WorkspaceID, value); err != nil {
			return err
		}
		if edit.Property == "remove-blocker" {
			return e.Dashboard.RemoveTaskBlocker(ctx, id, value)
		}
		err := e.Dashboard.AddTaskBlocker(ctx, id, value)
		var cycle *dashboard.BlockerCycleError
		if errors.As(err, &cycle) {
			return fmt.Errorf("%w: %w", rt.ErrInvalidTaskEdit, cycle)
		}
		return err
	case "reopen", "resume":
		return e.Dashboard.UpdateTaskStatus(ctx, dashboard.TaskStatusUpdateRequest{TaskID: id, NewStatus: "todo", Comment: edit.Comment, ActorAgentID: run.AgentID, RunID: run.RunID, RequestID: edit.RequestID, ReopenIntent: true, ResumeIntent: edit.Property == "resume"})
	default:
		return rt.ErrInvalidTaskEdit
	}
	return nil
}

func (e runtimeTaskEditor) editContent(ctx context.Context, ws, project, id string, edit rt.TaskEdit) error {
	if e.TaskWriter == nil {
		return rt.ErrRuntimeDependencyMissing
	}
	req := taskservice.UpdateTaskRequest{OfficeEditScope: &models.OfficeTaskEditScope{WorkspaceID: ws, ProjectID: project}}
	value := *edit.Value
	fields := []string{edit.Property}
	switch edit.Property {
	case "description":
		req.Description = &value
	case "title":
		title := strings.TrimSpace(value)
		req.Title = &title
	case "parent":
		if value != "" {
			dest, err := e.Repo.EditableTaskProject(ctx, ws, value)
			if err != nil {
				return err
			}
			if dest != project {
				return rt.ErrTaskOutOfScope
			}
		}
		req.ParentID = &value
		fields = []string{"parent_id", "metadata"}
		if edit.Title != nil {
			title := strings.TrimSpace(*edit.Title)
			req.Title = &title
			fields = append(fields, "title")
		}
	}
	_, err := e.TaskWriter.UpdateTask(ctx, id, &req)
	if errors.Is(err, repoerrors.ErrOfficeTaskEditScope) {
		return rt.ErrTaskOutOfScope
	}
	if errors.Is(err, taskservice.ErrInvalidParent) || errors.Is(err, taskservice.ErrTaskTitleTooLong) {
		return fmt.Errorf("%w: %w", rt.ErrInvalidTaskEdit, err)
	}
	if err == nil {
		e.Dashboard.PublishTaskEdit(ctx, id, fields...)
	}
	return err
}

func (e runtimeTaskEditor) editParticipant(ctx context.Context, run rt.RunContext, id, property, value string) error {
	if property == "user-assignee" {
		caller, err := e.Agents.GetAgentInstance(ctx, run.AgentID)
		if err != nil {
			return err
		}
		if !shared.HasPermission(shared.ResolvePermissions(shared.AgentRole(caller.Role), caller.Permissions), shared.PermCanAssignTasks) {
			return rt.ErrCapabilityDenied
		}
		err = e.Dashboard.SetTaskAssigneeUser(ctx, id, value)
		if errors.Is(err, taskservice.ErrAssigneeCannotReachWorkspace) {
			return rt.ErrWorkspaceOutOfScope
		}
		return err
	}
	if value != "" {
		agent, err := e.Agents.GetAgentInstance(ctx, value)
		if err != nil || agent == nil || agent.ID != value || agent.WorkspaceID != run.WorkspaceID {
			return rt.ErrWorkspaceOutOfScope
		}
	}
	switch property {
	case "agent-assignee":
		return e.Dashboard.SetTaskAssigneeAsAgent(ctx, run.AgentID, id, value)
	case "add-reviewer":
		return e.Dashboard.AddTaskReviewer(ctx, run.AgentID, id, value)
	case "remove-reviewer":
		return e.Dashboard.RemoveTaskReviewer(ctx, run.AgentID, id, value)
	case "add-approver":
		return e.Dashboard.AddTaskApprover(ctx, run.AgentID, id, value)
	case "remove-approver":
		return e.Dashboard.RemoveTaskApprover(ctx, run.AgentID, id, value)
	}
	return rt.ErrInvalidTaskEdit
}
