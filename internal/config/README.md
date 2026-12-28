# Runtime configuration

DEV-04 applies ADR-0016 and the access boundaries in ADR-0015 and ADR-0027. Each command with configuration accepts `--flag=value` and `--flag value`. An explicit flag overrides its environment variable, and an environment variable overrides the default. Duplicate flags, unsupported flags and invalid effective values fail with a nonzero exit. Only the selected role's environment keys are consulted.

| Flag | Environment | Roles | Default |
|---|---|---|---|
| `--mode` | `EAGLE_MODE` | launcher, adjudicator, commander, GHQ | `development` |
| `--config-dir` | `EAGLE_CONFIG_DIR` | launcher, adjudicator, commander, GHQ | `./config` |
| `--data-dir` | `EAGLE_DATA_DIR` | adjudicator, commander, GHQ | `./data/<role>` |
| `--prompts-dir` | `EAGLE_PROMPTS_DIR` | commander, GHQ | `./prompts` |
| `--scenarios-dir` | `EAGLE_SCENARIOS_DIR` | launcher, adjudicator | `./scenarios` |
| `--listen` | `EAGLE_LISTEN` | adjudicator, commander, GHQ | `127.0.0.1:8081`, `127.0.0.1:8082`, `127.0.0.1:8080` respectively |
| `--operator-credential-file` | `EAGLE_OPERATOR_CREDENTIAL_FILE` | launcher | unset |
| `--database-credential-file` | `EAGLE_DATABASE_CREDENTIAL_FILE` | adjudicator | unset |
| `--participant-token-file` | `EAGLE_PARTICIPANT_TOKEN_FILE` | commander, GHQ | unset |

Modes are `development` and `production`. Listener values are explicit IP addresses or DNS names with ports in the range 1–65535. Enclose IPv6 addresses in brackets. Path values may be absolute or relative to the working directory. Paths must contain a nonwhitespace character and no control characters. Omit a credential file setting to leave it unset.

`Parse(role, args, lookup)` accepts an injected lookup and validates effective values without resolving hostnames, opening files or connecting to services. Credential options carry file paths. They do not accept credential contents. The listener setting describes the role's future local listener. Private wake, cutoff and management listeners will require their own configuration when implemented.

Running with no arguments is inert for every application. `--version` works offline as a standalone argument. Other supported configuration invocations validate only. Calc accepts no runtime settings.
