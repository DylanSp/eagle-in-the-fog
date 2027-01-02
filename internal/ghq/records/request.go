package records

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
)

// Operation identifies the mutation recorded under a player request ID.
type Operation string

const (
	StartConversationOperation     Operation = "start-conversation"
	SendMessageOperation           Operation = "send-message"
	TerminateConversationOperation Operation = "terminate-conversation"
	CreateDraftOperation           Operation = "create-draft"
	EditDraftOperation             Operation = "edit-draft"
	CreateAssignmentOperation      Operation = "create-assignment"
	EditAssignmentOperation        Operation = "edit-assignment"
	ApproveDraftOperation          Operation = "approve-draft"
)

type outcome[T any] struct {
	Value     T
	Rejection string
}

const (
	rejectInvalid  = "invalid"
	rejectMissing  = "missing"
	rejectConflict = "conflict"
	rejectActive   = "active"
	rejectPending  = "pending"
	rejectInactive = "inactive"
	rejectWarning  = "warning"
	rejectApproved = "approved"
)

func (o outcome[T]) Err() error {
	switch o.Rejection {
	case "":
		return nil
	case rejectInvalid:
		return ErrInvalid
	case rejectMissing:
		return ErrNotFound
	case rejectConflict:
		return &Conflict[T]{Current: o.Value}
	case rejectActive:
		return ErrActive
	case rejectPending:
		return ErrPending
	case rejectInactive:
		return ErrInactive
	case rejectWarning:
		return ErrWarning
	case rejectApproved:
		return ErrApproved
	default:
		return ErrStorage
	}
}

// Conflict carries the record visible at the first definitive stale write.
type Conflict[T any] struct {
	Current T
}

func (*Conflict[T]) Error() string { return ErrConflict.Error() }
func (*Conflict[T]) Unwrap() error { return ErrConflict }

// RecordedRequest contains the original encoded result. It is private to the
// trusted caller and must be projected before exposure to clients.
type RecordedRequest struct {
	Operation Operation
	Outcome   json.RawMessage
}

// LookupRequest resolves a lost acknowledgment within the player scope.
func (r *Repository) LookupRequest(ctx context.Context, actor Actor, id string) (RecordedRequest, error) {
	var found RecordedRequest
	if actor.Role != Player {
		return found, ErrUnauthorized
	}
	if !actor.valid() || !nonemptyText(id) {
		return found, ErrInvalid
	}
	err := r.transaction(ctx, func(tx *sql.Tx) error {
		var payload []byte
		err := tx.QueryRowContext(ctx, `SELECT operation, outcome FROM ghq_requests
			WHERE campaign = ? AND player = ? AND request_id = ?`, actor.Campaign, actor.ID, id).
			Scan(&found.Operation, &payload)
		found.Outcome = payload
		return err
	})
	if err != nil {
		return RecordedRequest{}, err
	}
	return found, nil
}

// RequestValue decodes a looked-up result using the caller's expected operation.
func RequestValue[T any](record RecordedRequest, operation Operation) (T, error) {
	var result outcome[T]
	if record.Operation != operation {
		return result.Value, ErrInvalid
	}
	if err := json.Unmarshal(record.Outcome, &result); err != nil {
		return result.Value, ErrStorage
	}
	return result.Value, result.Err()
}

func playerMutation[T any](ctx context.Context, r *Repository, req Request, op Operation, input any,
	work func(*sql.Tx) (outcome[T], error),
) (T, error) {
	var zero T
	if req.Actor.Role != Player {
		return zero, ErrUnauthorized
	}
	if !req.Actor.valid() || !nonemptyText(req.ID) {
		return zero, ErrInvalid
	}
	// The v2 encoder rejects malformed UTF-8 rather than replacing it with
	// U+FFFD, which would alias distinct semantic input.
	encoded, err := jsonv2.Marshal(input)
	if err != nil {
		return zero, ErrInvalid
	}

	var result outcome[T]
	var reused bool
	err = r.transaction(ctx, func(tx *sql.Tx) error {
		var operation Operation
		var previous, recorded []byte
		err := tx.QueryRowContext(ctx, `SELECT operation, input, outcome FROM ghq_requests
			WHERE campaign = ? AND player = ? AND request_id = ?`, req.Actor.Campaign, req.Actor.ID, req.ID).
			Scan(&operation, &previous, &recorded)
		switch {
		case err == nil:
			if op != operation || !bytes.Equal(encoded, previous) {
				reused = true
				return nil
			}
			return json.Unmarshal(recorded, &result)
		case !errors.Is(err, sql.ErrNoRows):
			return err
		}

		result, err = work(tx)
		if err != nil {
			return err
		}
		recorded, err = json.Marshal(result)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO ghq_requests
			(campaign, player, request_id, operation, input, outcome) VALUES (?, ?, ?, ?, ?, ?)`,
			req.Actor.Campaign, req.Actor.ID, req.ID, op, encoded, recorded)
		return err
	})
	if err != nil {
		return zero, err
	}
	if reused {
		return zero, ErrRequestReuse
	}
	return result.Value, result.Err()
}
