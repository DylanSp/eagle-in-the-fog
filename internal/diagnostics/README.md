# Operator diagnostics

DEV-04 applies ADR-0015 and ADR-0047. Commands send routine JSON events to operator stderr. Each event has `time`, `severity`, `application`, `version` and `event`. `New(writer, role)` returns a logger with fixed event methods and no interface for arbitrary request fields or error text. Keep stdout available for command output.

The current events are `configuration_rejected`, `configuration_validated`, `version_output_failed` and `http_request_failed`. Main uses exit status for failure and does not print the returned error again. Use `RunStartup` for the shared offline startup flow.

Detailed records have a separate operator-only channel under ADR-0047. Development will retain complete model interactions with provider-returned summaries as available. Production will retain essential usage, performance, error, recovery and feedback records, with tool details selected for failures. Both modes exclude credentials and keep runtime diagnostic records separate from player data, participant knowledge, model inputs, routine polling and stdout. This increment implements routine events. Detailed records and collection are deferred.
