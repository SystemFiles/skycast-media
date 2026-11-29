---
status: accepted
date: 2026-11-29
decision-makers: Ben Sykes
---

# Lint workflows, secrets and manifests on every pull request

## Context and Problem Statement

Argo CD deploys `deploy/production` straight from `main`, and commitlint is the
only PR check. A broken kustomization, an unsafe workflow or a plaintext secret
would only be noticed after merging
([issue #20](https://github.com/SystemFiles/skycast-media/issues/20)). Which
checks run before a PR merges?

## Decision Drivers

* Catch mistakes before Argo CD deploys them
* Same checks as sykesdev-platform-infra
* Each check also runs locally (`task lint`)
* No hosted services or tokens

## Considered Options

* The platform's set: actionlint, zizmor, gitleaks, kubeconform and trivy
* Only render the kustomizations (`kubectl kustomize`)
* Add a formatter check (yamlfmt or Prettier) too

## Decision Outcome

Chosen option: "The platform's set", because it covers workflows, secrets and
manifests with tools both repos already use.

* kubeconform and trivy read the `kubectl kustomize` output of
  `deploy/production` and `local/kind`, so a kustomization that fails to build
  fails the check.
* Accepted trivy findings go in `.trivy/ignore.rego`, one entry per container,
  with the reason.
* gitleaks in CI scans only the PR's commits. Locally it scans bookmarks and
  remotes, because jj keeps abandoned changes under `refs/jj/keep/`.
* `.editorconfig` sets formatting for editors. CI doesn't check it.

### Consequences

* Good, because a broken kustomization or plaintext secret fails the PR
* Good, because a new container that breaks a trivy rule fails until it is
  fixed or ignored on purpose
* Bad, because the ignore file names every container that writes to its root
  filesystem and needs an update when one is added
* Bad, because checks only block merging once branch protection requires them

### Confirmation

* The `Lint` workflow runs these checks on every PR, and `task lint` runs the
  same commands.

## Pros and Cons of the Options

### The platform's set

* Good, because the platform repo already runs it on the same runners
* Bad, because trivy reports findings the stack accepts (apps that write to
  their root filesystem), which need ignore entries

### Only render the kustomizations

* Good, because it's one command
* Bad, because it misses invalid fields, unsafe workflows and secrets

### Add a formatter check

* Good, because formatting stays consistent
* Bad, because neither repo uses one yet, and it would reformat every file

## More Information

* [actionlint](https://github.com/rhysd/actionlint),
  [zizmor](https://docs.zizmor.sh), [gitleaks](https://github.com/gitleaks/gitleaks),
  [kubeconform](https://github.com/yannh/kubeconform),
  [trivy](https://trivy.dev)
* Depends on [ADR-0008](0008-task-and-mise.md) for installing the tools.
