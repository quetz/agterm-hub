---
worth: maybe
where: app/forge/program/program_test.go:TestExec_AStoppedModelLeavesNoProcessBehind
added: 2026-12-31
---
# two tests fail in a Linux container

`TestExec_AStoppedModelLeavesNoProcessBehind` and `TestServer_GoesOnAsANewerReleaseInTheSameProcess` in
`app/agterm-hub/main_test.go` fail there on each run, with and without the race detector: "Condition never satisfied".
Both pass on macOS, the only system the hub is for.

- The first one waits until the stopped `sleep` is gone. Not checked: in a container with no init process nothing
  collects a process whose parent has ended, so its number stays in use although it no longer runs.
- The second one waits for the server to answer as version 1.3.0 after its program was replaced. The cause is not known.

It matters only to who runs the unit tests in a container. A fix would make the tests hold there too, or say why they
need macOS where they are skipped.
