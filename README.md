<!-- SPDX-FileCopyrightText: 2026 Artefactual Systems Limited -->
<!-- SPDX-License-Identifier: CC-BY-4.0 -->

# Provenant Passage

Provenant Passage is a web application for Provenant workflows. Its first
workflow converts Archivematica AIPs into OCFL objects using provenant-import.

This import proof of concept uses Go, Goa, Temporal and Vue, with MySQL,
SeaweedFS and Redis. Upload an AIP, choose what the output should contain,
follow its progress and download the resulting OCFL object.

See [acceptance criteria](docs/acceptance-criteria.md) and
[local evidence](docs/acceptance.md) for this application's requirements,
reproduced results and limits, distinct from the importer's earlier experiments.
The related [Provenant projects](https://opencommit.eu/provenant) are maintained
independently.

For the manually operated OVH demo, follow the [deployment runbook](docs/ovh-deployment.md).
It uses the shared manifests with an OVH overlay, public GHCR images and three
HTTPS interfaces protected by the same Basic Auth credentials. Private values
stay outside the checkout. Live OVH acceptance remains pending.

## Run locally

Prerequisites: Go 1.27.4, Node 26, Python 3.12 or newer, Docker with BuildKit,
kubectl, Tilt and the user-provided local `provenant` cluster. Use a kubectl
version compatible with your cluster; Tilt supplies the normal development
port-forwards. Local acceptance verified context
`k3d-provenant`; commands never change your global current context.

Docker and Tilt fetch the independently maintained
[provenant-import](https://opencommit.eu/provenant/provenant-import) directly
from its online Git repository through a BuildKit named context. No local
importer checkout or provisioning step is required for these image builds.
The build helper uses one environment setting, `IMPORTER_URL`, also supported
in `.tilt.env`. Its default is
`https://opencommit.eu/provenant/provenant-import.git#main`.

```sh
bash hack/build_docker.sh provenant-server
# Select another repository and branch:
IMPORTER_URL='https://example.org/team/provenant-import.git#feature/import' \
  bash hack/build_docker.sh provenant-server
tilt up --context k3d-provenant
```

Use Docker's native [Git context URL format](https://docs.docker.com/build/concepts/context/#url-fragments):
an HTTPS repository URL ending in `.git`, followed by `#` and the selected ref.
For example, `#main` selects a branch, `#refs/tags/v0.1.0` selects an existing
tag, and `#40b72049ce476f08ee77eafc05d32c11b1a3c0be` pins a full commit SHA.
Use `#refs/heads/<branch>` or `#refs/tags/<tag>` to disambiguate names.
Without a fragment, Docker selects the repository's default branch.
`IMPORTER_URL` replaces `IMPORTER_REPOSITORY`, `IMPORTER_BRANCH` and
`IMPORTER_REVISION`; those separate settings are no longer read.
Upstream changes alone do not trigger Tilt, so trigger a server
rebuild to pick them up. Builds require access to that repository and fail if
the repository or ref cannot be fetched. Branches and tags can move; record the
resulting image digest when deploying. The image includes a SHA-256 inventory
of its fetched importer source (excluding Git metadata) at
`/usr/share/doc/provenant-import/source-sha256.txt`.

For native `make importer`/`make build` and CLI comparison checks, obtain the
[provenant-import](https://opencommit.eu/provenant/provenant-import) source from
the public project separately. Provision the same immutable source archive used
by CI's native checks into this project's ignored cache:

```sh
export IMPORTER_ARCHIVE_URL='https://opencommit.eu/api/v1/repos/provenant/provenant-import/archive/21d9649813ac18031eee965e98aa7a54cc7be348.tar.gz'
export IMPORTER_ARCHIVE_SHA256='d2428d9cfd3cdfa7107461309c8884118dd69e3f47c120a4f31007fb63cd505c'
python3 hack/provision-importer.py .cache/provenant-import
```

The helper verifies the archive digest and refuses to replace an existing source
directory. Native Make builds default to `.cache/provenant-import`. To use an
existing source directory elsewhere for those builds, export `IMPORTER_SOURCE`
with its absolute path. Docker and Tilt do not use `IMPORTER_SOURCE`.
The build compiles the importer separately, with its own module graph and
read-only module settings. No converter internals are imported into this
application.

```sh
make tools importer build
cd ui
npm ci --ignore-scripts
npm run check
cd ..
tilt up --context k3d-provenant
```

Tilt builds `provenant-server` and `provenant-ui`, and deploys MySQL, Temporal,
SeaweedFS and Redis in Kubernetes namespace `provenant`. It initializes Temporal's
schemas and namespace before starting the application. Normal startup preserves
data. Automatic Docker cache pruning is disabled.

Local endpoints: UI [localhost:8080](http://localhost:8080), API
[localhost:9000/aips](http://localhost:9000/aips), Temporal Web
[localhost:7440](http://localhost:7440), SeaweedFS admin
[localhost:23646](http://localhost:23646); MySQL forwards to port 3306.
These forwards exist while Tilt runs. Use `.tilt.env` to override `UI_PORT`,
`API_PORT`, `TEMPORAL_UI_PORT`, `SEAWEED_PORT` and `MYSQL_PORT` for collisions.
The context override is `KUBE_CONTEXT`; verify it resolves to the intended local
cluster before use. Manual reset is restricted to `k3d-provenant`.

Set `UI_DEV=true` in `.tilt.env` for Vite and source live updates; the default
serves a production build through Nginx. `TRIGGER_MODE_AUTO=true` enables automatic
application rebuilds; otherwise trigger them manually in Tilt. Both modes proxy
all `/api/` routes, including streaming uploads, downloads and SSE.

## Import an AIP

Open the UI, choose **Upload**, select one `.tar` or `.7z` Archivematica AIP and
choose its output contents:

| Choice | Contents |
| --- | --- |
| Files and preservation metadata (default) | Extracted files and original AIP METS. |
| Files, metadata and original checksum files | Extracted files, METS and original BagIt manifests/tag manifests. |
| Original AIP and extracted content | Complete archive in OCFL v1, extracted files and METS in v2. |

The upload page explains exclusions before submission. Every extracted view
omits submissionDocumentation (including transfer METS), bagit.txt and
bag-info.txt as separate files. The original AIP choice retains these within the
archive. All options receive OCFL inventories and checksums.

Click Uppy's upload button. The chosen option stays fixed for retries. Once the
upload is accepted, the AIP detail page opens to show its import status. The AIPs
list shows queued, processing, completed, error or canceled requests, newest
first. A completed import offers **Download OCFL object**,
a ZIP containing one `object/` directory with the unchanged OCFL object. Below the
details, expand **Package structures** to compare the AM AIP and OCFL trees
side by side (stacked below 992px), or expand **Import event record**
or **Content preservation report** to view the separately stored reports. Each
section loads through the API on first expansion; JSON is
introduced with a short explanation and shown as preformatted text; the content
preservation report is rendered with sanitized HTML.
An error or cancellation has no download or report sections.
If an upload response is interrupted, check the AIPs list before manually retrying;
the server may already have accepted it.

## Architecture and configuration

Goa's streaming API stores the original archive in `am-aips`, persists one AIP
row in MySQL, and starts a UUID-addressed Temporal workflow. A session keeps
download, conversion, report checks, ZIP creation and output uploads on one worker.
Worker loss starts a new workspace and redownloads the source. Success requires
clean reports, valid ZIP, both tree files and all output uploads before committing the
`ocfl-objects` key. The workflow lists source archive entries into
`am-aips/aips/{uuid}/am-aip-tree.txt` beside the original AIP and writes the
complete generated object tree to `ocfl-objects/aips/{uuid}/ocfl-tree.txt`
beside the two reports. These sidecars do not modify either package. Trees
include empty and implicit directories, sort directories before files, and end
with counts excluding the root directory. The UI loads them as literal text
through `GET /aips/{uuid}/structures/{kind}` (`aip` or `ocfl`) on expansion.
Older imports have no tree sidecars and display a missing-structure error;
re-uploading creates them. Redis Pub/Sub carries transient update notifications; the UI
refetches after reconnect and polls active imports to recover missed events.

The application database is `provenant`, with one domain table. Temporal uses
separate `temporal` and `temporal_visibility` databases and its own `provenant`
namespace. UUIDs identify import requests; source BagIt identifiers remain intact.
The server fixes the UTC creation time once and passes it unchanged to retries.

Defaults are in `provenant.toml`. An optional ignored `provenant.local.toml` merges
over them; `--config` selects an explicit file instead. `PROVENANT_` environment
overrides apply last, for example `PROVENANT_DATABASE_DSN`,
`PROVENANT_TEMPORAL_ADDRESS` and `PROVENANT_EVENT_REDISADDRESS`. Tilt mounts the
selected TOML file. Checked-in Kubernetes credentials are disposable development
placeholders confined to `hack/kube/overlays/local`. Override them locally, and
keep private values out of source files. The OVH overlay mounts public TOML from
a ConfigMap and requires database/Redis/S3 credentials from private Secrets.

## Reset disposable application data

Use Tilt's **Reset local application data** button, or explicitly run:

```sh
bash hack/reset.sh --confirm-reset-provenant
```

Reset stops the application, terminates and confirms active import workflows,
recreates only the application database and `am-aips`/`ocfl-objects` buckets,
runs migrations, then restarts the application. Temporal databases and history
remain. Only the named previous reset Job is replaced. If reset fails, the
application stays stopped; inspect `kubectl --context k3d-provenant -n provenant
logs job/provenant-reset` before retrying. Do not trigger another application
rollout while resetting.

## Development checks

```sh
make fmt lint test-race vet workflowcheck build
python3 hack/check-generated.py
python3 hack/reuse-check.py /path/to/reuse
```

The license checker requires REUSE 6.2.0 and checks a source-only copy without
executing Git. `make gen-enums gen-ent gen-goa gen-ui-client gen-mock atlas-hash`
regenerates source-derived files. `make mod-tidy` maintains the module graph.
UI checks run with `npm run check` from `ui/`. Live integration tests use an admin
`PASSAGE_TEST_MYSQL_DSN` with no database name (they create/drop an isolated test
schema), and `PASSAGE_TEST_REDIS_URL` for distinct-instance event fan-out.

For native CLI checks, GitHub Actions pins the importer archive URL and SHA-256 in
[the build workflow](.github/workflows/ci.yml); no repository variables are needed.
CI verifies the digest, provisions the external CLI source in
`.cache/provenant-import`. Docker builds fetch the remote repository and branch
with the defaults above, independently of that native source cache.
CI builds both images locally, checks generation/licensing,
and enforces human DCO sign-off on main. To change the native-check importer
revision, update the workflow and local setup values together after verifying
the new archive and reviewing its source changes against
[the source inventory](docs/importer-source-sha256.json).
See [local evidence](docs/acceptance.md) for validation results and remote CI status.

## Publish container images

Pushing a new `v*` Git tag runs [Publish container images](.github/workflows/publish.yml).
For example, `v0.1.0` publishes:

- `ghcr.io/jraddaoui/provenant-passage-server:0.1.0`
- `ghcr.io/jraddaoui/provenant-passage-ui:0.1.0`

The workflow builds both images before publishing either, using the existing
build helper and the `linux/amd64` GitHub runner. Git tags must be
`vMAJOR.MINOR.PATCH`, optionally followed by a SemVer prerelease:
`v0.2.0-rc.1` publishes `0.2.0-rc.1`. Only the leading `v` is removed. Build
metadata (`+...`) is rejected because `+` is not valid in a container tag;
image tags must fit the 128-character limit. Branch pushes, tag updates and
tag deletions do not publish. Only exact versions are published, with no
`latest`, major or minor aliases.

Release versions must never be replaced. The workflow checks both destination
tags before building and again before publishing, and refuses to proceed if
either exists. Authentication failures, registry outages and uncertain responses
also stop publication. Runs for the same Git tag are serialized. These checks
protect this workflow; they are not an atomic registry lock against a separate
manual publisher. If a run publishes only one image before failing, preserve
that version and publish a new release version after investigating the failure.

Authentication uses `GITHUB_TOKEN` with `packages: write`; no registry secret
is needed. For the existing manually published packages, ensure this repository
has write access under each package's
[Manage Actions access settings](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility#ensuring-workflow-access-to-your-package). Keep
the packages public for anonymous deployment pulls. See GitHub's
[Container registry documentation](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry#authenticating-to-the-container-registry).

Release builds take the single `url` value from
[release-importer.toml](hack/release-importer.toml) in the tagged source tree and
export it as `IMPORTER_URL`. This URL must end in `#<full commit SHA>`; branch
and tag refs are rejected for release builds.
The initial pin is `40b72049ce476f08ee77eafc05d32c11b1a3c0be`, the revision built
in the remote-importer acceptance checks. Review and update this file before
tagging a release that needs a different importer. Repository variables cannot
override this release pin; development Docker/Tilt builds retain their branch
defaults. Pinning the importer fixes that source input, but does not make the
entire build byte-reproducible: base image tags and OS package repositories can
still change.

Image names derive from the repository's lowercase `owner/name`, with `-server`
and `-ui` suffixes. The workflow summary records the importer pin and published
image digest references. OVH settings use matching exact release tags, for example
`ghcr.io/jraddaoui/provenant-passage-server:0.2.0` and
`ghcr.io/jraddaoui/provenant-passage-ui:0.2.0`. The renderer also accepts
`ghcr.io/...@sha256:...` references. Floating tags such as `latest` are rejected.
Record the resolved digests during the [application update](docs/ovh-deployment.md#update-only-passage-server-and-ui);
tags rely on the no-overwrite release policy, while digests fix image content.
Publication does not wait for the separate CI workflow;
push release tags only for revisions whose checks have passed. Tag creation and
push remain human responsibilities.

## Scope and limitations

Conversion retains the importer's profile rules and loss accounting. It does
not authenticate an archive's history or sign an attestation. Trust inputs and
verification policy remain external. This is a local prototype with no
application-level authentication, production-readiness claim or application-level
upload-size ceiling. The separate OVH demo adds Basic Auth; all admitted users
share data and admin access. It currently has no proxy upload-size ceiling.

## AI assistance

This project's implementation was prepared with OpenAI Codex, directed by
the human developer. AI assistance must be disclosed in future human commits.
An AI cannot provide DCO sign-off; the human signer takes responsibility for
origin and licensing. No human sign-off is claimed by these local edits.

## Licensing and contributions

Code, build files and configuration are Apache-2.0; prose is CC-BY-4.0.
See [LICENSES](LICENSES), [REUSE.toml](REUSE.toml), [DCO](DCO) and
[CONTRIBUTING.md](CONTRIBUTING.md). Upstream attribution is retained in
[source reuse](docs/enduro-reuse.md).

The selected repository home is
[jraddaoui/provenant-passage](https://github.com/jraddaoui/provenant-passage).
Local preparation does not create or publish that repository.
