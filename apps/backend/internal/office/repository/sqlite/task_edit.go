package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	internaldb "github.com/kandev/kandev/internal/db"
	"github.com/kandev/kandev/internal/db/dialect"
	"github.com/kandev/kandev/internal/office/shared"
)

// EditableTaskProject resolves only cards shown on the ordinary Office board.
func (r *Repository) EditableTaskProject(ctx context.Context, workspaceID, taskID string) (string, error) {
	ph, hidden := systemTasksPlaceholders()
	q := `SELECT COALESCE(t.project_id,'') FROM tasks t ` + systemTasksJoin + ` WHERE t.id=? AND t.workspace_id=?
 AND t.archived_at IS NULL AND t.is_ephemeral=0 ` + andNotAutomationOriginT + ` AND COALESCE(w.workflow_template_id,'') NOT IN (` + ph + `)`
	var project string
	err := r.ro.GetContext(ctx, &project, r.db.Rebind(q), append([]interface{}{taskID, workspaceID}, hidden...)...)
	if errors.Is(err, sql.ErrNoRows) {
		return "", shared.ErrForbidden
	}
	return project, err
}

// MoveEditableTaskProject keeps a card in the same project as its parent and children.
func (r *Repository) MoveEditableTaskProject(ctx context.Context, workspace, id, from, to string) error {
	var options *sql.TxOptions
	if dialect.IsPostgres(r.db.DriverName()) {
		options = &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	}
	tx, err := r.db.BeginTxx(ctx, options)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err = internaldb.LockTaskHierarchy(ctx, tx, r.db.DriverName(), r.db.Rebind, nil, []string{id}); err != nil {
		return err
	}
	if to != "" {
		q := "SELECT id FROM office_projects WHERE id=? AND workspace_id=? AND status!='archived'"
		if dialect.IsPostgres(r.db.DriverName()) {
			q += " FOR SHARE"
		}
		var found string
		err = tx.GetContext(ctx, &found, r.db.Rebind(q), to, workspace)
		if errors.Is(err, sql.ErrNoRows) {
			return shared.ErrForbidden
		}
		if err != nil {
			return err
		}
	}
	result, err := tx.ExecContext(ctx, r.db.Rebind(`UPDATE tasks SET project_id=?,updated_at=CURRENT_TIMESTAMP
 WHERE id=? AND workspace_id=? AND COALESCE(project_id,'')=? AND archived_at IS NULL AND is_ephemeral=0
 AND NOT EXISTS(SELECT 1 FROM tasks rel WHERE (rel.id=tasks.parent_id OR rel.parent_id=tasks.id) AND COALESCE(rel.project_id,'')<>?)`), to, id, workspace, from, to)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("%w: check project membership of the task, parent and children", shared.ErrForbidden)
	}
	return tx.Commit()
}
