CREATE TABLE public.adjudicator_schema_migrations (
    version integer PRIMARY KEY CHECK (version > 0),
    checksum text NOT NULL CHECK (length(checksum) = 64)
);
