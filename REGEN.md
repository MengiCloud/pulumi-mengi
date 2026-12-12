# Regeneration pull requests

Pull requests from `regen/*` branches are opened by
MengiCloud/terraform-provider-mengi's regen workflow when one of its
`regen/*` pull requests was merged: it pins this provider to that commit
(`make bump-tf-provider REF=<commit>`, branch `regen/tf-<shortsha>`) and
regenerates the schema and the SDKs. No hand edits belong in them.

## The merge rule

`.github/workflows/regen.yml` classifies the pull request's schema diff
against `main` with `cmd/regenclassify` of the terraform-provider-mengi module
that `provider/go.mod` pins (built the same way `scripts/next-version.sh`
builds `cmd/nextversion`; both use that module's `internal/surface`):

- **additive** (only new types, optional inputs, readable outputs) and every
  required check green: auto-merge is enabled (`--auto --squash`).
- **anything else**: the pull request is labelled `needs-review` and waits
  for a person. Auto-merge is disabled again if it was on.

`workflow_dispatch` on the regen workflow classifies the current branch
against `main` and changes nothing.

Note the pin must name a terraform-provider-mengi commit that carries
`cmd/regenclassify` (its `feat/regen-automerge` branch or any later main);
until then the classify job fails and nothing auto-merges, which is the
safe side.

## Set once, by a human

The rule needs two settings on this repository; the workflow cannot set
them itself:

1. **Allow auto-merge**: Settings, General, Pull Requests, "Allow
   auto-merge". Without it the armed auto-merge path fails. (A pull request
   that is already mergeable when the decide job runs is squash-merged at once
   through `mergePullRequest` with `expectedHeadOid` bound to the classified
   commit; the setting does not gate that path, the head binding does.)
2. **Branch protection on `main`** naming the required status checks, at
   least the `check` job of `.github/workflows/ci.yml`, plus **"Require
   branches to be up to date before merging"**. The workflow reads the
   required contexts through the API and merges only when all of them
   completed green; with none configured it always labels `needs-review`. The
   up-to-date requirement makes GitHub reject a merge whose base moved after
   the classification, closing the window between the base check and the
   merge call.

The terraform-provider-mengi repository needs the same two, plus the Actions
secrets documented in its REGEN.md and in mengicloud's
`scripts/providers/README.md`.
