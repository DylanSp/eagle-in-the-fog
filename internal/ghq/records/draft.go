package records

import (
	"context"
	"database/sql"
	"errors"
)

// DraftTerms is local review data supplied by the caller. Hours are campaign-relative.
type DraftTerms struct {
	Recipient       string
	Content         string
	IntendedHour    int64
	RevisionRights  string
	WarningRequired bool
}

type Draft struct {
	ID       string
	Revision int64
	DraftTerms
}

type DraftEdit struct {
	ID               string
	ExpectedRevision int64
	Terms            DraftTerms
}

const draftColumns = "id, revision, recipient, content, intended_hour, revision_rights, warning_required"

func scanDraft(row scanner) (Draft, error) {
	var draft Draft
	err := row.Scan(&draft.ID, &draft.Revision, &draft.Recipient, &draft.Content, &draft.IntendedHour, &draft.RevisionRights, &draft.WarningRequired)
	return draft, err
}

func fetchDraft(ctx context.Context, tx *sql.Tx, id string) (Draft, error) {
	return scanDraft(tx.QueryRowContext(ctx, "SELECT "+draftColumns+" FROM ghq_drafts WHERE id = ?", id))
}

func (r *Repository) Draft(ctx context.Context, id string) (Draft, error) {
	return read(ctx, r, scanDraft, "SELECT "+draftColumns+" FROM ghq_drafts WHERE id = ?", id)
}

func (r *Repository) Drafts(ctx context.Context) ([]Draft, error) {
	return list(ctx, r, scanDraft, "SELECT "+draftColumns+" FROM ghq_drafts ORDER BY rowid")
}

func (r *Repository) CreateDraft(ctx context.Context, req Request, terms DraftTerms) (Draft, error) {
	return playerMutation(ctx, r, req, CreateDraftOperation, terms, insertDraft(ctx, terms))
}

func (r *Repository) CreateStaffDraft(ctx context.Context, actor Actor, terms DraftTerms) (Draft, error) {
	return staffMutation(ctx, r, actor, insertDraft(ctx, terms))
}

func (terms DraftTerms) valid() bool {
	return nonemptyText(terms.Recipient) && nonemptyText(terms.Content) && nonemptyText(terms.RevisionRights)
}

func insertDraft(ctx context.Context, terms DraftTerms) func(*sql.Tx) (outcome[Draft], error) {
	return func(tx *sql.Tx) (outcome[Draft], error) {
		if !terms.valid() {
			return outcome[Draft]{Rejection: rejectInvalid}, nil
		}
		draft := Draft{ID: newID(), Revision: 1, DraftTerms: terms}
		_, err := tx.ExecContext(ctx, "INSERT INTO ghq_drafts ("+draftColumns+") VALUES (?, ?, ?, ?, ?, ?, ?)",
			draft.ID, draft.Revision, terms.Recipient, terms.Content, terms.IntendedHour, terms.RevisionRights, terms.WarningRequired)
		return outcome[Draft]{Value: draft}, err
	}
}

func (r *Repository) EditDraft(ctx context.Context, req Request, edit DraftEdit) (Draft, error) {
	return playerMutation(ctx, r, req, EditDraftOperation, edit, updateDraft(ctx, edit))
}

func (r *Repository) EditStaffDraft(ctx context.Context, actor Actor, edit DraftEdit) (Draft, error) {
	return staffMutation(ctx, r, actor, updateDraft(ctx, edit))
}

func updateDraft(ctx context.Context, edit DraftEdit) func(*sql.Tx) (outcome[Draft], error) {
	return func(tx *sql.Tx) (outcome[Draft], error) {
		if edit.ID == "" || edit.ExpectedRevision < 1 || !edit.Terms.valid() {
			return outcome[Draft]{Rejection: rejectInvalid}, nil
		}
		draft, err := fetchDraft(ctx, tx, edit.ID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return outcome[Draft]{Rejection: rejectMissing}, nil
		case err != nil:
			return outcome[Draft]{}, err
		case draft.Revision != edit.ExpectedRevision:
			return outcome[Draft]{Value: draft, Rejection: rejectConflict}, nil
		}
		draft.DraftTerms = edit.Terms
		draft.Revision++
		_, err = tx.ExecContext(ctx, `UPDATE ghq_drafts SET revision = ?, recipient = ?, content = ?,
			intended_hour = ?, revision_rights = ?, warning_required = ? WHERE id = ?`,
			draft.Revision, draft.Recipient, draft.Content, draft.IntendedHour, draft.RevisionRights, draft.WarningRequired, draft.ID)
		return outcome[Draft]{Value: draft}, err
	}
}

type ApprovalInput struct {
	DraftID          string
	ExpectedRevision int64
	SimHour          int64
	WarningOverride  bool
}

// Approval retains the exact draft revision reviewed by the player.
type Approval struct {
	ID              string
	Campaign        string
	Player          string
	SimHour         int64
	WarningOverride bool
	Draft           Draft
}

type ApprovalResult struct {
	Approval *Approval
	Current  *Draft
}

const approvalColumns = "id, campaign, player, approved_hour, warning_override, draft_id, revision, recipient, content, intended_hour, revision_rights, warning_required"

func scanApproval(row scanner) (Approval, error) {
	var a Approval
	err := row.Scan(&a.ID, &a.Campaign, &a.Player, &a.SimHour, &a.WarningOverride, &a.Draft.ID, &a.Draft.Revision,
		&a.Draft.Recipient, &a.Draft.Content, &a.Draft.IntendedHour, &a.Draft.RevisionRights, &a.Draft.WarningRequired)
	return a, err
}

func (r *Repository) Approval(ctx context.Context, id string) (Approval, error) {
	return read(ctx, r, scanApproval, "SELECT "+approvalColumns+" FROM ghq_approvals WHERE id = ?", id)
}

func (r *Repository) Approvals(ctx context.Context, draftID string) ([]Approval, error) {
	return list(ctx, r, scanApproval, "SELECT "+approvalColumns+" FROM ghq_approvals WHERE draft_id = ? ORDER BY revision", draftID)
}

func (r *Repository) ApproveDraft(ctx context.Context, req Request, input ApprovalInput) (ApprovalResult, error) {
	return playerMutation(ctx, r, req, ApproveDraftOperation, input, func(tx *sql.Tx) (outcome[ApprovalResult], error) {
		if input.DraftID == "" || input.ExpectedRevision < 1 {
			return outcome[ApprovalResult]{Rejection: rejectInvalid}, nil
		}
		draft, err := fetchDraft(ctx, tx, input.DraftID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return outcome[ApprovalResult]{Rejection: rejectMissing}, nil
		case err != nil:
			return outcome[ApprovalResult]{}, err
		case draft.Revision != input.ExpectedRevision:
			return outcome[ApprovalResult]{Value: ApprovalResult{Current: &draft}, Rejection: rejectConflict}, nil
		case draft.WarningRequired && !input.WarningOverride:
			return outcome[ApprovalResult]{Rejection: rejectWarning}, nil
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM ghq_approvals WHERE draft_id = ? AND revision = ?)",
			draft.ID, draft.Revision).Scan(&exists); err != nil {
			return outcome[ApprovalResult]{}, err
		}
		if exists {
			return outcome[ApprovalResult]{Rejection: rejectApproved}, nil
		}
		a := Approval{ID: newID(), Campaign: req.Actor.Campaign, Player: req.Actor.ID, SimHour: input.SimHour, WarningOverride: input.WarningOverride, Draft: draft}
		_, err = tx.ExecContext(ctx, "INSERT INTO ghq_approvals ("+approvalColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			a.ID, a.Campaign, a.Player, a.SimHour, a.WarningOverride, draft.ID, draft.Revision,
			draft.Recipient, draft.Content, draft.IntendedHour, draft.RevisionRights, draft.WarningRequired)
		return outcome[ApprovalResult]{Value: ApprovalResult{Approval: &a}}, err
	})
}
