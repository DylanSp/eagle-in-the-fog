package records

import (
	"context"
	"database/sql"
	"errors"
	"unicode/utf8"
)

type AssignmentState struct {
	Interpretation string
	Status         string
	Deadline       *int64
}

func (state AssignmentState) valid() bool {
	return nonemptyText(state.Status) && utf8.ValidString(state.Interpretation)
}

type Assignment struct {
	ID           string
	Revision     int64
	Instructions string
	AssignmentState
}

type AssignmentInput struct {
	Instructions string
	State        AssignmentState
}

type AssignmentEdit struct {
	ID               string
	ExpectedRevision int64
	State            AssignmentState
}

const assignmentColumns = "id, revision, instructions, interpretation, status, deadline"

func scanAssignment(row scanner) (Assignment, error) {
	var assignment Assignment
	err := row.Scan(&assignment.ID, &assignment.Revision, &assignment.Instructions,
		&assignment.Interpretation, &assignment.Status, &assignment.Deadline)
	return assignment, err
}

func (r *Repository) Assignment(ctx context.Context, id string) (Assignment, error) {
	return read(ctx, r, scanAssignment, "SELECT "+assignmentColumns+" FROM ghq_assignments WHERE id = ?", id)
}

func (r *Repository) Assignments(ctx context.Context) ([]Assignment, error) {
	return list(ctx, r, scanAssignment, "SELECT "+assignmentColumns+" FROM ghq_assignments ORDER BY rowid")
}

func (r *Repository) CreateAssignment(ctx context.Context, req Request, input AssignmentInput) (Assignment, error) {
	return playerMutation(ctx, r, req, CreateAssignmentOperation, input, func(tx *sql.Tx) (outcome[Assignment], error) {
		if input.Instructions == "" || !input.State.valid() {
			return outcome[Assignment]{Rejection: rejectInvalid}, nil
		}
		assignment := Assignment{ID: newID(), Revision: 1, Instructions: input.Instructions, AssignmentState: input.State}
		_, err := tx.ExecContext(ctx, "INSERT INTO ghq_assignments ("+assignmentColumns+") VALUES (?, ?, ?, ?, ?, ?)",
			assignment.ID, assignment.Revision, assignment.Instructions, assignment.Interpretation, assignment.Status, assignment.Deadline)
		return outcome[Assignment]{Value: assignment}, err
	})
}

func (r *Repository) EditAssignment(ctx context.Context, req Request, edit AssignmentEdit) (Assignment, error) {
	return playerMutation(ctx, r, req, EditAssignmentOperation, edit, updateAssignment(ctx, edit))
}

func (r *Repository) EditStaffAssignment(ctx context.Context, actor Actor, edit AssignmentEdit) (Assignment, error) {
	return staffMutation(ctx, r, actor, updateAssignment(ctx, edit))
}

func updateAssignment(ctx context.Context, edit AssignmentEdit) func(*sql.Tx) (outcome[Assignment], error) {
	return func(tx *sql.Tx) (outcome[Assignment], error) {
		if edit.ID == "" || edit.ExpectedRevision < 1 || !edit.State.valid() {
			return outcome[Assignment]{Rejection: rejectInvalid}, nil
		}
		assignment, err := scanAssignment(tx.QueryRowContext(ctx, "SELECT "+assignmentColumns+" FROM ghq_assignments WHERE id = ?", edit.ID))
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return outcome[Assignment]{Rejection: rejectMissing}, nil
		case err != nil:
			return outcome[Assignment]{}, err
		case assignment.Revision != edit.ExpectedRevision:
			return outcome[Assignment]{Value: assignment, Rejection: rejectConflict}, nil
		}
		assignment.AssignmentState = edit.State
		assignment.Revision++
		_, err = tx.ExecContext(ctx, "UPDATE ghq_assignments SET revision = ?, interpretation = ?, status = ?, deadline = ? WHERE id = ?",
			assignment.Revision, assignment.Interpretation, assignment.Status, assignment.Deadline, assignment.ID)
		return outcome[Assignment]{Value: assignment}, err
	}
}
