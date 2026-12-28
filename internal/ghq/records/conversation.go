package records

import (
	"context"
	"database/sql"
	"errors"
)

type Entry struct {
	Sequence int64
	Origin   Role
	Actor    string
	SimHour  int64
	Content  string
}

type Conversation struct {
	ID              string
	Active          bool
	PendingSequence *int64
	Entries         []Entry
}

// Pending identifies the exact player entry that a completion may answer.
type Pending struct {
	ConversationID string
	Sequence       int64
}

func (r *Repository) StartConversation(ctx context.Context, req Request) (string, error) {
	return playerMutation(ctx, r, req, StartConversationOperation, struct{}{}, func(tx *sql.Tx) (outcome[string], error) {
		var active bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM ghq_conversations WHERE active = 1)").Scan(&active); err != nil {
			return outcome[string]{}, err
		}
		if active {
			return outcome[string]{Rejection: rejectActive}, nil
		}
		id := newID()
		_, err := tx.ExecContext(ctx, "INSERT INTO ghq_conversations(id, active) VALUES (?, 1)", id)
		return outcome[string]{Value: id}, err
	})
}

type SendInput struct {
	ConversationID string
	SimHour        int64
	Content        string
}

func (r *Repository) SendMessage(ctx context.Context, req Request, input SendInput) (Pending, error) {
	return playerMutation(ctx, r, req, SendMessageOperation, input, func(tx *sql.Tx) (outcome[Pending], error) {
		if input.ConversationID == "" || input.Content == "" {
			return outcome[Pending]{Rejection: rejectInvalid}, nil
		}
		active, pending, err := conversationState(ctx, tx, input.ConversationID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return outcome[Pending]{Rejection: rejectMissing}, nil
		case err != nil:
			return outcome[Pending]{}, err
		case !active:
			return outcome[Pending]{Rejection: rejectInactive}, nil
		case pending != nil:
			return outcome[Pending]{Rejection: rejectPending}, nil
		}
		var sequence int64
		err = tx.QueryRowContext(ctx, "SELECT coalesce(max(sequence), 0) + 1 FROM ghq_transcript WHERE conversation_id = ?", input.ConversationID).Scan(&sequence)
		if err != nil {
			return outcome[Pending]{}, err
		}
		if err := appendEntry(ctx, tx, input.ConversationID, Entry{sequence, Player, req.Actor.ID, input.SimHour, input.Content}); err != nil {
			return outcome[Pending]{}, err
		}
		_, err = tx.ExecContext(ctx, "UPDATE ghq_conversations SET pending_sequence = ? WHERE id = ?", sequence, input.ConversationID)
		return outcome[Pending]{Value: Pending{input.ConversationID, sequence}}, err
	})
}

func (r *Repository) TerminateConversation(ctx context.Context, req Request, id string) error {
	_, err := playerMutation(ctx, r, req, TerminateConversationOperation, id, func(tx *sql.Tx) (outcome[bool], error) {
		active, _, err := conversationState(ctx, tx, id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return outcome[bool]{Rejection: rejectMissing}, nil
		case err != nil:
			return outcome[bool]{}, err
		case !active:
			return outcome[bool]{Rejection: rejectInactive}, nil
		}
		_, err = tx.ExecContext(ctx, "UPDATE ghq_conversations SET active = 0, pending_sequence = NULL WHERE id = ?", id)
		return outcome[bool]{Value: true}, err
	})
	return err
}

// CheckedReply is supplied only after the caller has validated a complete reply.
type CheckedReply struct {
	SimHour int64
	Content string
}

func (r *Repository) CompleteMessage(ctx context.Context, actor Actor, pending Pending, reply CheckedReply) error {
	if !nonemptyText(reply.Content) {
		return ErrInvalid
	}
	return r.finishMessage(ctx, actor, pending, &reply)
}

func (r *Repository) FailMessage(ctx context.Context, actor Actor, pending Pending) error {
	return r.finishMessage(ctx, actor, pending, nil)
}

func (r *Repository) finishMessage(ctx context.Context, actor Actor, key Pending, reply *CheckedReply) error {
	if actor.Role != Staff {
		return ErrUnauthorized
	}
	if !actor.valid() || key.ConversationID == "" || key.Sequence < 1 {
		return ErrInvalid
	}
	var obsolete bool
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		active, pending, err := conversationState(ctx, tx, key.ConversationID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		obsolete = !active || pending == nil || *pending != key.Sequence
		if obsolete {
			return nil
		}
		if reply != nil {
			entry := Entry{key.Sequence + 1, Staff, actor.ID, reply.SimHour, reply.Content}
			if err := appendEntry(ctx, tx, key.ConversationID, entry); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE ghq_conversations SET pending_sequence = NULL WHERE id = ?", key.ConversationID)
		return err
	})
	if err == nil && obsolete {
		return ErrObsolete
	}
	return err
}

func (r *Repository) Conversation(ctx context.Context, id string) (Conversation, error) {
	return r.readConversation(ctx, id, false)
}

func (r *Repository) ActiveConversation(ctx context.Context) (Conversation, error) {
	return r.readConversation(ctx, "", true)
}

func (r *Repository) readConversation(ctx context.Context, id string, activeOnly bool) (Conversation, error) {
	var result Conversation
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		if activeOnly {
			if err := tx.QueryRowContext(ctx, "SELECT id FROM ghq_conversations WHERE active = 1").Scan(&id); err != nil {
				return err
			}
		}
		active, pending, err := conversationState(ctx, tx, id)
		if err != nil {
			return err
		}
		result = Conversation{ID: id, Active: active, PendingSequence: pending}
		result.Entries, err = collect(ctx, tx, scanEntry, `SELECT sequence, origin, actor, sim_hour, content
			FROM ghq_transcript WHERE conversation_id = ? ORDER BY sequence`, id)
		return err
	})
	if err != nil {
		return Conversation{}, err
	}
	return result, nil
}

type ConversationInfo struct {
	ID              string
	Active          bool
	PendingSequence *int64
}

func (r *Repository) Conversations(ctx context.Context) ([]ConversationInfo, error) {
	return list(ctx, r, func(row scanner) (ConversationInfo, error) {
		var info ConversationInfo
		err := row.Scan(&info.ID, &info.Active, &info.PendingSequence)
		return info, err
	}, "SELECT id, active, pending_sequence FROM ghq_conversations ORDER BY rowid")
}

func conversationState(ctx context.Context, tx *sql.Tx, id string) (bool, *int64, error) {
	var active bool
	var pending *int64
	err := tx.QueryRowContext(ctx, "SELECT active, pending_sequence FROM ghq_conversations WHERE id = ?", id).Scan(&active, &pending)
	return active, pending, err
}

func appendEntry(ctx context.Context, tx *sql.Tx, id string, entry Entry) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO ghq_transcript
		(conversation_id, sequence, origin, actor, sim_hour, content) VALUES (?, ?, ?, ?, ?, ?)`,
		id, entry.Sequence, entry.Origin, entry.Actor, entry.SimHour, entry.Content)
	return err
}

func scanEntry(row scanner) (Entry, error) {
	var entry Entry
	err := row.Scan(&entry.Sequence, &entry.Origin, &entry.Actor, &entry.SimHour, &entry.Content)
	return entry, err
}
