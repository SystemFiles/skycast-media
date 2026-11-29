---
status: accepted
date: 2026-11-29
decision-makers: Ben Sykes
---

# Run repo commands with Task and pin their tools with mise

## Context and Problem Statement

Local commands (`up`, `down`) live in a `Makefile`, and contributors install
kind, kubectl and helm at whatever version they have. CI will need the same
tools ([issue #20](https://github.com/SystemFiles/skycast-media/issues/20)).
How do we define commands and pin the tools they run, locally and in CI?

## Decision Drivers

* Same commands and tool versions on a laptop and in CI
* CI runners have no Docker daemon, so tools install as plain binaries
* Match sykesdev-platform-infra, so one setup works in both repos
* Exact version pins with checksums

## Considered Options

* Task (`Taskfile.yml`) with tools pinned in `mise.toml` and `mise.lock`
* Keep the `Makefile`, install tools by hand
* Task, with tools installed per CI job by their own actions

## Decision Outcome

Chosen option: "Task with tools pinned in `mise.toml` and `mise.lock`",
because it matches the platform repo and gives the laptop and CI the same
binaries without Docker.

### Consequences

* Good, because `mise install` sets up every tool, and `jdx/mise-action`
  installs the same versions in CI
* Good, because `mise.lock` pins a checksum per platform
* Bad, because contributors need mise and Task instead of only `make`

### Confirmation

* `Taskfile.yml` replaces the `Makefile`. Every tool a task or workflow runs is
  in `mise.toml`.
* Workflows install tools with `jdx/mise-action`, not separate setup actions.

## Pros and Cons of the Options

### Task with tools pinned in `mise.toml` and `mise.lock`

* Good, because the platform repo already works this way
* Good, because Task has task descriptions (`task --list`), dependencies and
  `status` checks without Make's file-target rules
* Bad, because there are two tools to install (mise, then Task through mise)

### Keep the `Makefile`, install tools by hand

* Good, because `make` is already on most machines
* Bad, because nothing pins tool versions
* Bad, because the platform repo uses Task, so the two repos differ

### Task, with tools installed per CI job by their own actions

* Good, because no mise
* Bad, because some linter actions run in Docker, which the runners lack
* Bad, because laptop versions aren't pinned and drift from CI

## More Information

* [Task](https://taskfile.dev), [mise](https://mise.jdx.dev),
  [mise lockfile](https://mise.jdx.dev/dev-tools/mise-lock.html)
