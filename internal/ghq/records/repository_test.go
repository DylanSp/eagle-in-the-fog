package records

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/DylanSp/eagle-in-the-fog/internal/participant/storage"
)

var (
	player = Actor{Campaign: "campaign-a", ID: "player-a", Role: Player}
	staff  = Actor{Campaign: "campaign-a", ID: "staff-a", Role: Staff}
)

func request(id string) Request {
	return Request{Actor: player, ID: id}
}

func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantError(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("got %v, want %v", err, target)
	}
}

func privatePath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	check(t, os.Chmod(dir, 0o700))
	return filepath.Join(dir, "participant.db")
}

func opened(t *testing.T, path string, role storage.Role) *storage.Store {
	t.Helper()
	store := must(storage.Open(t.Context(), path, role))(t)
	t.Cleanup(func() { check(t, store.Close()) })
	return store
}

func setup(t *testing.T) (*Repository, *storage.Store, string) {
	t.Helper()
	path := privatePath(t)
	store := opened(t, path, storage.GHQ)
	check(t, store.Migrate(t.Context()))
	return must(New(t.Context(), store))(t), store, path
}

func TestMigrationFreshUpgradeAndIsolation(t *testing.T) {
	for _, upgrade := range []bool{false, true} {
		t.Run(fmt.Sprintf("upgrade=%t", upgrade), func(t *testing.T) {
			ctx := t.Context()
			store := opened(t, privatePath(t), storage.GHQ)
			_, err := New(ctx, store)
			wantError(t, err, ErrStore)
			if upgrade {
				installHistoricalSchema(t, store)
				_, err = New(ctx, store)
				wantError(t, err, ErrStore)
			}
			check(t, store.Migrate(ctx))
			check(t, store.Migrate(ctx))
			repository := must(New(ctx, store))(t)
			id := must(repository.StartConversation(ctx, request("start")))(t)
			if active := must(repository.ActiveConversation(ctx))(t); !active.Active || active.ID != id {
				t.Fatalf("unexpected active conversation: %+v", active)
			}
		})
	}

	ctx := t.Context()
	commander := opened(t, privatePath(t), storage.Commander)
	check(t, commander.Migrate(ctx))
	_, err := New(ctx, commander)
	wantError(t, err, ErrStore)
	check(t, commander.WithTx(ctx, func(tx *sql.Tx) error {
		var count int
		err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE name GLOB 'ghq_*'").Scan(&count)
		if err == nil && count != 0 {
			t.Errorf("commander has %d GHQ schema objects", count)
		}
		return err
	}))
}

func installHistoricalSchema(t *testing.T, store *storage.Store) {
	t.Helper()
	ctx := t.Context()
	check(t, store.WithTx(ctx, func(tx *sql.Tx) error {
		for _, stream := range []string{"common", "ghq"} {
			script, err := os.ReadFile("../../participant/storage/migrations/" + stream + "/001_history.sql")
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, string(script)); err != nil {
				return err
			}
			table := "participant_schema_migrations"
			if stream == "ghq" {
				table = "ghq_schema_migrations"
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO "+table+" VALUES (1, ?)", fmt.Sprintf("%x", sha256.Sum256(script))); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO participant_storage_role(singleton, role) VALUES (1, 'ghq')")
		return err
	}))
}

func TestConversationLifecycleAndRecovery(t *testing.T) {
	ctx := t.Context()
	r, store, path := setup(t)
	id := must(r.StartConversation(ctx, request("start")))(t)
	_, err := r.StartConversation(ctx, request("overlap-start"))
	wantError(t, err, ErrActive)
	first := SendInput{id, 14, "Where is the bridge?"}
	pending := must(r.SendMessage(ctx, request("first"), first))(t)
	active := must(r.ActiveConversation(ctx))(t)
	if pending.Sequence != 1 || active.PendingSequence == nil || *active.PendingSequence != 1 ||
		!reflect.DeepEqual(active.Entries, []Entry{{1, Player, player.ID, 14, first.Content}}) {
		t.Fatalf("message and pending marker not visible together: %+v", active)
	}
	_, err = r.SendMessage(ctx, request("overlap-send"), SendInput{id, 14, "another question"})
	wantError(t, err, ErrPending)
	check(t, store.Close())
	store = opened(t, path, storage.GHQ)
	check(t, store.Migrate(ctx))
	r = must(New(ctx, store))(t)
	if got := must(r.ActiveConversation(ctx))(t); !reflect.DeepEqual(got, active) {
		t.Fatalf("restart changed pending conversation: %+v", got)
	}
	check(t, r.FailMessage(ctx, staff, pending))
	second := must(r.SendMessage(ctx, request("second"), SendInput{id, 15, "What did the scout see?"}))(t)
	wantError(t, r.CompleteMessage(ctx, staff, pending, CheckedReply{15, "Old answer"}), ErrObsolete)
	check(t, r.CompleteMessage(ctx, staff, second, CheckedReply{16, "A damaged bridge"}))
	third := must(r.SendMessage(ctx, request("third"), SendInput{id, 16, "Which bank?"}))(t)
	check(t, r.TerminateConversation(ctx, request("terminate"), id))
	replacement := must(r.StartConversation(ctx, request("replacement")))(t)
	wantError(t, r.CompleteMessage(ctx, staff, third, CheckedReply{17, "Late answer"}), ErrObsolete)
	wantError(t, r.FailMessage(ctx, staff, third), ErrObsolete)
	_, err = r.SendMessage(ctx, request("ended"), first)
	wantError(t, err, ErrInactive)
	if prior := must(r.SendMessage(ctx, request("first"), first))(t); prior != pending {
		t.Fatal("retry after termination did not return original pending identity")
	}
	ended := must(r.Conversation(ctx, id))(t)
	wantEntries := []Entry{
		{1, Player, player.ID, 14, first.Content},
		{2, Player, player.ID, 15, "What did the scout see?"},
		{3, Staff, staff.ID, 16, "A damaged bridge"},
		{4, Player, player.ID, 16, "Which bank?"},
	}
	if ended.Active || ended.PendingSequence != nil || !reflect.DeepEqual(ended.Entries, wantEntries) {
		t.Fatalf("unexpected ended transcript: %+v", ended)
	}
	if history := must(r.Conversations(ctx))(t); len(history) != 2 || history[0].ID != id || history[1].ID != replacement {
		t.Fatalf("unexpected conversation list: %+v", history)
	}
}

func TestApprovalAndAssignmentRecovery(t *testing.T) {
	ctx := t.Context()
	r, store, path := setup(t)
	conversation := must(r.StartConversation(ctx, request("start")))(t)
	terms := DraftTerms{"North HQ", "Keep watch at the crossing.\n", 19, "revisable", true}
	draft := must(r.CreateStaffDraft(ctx, staff, terms))(t)
	check(t, r.TerminateConversation(ctx, request("terminate"), conversation))
	hour := int64(24)
	assignment := must(r.CreateAssignment(ctx, request("assign"), AssignmentInput{"Study the road", AssignmentState{"Report crossings", "pending", &hour}}))(t)
	edit := AssignmentEdit{assignment.ID, 1, AssignmentState{"Report crossings and damage", "working", &hour}}
	revisedAssignment := must(r.EditStaffAssignment(ctx, staff, edit))(t)
	staleAssignment, err := r.EditAssignment(ctx, request("assign-stale"), edit)
	var assignmentConflict *Conflict[Assignment]
	if !errors.As(err, &assignmentConflict) || !reflect.DeepEqual(assignmentConflict.Current, revisedAssignment) ||
		!reflect.DeepEqual(staleAssignment, revisedAssignment) || revisedAssignment.Instructions != assignment.Instructions {
		t.Fatalf("unexpected assignment conflict: %+v, %v", staleAssignment, err)
	}

	input := ApprovalInput{draft.ID, 1, 18, false}
	_, err = r.ApproveDraft(ctx, Request{Actor: staff, ID: "staff-approval"}, input)
	wantError(t, err, ErrUnauthorized)
	_, err = r.ApproveDraft(ctx, request("unconfirmed-warning"), input)
	wantError(t, err, ErrWarning)
	input.WarningOverride = true
	_, err = r.ApproveDraft(ctx, request("unconfirmed-warning"), input)
	wantError(t, err, ErrRequestReuse)
	approved := must(r.ApproveDraft(ctx, request("approve"), input))(t)
	if a := approved.Approval; a == nil || a.Draft != draft || a.Campaign != player.Campaign ||
		a.Player != player.ID || !a.WarningOverride || a.SimHour != 18 {
		t.Fatalf("approval failed to retain exact reviewed snapshot: %+v", a)
	}
	_, err = r.ApproveDraft(ctx, request("another-approval"), input)
	wantError(t, err, ErrApproved)
	editedTerms := terms
	editedTerms.Content = "Watch the eastern bank."
	editedTerms.WarningRequired = false
	editDraft := DraftEdit{draft.ID, 1, editedTerms}
	revised := must(r.EditDraft(ctx, request("edit"), editDraft))(t)
	_, err = r.EditDraft(ctx, request("stale-edit"), editDraft)
	var draftConflict *Conflict[Draft]
	if !errors.As(err, &draftConflict) || draftConflict.Current != revised {
		t.Fatalf("stale edit returned %v", err)
	}
	stale, err := r.ApproveDraft(ctx, request("stale-approval"), input)
	wantError(t, err, ErrConflict)
	if stale.Current == nil || *stale.Current != revised || stale.Approval != nil {
		t.Fatalf("stale approval did not return current draft: %+v", stale)
	}
	if approvals := must(r.Approvals(ctx, draft.ID))(t); !reflect.DeepEqual(approvals, []Approval{*approved.Approval}) {
		t.Fatalf("stale request authorized new content: %+v", approvals)
	}

	check(t, store.Close())
	r = must(New(ctx, opened(t, path, storage.GHQ)))(t)
	if loaded := must(r.Draft(ctx, draft.ID))(t); loaded != revised || revised.Revision != 2 {
		t.Fatalf("lost draft revision: %+v", loaded)
	}
	if loaded := must(r.Assignment(ctx, assignment.ID))(t); !reflect.DeepEqual(loaded, revisedAssignment) {
		t.Fatalf("lost assignment revision: %+v", loaded)
	}
	if loaded := must(r.Approval(ctx, approved.Approval.ID))(t); loaded != *approved.Approval {
		t.Fatalf("lost exact approval: %+v", loaded)
	}
	record := must(r.LookupRequest(ctx, player, "approve"))(t)
	if got := must(RequestValue[ApprovalResult](record, ApproveDraftOperation))(t); !reflect.DeepEqual(got, approved) {
		t.Fatalf("lost acknowledgment lookup changed outcome: %+v", got)
	}
	if retry := must(r.ApproveDraft(ctx, request("approve"), input))(t); !reflect.DeepEqual(retry, approved) {
		t.Fatalf("retry after edit and restart changed approval: %+v", retry)
	}
	input.ExpectedRevision = 2
	input.WarningOverride = false
	if fresh := must(r.ApproveDraft(ctx, request("approve-new-revision"), input))(t); fresh.Approval.Draft != revised {
		t.Fatalf("renewed approval did not capture revision 2: %+v", fresh)
	}
}

func TestRequestScopeAndRollback(t *testing.T) {
	ctx := t.Context()
	r, store, _ := setup(t)
	terms := DraftTerms{"River HQ", "Original text", 19, "revisable", false}
	main := must(r.CreateDraft(ctx, request("same-id"), terms))(t)
	for _, other := range []Actor{
		{Campaign: "other-campaign", ID: player.ID, Role: Player},
		{Campaign: player.Campaign, ID: "other-player", Role: Player},
	} {
		_, err := r.LookupRequest(ctx, other, "same-id")
		wantError(t, err, ErrNotFound)
		got := must(r.CreateDraft(ctx, Request{Actor: other, ID: "same-id"}, terms))(t)
		if got.ID == main.ID {
			t.Fatal("request ID replay crossed scope")
		}
	}
	_, err := r.StartConversation(ctx, request("same-id"))
	wantError(t, err, ErrRequestReuse)
	terms.Content = "Changed"
	_, err = r.CreateDraft(ctx, request("same-id"), terms)
	wantError(t, err, ErrRequestReuse)

	execSQL(t, store, `CREATE TRIGGER reject_request BEFORE INSERT ON ghq_requests
		WHEN new.request_id = 'rollback' BEGIN SELECT RAISE(ABORT, 'private diagnostic sentinel'); END`)
	_, err = r.EditDraft(ctx, request("rollback"), DraftEdit{main.ID, 1, terms})
	wantError(t, err, ErrStorage)
	if strings.Contains(fmt.Sprintf("%+v", err), "sentinel") {
		t.Fatal("storage cause escaped")
	}
	if got := must(r.Draft(ctx, main.ID))(t); got != main {
		t.Fatal("rollback left a partial edit")
	}
	_, err = r.LookupRequest(ctx, player, "rollback")
	wantError(t, err, ErrNotFound)
	execSQL(t, store, "DROP TRIGGER reject_request")
	if got := must(r.EditDraft(ctx, request("rollback"), DraftEdit{main.ID, 1, terms}))(t); got.Revision != 2 {
		t.Fatal("retry after rollback failed")
	}

	execSQL(t, store, `CREATE TABLE fixture_parent(id INTEGER PRIMARY KEY);
		CREATE TABLE fixture_child(parent INTEGER REFERENCES fixture_parent(id) DEFERRABLE INITIALLY DEFERRED);
		CREATE TRIGGER reject_at_commit AFTER INSERT ON ghq_requests
		WHEN new.request_id = 'uncertain' BEGIN INSERT INTO fixture_child VALUES (100); END`)
	_, err = r.CreateDraft(ctx, request("uncertain"), terms)
	wantError(t, err, ErrCommitUncertain)
	_, err = r.LookupRequest(ctx, player, "uncertain")
	wantError(t, err, ErrNotFound)
	if got := must(r.Drafts(ctx))(t); len(got) != 3 {
		t.Fatalf("failed commit left a new draft: %+v", got)
	}
}

func execSQL(t *testing.T, store *storage.Store, script string) {
	t.Helper()
	ctx := t.Context()
	check(t, store.WithTx(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, script)
		return err
	}))
}

func TestConcurrentRevisionsAndRetry(t *testing.T) {
	ctx := t.Context()
	r, _, path := setup(t)
	secondRepo := must(New(ctx, opened(t, path, storage.GHQ)))(t)
	terms := DraftTerms{"West HQ", "Hold at the orchard", 22, "revisable", false}
	type result[T any] struct {
		value T
		err   error
	}
	drafts := make(chan result[Draft], 2)
	start := make(chan struct{})
	for _, candidate := range []*Repository{r, secondRepo} {
		go func() {
			<-start
			draft, err := candidate.CreateDraft(ctx, request("parallel-create"), terms)
			drafts <- result[Draft]{draft, err}
		}()
	}
	close(start)
	first, second := <-drafts, <-drafts
	check(t, first.err)
	check(t, second.err)
	if first.value != second.value || len(must(r.Drafts(ctx))(t)) != 1 {
		t.Fatal("parallel retry produced multiple effects")
	}

	edits := make(chan result[Draft], 2)
	start = make(chan struct{})
	for i, candidate := range []*Repository{r, secondRepo} {
		go func() {
			<-start
			edited := terms
			edited.Content = fmt.Sprintf("Edited draft %d", i)
			value, err := candidate.EditDraft(ctx, request(fmt.Sprintf("edit-%d", i)), DraftEdit{first.value.ID, 1, edited})
			edits <- result[Draft]{value, err}
		}()
	}
	close(start)
	a, b := <-edits, <-edits
	if a.err != nil {
		a, b = b, a
	}
	check(t, a.err)
	wantError(t, b.err, ErrConflict)
	if a.value.Revision != 2 || a.value != b.value {
		t.Fatal("conflicting edit failed to return the winning record")
	}

	approvals := make(chan result[ApprovalResult], 1)
	start = make(chan struct{})
	go func() {
		<-start
		value, err := secondRepo.ApproveDraft(ctx, request("approval-race"), ApprovalInput{a.value.ID, 2, 20, false})
		approvals <- result[ApprovalResult]{value, err}
	}()
	go func() {
		<-start
		edited := terms
		edited.Content = "A further revision"
		value, err := r.EditDraft(ctx, request("edit-approval-race"), DraftEdit{a.value.ID, 2, edited})
		edits <- result[Draft]{value, err}
	}()
	close(start)
	approval, edit := <-approvals, <-edits
	check(t, edit.err)
	if edit.value.Revision != 3 {
		t.Fatal("edit did not advance to revision 3")
	}
	if approval.err == nil {
		if approval.value.Approval == nil || approval.value.Approval.Draft != a.value {
			t.Fatal("concurrent approval did not preserve reviewed revision 2")
		}
	} else {
		wantError(t, approval.err, ErrConflict)
		if approval.value.Current == nil || *approval.value.Current != edit.value || len(must(r.Approvals(ctx, a.value.ID))(t)) != 0 {
			t.Fatal("stale concurrent approval had a side effect or lost the current revision")
		}
	}
}

func TestCanceledOperationDoesNotPublish(t *testing.T) {
	r, _, _ := setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	value, err := r.StartConversation(ctx, request("canceled"))
	wantError(t, err, context.Canceled)
	if value != "" {
		t.Fatal("canceled call returned a partial result")
	}
	_, err = r.LookupRequest(t.Context(), player, "canceled")
	wantError(t, err, ErrNotFound)
}

func TestReplayPreservesConflictAndRejectsMalformedText(t *testing.T) {
	ctx := t.Context()
	r, _, _ := setup(t)
	terms := DraftTerms{"West HQ", "Observe sector �", 22, "revisable", false}
	initial := must(r.CreateDraft(ctx, request("create"), terms))(t)
	badTerms := terms
	badTerms.Content = "Observe sector \xff"
	_, err := r.CreateDraft(ctx, request("create"), badTerms)
	wantError(t, err, ErrInvalid)

	edit := DraftEdit{initial.ID, 1, terms}
	second := must(r.EditDraft(ctx, request("first"), edit))(t)
	conflict, err := r.EditDraft(ctx, request("stale"), edit)
	wantError(t, err, ErrConflict)
	if conflict != second {
		t.Fatal("stale operation did not return revision 2")
	}
	edit.ExpectedRevision = second.Revision
	must(r.EditDraft(ctx, request("second"), edit))(t)
	edit.ExpectedRevision = initial.Revision
	original, err := r.EditDraft(ctx, request("stale"), edit)
	wantError(t, err, ErrConflict)
	if original != conflict {
		t.Fatal("replay evaluated revision again")
	}
}
