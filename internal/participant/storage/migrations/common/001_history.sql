CREATE TABLE participant_schema_migrations (
    version INTEGER PRIMARY KEY CHECK (version > 0),
    checksum TEXT NOT NULL CHECK (length(checksum) = 64)
) STRICT;
CREATE TABLE participant_storage_role (
    singleton INTEGER PRIMARY KEY CHECK (singleton = 1),
    role TEXT NOT NULL CHECK (role IN ('commander', 'ghq'))
) STRICT;
