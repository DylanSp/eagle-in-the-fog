# Build and protocol versions

DEV-04 applies ADR-0016 and ADR-0049. Run any of `launcher`, `adjudicator`, `commander`, `ghq` or `calc` with `--version` to write one JSON object to stdout. It contains application name, build version, and the VCS revision when included by Go. Adjudicator, commander and GHQ report `gameplay_protocol`. GHQ also reports `player_api`.

The build version defaults to `development`. Release builds can assign a version with Go link flags.

```sh
go build -ldflags '-X github.com/DylanSp/eagle-in-the-fog/internal/version.buildVersion=0.1.0' -o bin/launcher ./cmd/launcher
bin/launcher --version
```

`Current(application)` returns the metadata, and `Info.Write` encodes it. `CheckGameplay(peer)` requires the exact `GameplayProtocol` string. The gameplay protocol and player API initially both use `v1` and have independent constants. Deployments and data schema versions have separate lifecycles.
