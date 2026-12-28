CREATE TABLE ghq_conversations (
    id TEXT PRIMARY KEY,
    active INTEGER NOT NULL CHECK (active IN (0, 1)),
    pending_sequence INTEGER,
    CHECK (active = 1 OR pending_sequence IS NULL)
) STRICT;

CREATE UNIQUE INDEX ghq_one_active_conversation ON ghq_conversations(active) WHERE active = 1;

CREATE TABLE ghq_transcript (
    conversation_id TEXT NOT NULL REFERENCES ghq_conversations(id),
    sequence INTEGER NOT NULL CHECK (sequence > 0),
    origin TEXT NOT NULL CHECK (origin IN ('player', 'staff')),
    actor TEXT NOT NULL,
    sim_hour INTEGER NOT NULL,
    content TEXT NOT NULL,
    PRIMARY KEY (conversation_id, sequence)
) STRICT;

CREATE TABLE ghq_drafts (
    id TEXT PRIMARY KEY,
    revision INTEGER NOT NULL CHECK (revision > 0),
    recipient TEXT NOT NULL,
    content TEXT NOT NULL,
    intended_hour INTEGER NOT NULL,
    revision_rights TEXT NOT NULL,
    warning_required INTEGER NOT NULL CHECK (warning_required IN (0, 1))
) STRICT;

CREATE TABLE ghq_assignments (
    id TEXT PRIMARY KEY,
    revision INTEGER NOT NULL CHECK (revision > 0),
    instructions TEXT NOT NULL,
    interpretation TEXT NOT NULL,
    status TEXT NOT NULL,
    deadline INTEGER
) STRICT;

CREATE TABLE ghq_approvals (
    id TEXT PRIMARY KEY,
    draft_id TEXT NOT NULL REFERENCES ghq_drafts(id),
    revision INTEGER NOT NULL,
    campaign TEXT NOT NULL,
    player TEXT NOT NULL,
    approved_hour INTEGER NOT NULL,
    recipient TEXT NOT NULL,
    content TEXT NOT NULL,
    intended_hour INTEGER NOT NULL,
    revision_rights TEXT NOT NULL,
    warning_required INTEGER NOT NULL CHECK (warning_required IN (0, 1)),
    warning_override INTEGER NOT NULL CHECK (warning_override IN (0, 1)),
    UNIQUE (draft_id, revision)
) STRICT;

CREATE TABLE ghq_requests (
    campaign TEXT NOT NULL,
    player TEXT NOT NULL,
    request_id TEXT NOT NULL,
    operation TEXT NOT NULL,
    input BLOB NOT NULL,
    outcome BLOB NOT NULL,
    PRIMARY KEY (campaign, player, request_id)
) STRICT;
