# Releasing

The Release workflow (`.github/workflows/release.yml`) publishes the provider
plugin and the SDKs together, at a version chosen from what changed since the
last release. Nobody picks the number.

## How a release goes

1. Actions, Release, Run workflow on `main`, with "dry run" ticked (the
   default). The run's summary shows the version and every change the version
   comparison found since the last release (schema changes); for anything
   else, read the commits on GitHub. It builds the plugin archives and the
   packages of that version, checks them, and runs the lifecycle tests in
   `examples/` against them. Pull requests to `main` run the same dry run.
2. Run it again on `main` with "dry run" unticked. It builds and checks the
   same, then the release job waits in the environment `release`: approve
   it there.
3. It tags `vX.Y.Z`, creates the GitHub release with the plugin archives
   (`pulumi-resource-mengi-vX.Y.Z-<os>-<arch>.tar.gz`, which Pulumi
   downloads) and their checksums, stages `@mengicloud/pulumi` on npm,
   publishes `pulumi-mengi` to PyPI and `MengiCloud.Pulumi.Mengi` to NuGet, and last
   tags `sdk/vX.Y.Z`, from which Go programs get
   `github.com/MengiCloud/pulumi-mengi/sdk@vX.Y.Z`. The staged npm package
   is not live yet: promote it by hand (step 4 below).

4. Promote the staged npm package by hand (2FA): `npm stage list` to find the
   stage id of the version, then `npm stage approve <stage-id> --otp <code>`.
   Until then `@mengicloud/pulumi@<version>` is not installable; PyPI, NuGet,
   the Go module tag and the GitHub release are already live.

A failed release is finished by rerunning its failed jobs, before any other
release: the tags and the npm, PyPI and NuGet packages already published stay
as they are, and the plugin archives on the GitHub release are uploaded
again, rebuilt from the same commit. If the `packages` artifact has expired
by then, rerunning only the failed jobs fails at the artifact download before
any tag is pushed: rerun all jobs instead, which builds the artifact again.
Once a later release is out, a failed
one can no longer be finished, and its version stays on only the channels it
reached. A release that finds another one finished while it waited fails
before tagging: run it again. Pushing a `vX.Y.Z` tag on `main` by hand also
releases, after the checks and approval, but only when it is the version the
workflow computes; any other tag fails the run.

## Versions

`scripts/next-version.sh` prints the next version (it needs Go, git and jq).
The first release is v0.1.0. After it, a breaking change raises the major
version, any other change of the schema the minor, and no change the patch;
before 1.0 a breaking change raises the minor and the rest the patch. It
compares, from the last release to now (the highest `vX.Y.Z` tag with its
`sdk/vX.Y.Z` tag on the same commit: the workflow adds that tag last, so a
refused or unfinished release does not count):

- `provider/cmd/pulumi-resource-mengi/schema.json`, the schema the plugin
  embeds and serves (`pulumi package get-schema`). CI fails when it differs
  from what `make generate` writes, and the Release workflow checks that
  the plugin in the archive serves it.
- `provider-schema.json` of the Terraform provider version pinned in
  `provider/go.mod`. It tells which arguments replace a resource, which the
  Pulumi schema does not.

From v2 on, Go needs the major version in the module path. In the pull
request that makes the breaking change, set `module` in `sdk/go.mod` to
`github.com/MengiCloud/pulumi-mengi/sdk/vN` and `ImportBasePath` in
`provider/resources.go` to `github.com/MengiCloud/pulumi-mengi/sdk/vN/go/mengi`,
then run `make generate`. The workflow refuses a vN release whose
`sdk/go.mod` lacks the vN module path; it does not check `ImportBasePath`.

## Once, before the first release

No registry credential is stored as a secret: each registry trusts this
repository's `release.yml` running in the environment `release`.

- GitHub: the environment `release` exists, with rvdh as required reviewer.
  In its settings, under "Deployment branches and tags", choose "Selected
  branches and tags" and add the branch `main` and the tag `v*`. The
  workflow checks that a release runs from main, but a changed copy of it on
  another branch would not; this rule holds outside the workflow, and npm,
  PyPI and NuGet trust whatever runs in this environment. Before approving a
  run started by a tag, check that the tag's commit is on main.
- GitHub: the repository secret `MENGICLOUD_READ_TOKEN`, a git.mengi.cloud
  token that can read `mengi-cloud/mengicloud`, which the lifecycle tests
  run against. CI already uses it. Without it a dry run skips those tests
  and a release fails before approval.
- npm: create the organization `mengicloud` (the `@mengicloud` scope). npm
  trusts a workflow only with a package that exists, so publish a
  placeholder by hand, which no release uses: `make build_nodejs
  VERSION=0.0.0`, `npm publish --access public ./dist/mengicloud-pulumi-0.0.0.tgz`
  and `npm deprecate @mengicloud/pulumi@0.0.0 "Placeholder: use 0.1.0 or later."`.
  Then, in the package's settings, add a trusted publisher: GitHub Actions,
  organization `MengiCloud`, repository `pulumi-mengi`, workflow
  `release.yml`, environment `release`, allowed to `npm stage publish` only
  (leave "Allow npm publish" unticked: staged publishing needs just stage,
  and a direct publish stays impossible). npm drops one that publishes
  nothing within two days, so release within two days.
- PyPI: add a pending trusted publisher (pypi.org, Your account,
  Publishing): project `pulumi-mengi`, owner `MengiCloud`, repository
  `pulumi-mengi`, workflow `release.yml`, environment `release`.
- NuGet: add a trusted publishing policy (nuget.org, your user menu, Trusted
  Publishing): repository owner `MengiCloud`, repository `pulumi-mengi`,
  workflow file `release.yml`, environment `release`. Then set the repository
  variable `NUGET_USER` (Settings, Secrets and variables, Actions, Variables)
  to the nuget.org user name, not the email, of the policy's owner, and the
  policy's package glob must be `MengiCloud.Pulumi.Mengi*`. The package ID
  cannot be `Pulumi.Mengi`: nuget.org reserves the `Pulumi.*` prefix to
  Pulumi, and a push under it is refused with 409 "already exists at feed"
  while every read endpoint 404s. The .NET package is therefore
  `MengiCloud.Pulumi.Mengi` (schema `language.csharp.rootNamespace` is
  `MengiCloud.Pulumi`), the pattern other community providers use.
- Pulumi Registry, after the first release: a pull request to
  [pulumi/registry](https://github.com/pulumi/registry) that adds
  `{"repoSlug": "MengiCloud/pulumi-mengi", "schemaFile": "provider/cmd/pulumi-resource-mengi/schema.json"}`
  to `community-packages/package-list.json` and `Mengi Cloud` to
  `tools/resourcedocsgen/pkg/publishers/publisher-names.json`. The registry
  also wants `docs/_index.md` (with front matter), `logoUrl` in the schema
  and a User-Agent naming pulumi-mengi and its version, which this
  repository does not have yet.
