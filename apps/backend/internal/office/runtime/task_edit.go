package runtime

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/kandev/kandev/internal/office/shared"
)

type TaskEditor interface {
	EditOfficeTask(context.Context, RunContext, string, TaskEdit) error
}

// TaskEdit selects one property mutation. Title and parent can be written together.
type TaskEdit struct {
	RequestID string  `json:"request_id,omitempty"`
	Property  string  `json:"property"`
	Value     *string `json:"value"`
	Title     *string `json:"title,omitempty"`
	Comment   string  `json:"comment,omitempty"`
}

var ErrInvalidTaskEdit = errors.New("invalid task update")

func (e TaskEdit) Validate() error {
	if e.RequestID != "" && e.Comment == "" {
		return fmt.Errorf("%w: request_id accompanies a comment", ErrInvalidTaskEdit)
	}
	if e.Value == nil {
		return fmt.Errorf("%w: value is required", ErrInvalidTaskEdit)
	}
	if e.Title != nil && (e.Property != "parent" || strings.TrimSpace(*e.Title) == "") {
		return fmt.Errorf("%w: a second title requires a parent update and a non-empty title", ErrInvalidTaskEdit)
	}
	if e.Comment != "" && e.Property != "reopen" && e.Property != "resume" {
		return fmt.Errorf("%w: comments accompany status, reopen or resume", ErrInvalidTaskEdit)
	}
	switch e.Property {
	case "description", "parent", "agent-assignee", "user-assignee", "project":
	case "reopen", "resume":
		if *e.Value != "" || (e.Property == "resume" && strings.TrimSpace(e.Comment) == "") {
			return fmt.Errorf("%w: resume requires a follow-up comment and no value", ErrInvalidTaskEdit)
		}
	case "title", "priority", "add-label", "remove-label", "add-blocker", "remove-blocker", "add-reviewer", "remove-reviewer", "add-approver", "remove-approver":
		if strings.TrimSpace(*e.Value) == "" {
			return fmt.Errorf("%w: %s requires a value", ErrInvalidTaskEdit, e.Property)
		}
	default:
		return fmt.Errorf("%w: unknown property %q", ErrInvalidTaskEdit, e.Property)
	}
	return nil
}

func (h *Handler) editTask(c *gin.Context) {
	run, _, ok := h.contextFromRequest(c)
	if !ok {
		return
	}
	var input TaskEdit
	if !bindClosedJSON(c, &input) {
		return
	}
	id := c.Param("id")
	err := h.actions.EditTask(c.Request.Context(), run, id, input)
	if err != nil {
		if input.Property == "resume" || input.Property == "reopen" {
			h.respondTaskStatusError(c, run, id, err)
		} else {
			h.respondRuntimeError(c, run, CapabilityUpdateTask, "task", id, err)
		}
		return
	}
	h.appendActionRunEvent(c.Request.Context(), run, CapabilityUpdateTask, "task", id)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (a *Actions) EditTask(ctx context.Context, run RunContext, id string, input TaskEdit) error {
	if !run.Capabilities.CanUpdateTasks {
		return ErrCapabilityDenied
	}
	if run.AgentID == "" || run.WorkspaceID == "" || !run.CanMutateTask(id) {
		return ErrTaskOutOfScope
	}
	if err := input.Validate(); err != nil {
		return err
	}
	if err := a.authorizeTaskWorkspace(ctx, run, id); err != nil {
		return err
	}
	if input.Property == "add-blocker" || input.Property == "remove-blocker" {
		if err := a.validateBlockerScope(ctx, run, []string{*input.Value}); err != nil {
			return err
		}
	}
	if a.deps.TaskEditor == nil {
		return fmt.Errorf("%w: task editor", ErrRuntimeDependencyMissing)
	}
	return a.deps.TaskEditor.EditOfficeTask(ctx, run, id, input)
}

func taskUpdateLevel(c Capabilities) int {
	if c.CanUpdateTasks {
		return 2
	}
	if c.CanUpdateTaskStatus {
		return 1
	}
	return 0
}

// Permission replacement can also restore inherited status access by omitting the key.
func checkTaskUpdateGrant(caller, before, after Capabilities) error {
	level := taskUpdateLevel(after)
	if level > taskUpdateLevel(before) && level > taskUpdateLevel(caller) {
		return shared.ErrForbidden
	}
	return nil
}
