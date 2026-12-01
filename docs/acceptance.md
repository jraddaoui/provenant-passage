<!-- SPDX-FileCopyrightText: 2026 Artefactual Systems Limited -->
<!-- SPDX-License-Identifier: CC-BY-4.0 -->

# Local acceptance evidence

The [acceptance criteria](acceptance-criteria.md) define the project contract.

Upload copy follow-up (2026-12-01): applied the requested retention wording and
shared option labels, preserving the enum values and Default badge. The help
summary uses the Akar info icon without a separate control or tooltip; RFC 8493
opens in a new tab. `npm run check` and source-only REUSE passed. Browser checks
against local Vite confirmed selection of all three enum values, initial help
collapse, link attributes, and light/dark layouts at 1440px and 390px without
horizontal overflow. Screenshots and results are
`docs/evidence/local/browser/upload-copy-*.png` and `upload-copy-result.json`.
Conversion behavior and remote CI were not rerun for this presentation change.

Reproduced 2026-11-25 in the user-provided local cluster. These results concern
Passage, not the importer's earlier research experiments. No commits,
remote CI execution or publication were performed. Source projects were
read-only. Build images went only to the existing local k3d registry.

## Inputs and verification policy

Verified context `k3d-provenant`, node `k3d-provenant-server-0`, namespace
`provenant`, and `local-path` storage. The global kubeconfig context was unchanged.
Go 1.27.4 builds the server and external importer with separate module graphs,
read-only importer dependencies, and VCS stamping disabled. Goa 3.30.0, Ent
0.14.6 and Temporal SDK 1.48.0 follow inspected Enduro metadata. The necessary
x/tools 0.53.0 generator compatibility change is explained in
[enduro-reuse.md](enduro-reuse.md).

The local and deployed importer executable SHA-256 is
`4d6e4d93ed30bc82b9252db3f20528c071aeda9e500599a9234d320ed351882e`.
Final fingerprints matched all 39 importer source files and 52 Enduro reference
entries. Canonical Apache/CC-BY/DCO files match Provenant byte for byte.
See `docs/evidence/local/final-source-check.json` and the source inventories.

## Report viewing

Conversion report (2026-12-01), prepared with OpenAI Codex assistance:
Passage renders **AIP Conversion report** from `import-event.json` during report
inspection, replacing the CLI Markdown before the existing bucket upload.
Diagnostic retention uses the same renderer. The original JSON stays byte for
byte unchanged. CLI profiles `b`, `c`, `a` map to the current UI option labels.
The requested source/event details, vertical counts, dropped files and packaging
come from JSON. Only an exact `METS.xml` basename receives the transfer METS
explanation; other reasons remain literal text. Option 3 explains packaging
inside v1; warnings retain missing-file details. Missing required evidence or
invalid JSON retains the JSON alone instead of uploading the CLI Markdown.
No workflow command sequence, source archive or OCFL content changed.

Reproduced checks: focused failing report tests followed by passing tests for
the example layout, all three real importer profiles, Markdown regeneration,
unchanged JSON, bucket bytes/retries, non-METS reasons, warning diagnostics and
missing evidence. `make fmt lint test test-race vet workflowcheck build` passed.
Generation/module hygiene passed with 67 unchanged
files; source-only REUSE passed for all 241 files. The locally rebuilt importer
SHA-256 still matches the input executable recorded above.

`npm run check` passed. Browser checks used the actual report component and application styles with
the example report as its API response, in light/dark themes at 1440px/390px.
All five table rows align right/left without page overflow. The browser check
caught Bootstrap overriding header alignment; explicit scoped alignment rules
now preserve the Markdown attributes. Evidence and screenshots are under
`docs/evidence/local/conversion-report/`.

This changes the prior Markdown parity requirement in
[acceptance criteria](acceptance-criteria.md). JSON and OCFL parity remain.
No deployed worker/UI, existing bucket object or remote CI was updated; newly
processed imports use the new report after deployment. Existing reports need
re-import or a separately authorized backfill.

Updated 2026-12-01 with OpenAI Codex assistance: completed AIP details have one
**AIP Conversion report** section showing rendered Markdown, with its expandable
label matching the report heading. The JSON
preview was removed at the user's request; the UI no longer requests or renders
the import event record. `import-event.json` remains in the output bucket and
available through the existing report API.
`npm run check` passed for the label change; the conversion-report screenshots
above predate this text-only follow-up.
`GET /aips/{uuid}/reports/{format}` accepts
only `json` or `md`, streams the fixed output-bucket report key, and closes the
reader. It returns 404 for missing AIPs/blobs and 409 for incomplete imports.
It uses the same access boundary as the existing AIP API; authentication remains
outside this local prototype. The browser loads the Markdown on first expansion,
retains it for reopening, and cancels pending requests when leaving the AIP.

Markdown uses Marked 18.3.0 followed by DOMPurify 3.5.0 sanitization.
This follows [Marked's sanitization guidance](https://marked.js.org/#usage)
and [DOMPurify's HTML profile](https://github.com/cure53/DOMPurify#can-i-configure-dompurify).
The importer and JSON schema are unchanged. Passage's conversion report replaces
the stored Markdown as described above.

Removal checks passed: `npm run check` (lint, formatting, TypeScript, full UI
tests and production build) and source-only REUSE (239 files). The four report
tests cover Markdown-only loading/caching, sanitization, retry and cancellation.
No backend/storage code changed. Live browser checks and deployment were not
rerun for the removal.

Earlier JSON-preview acceptance (superseded by its removal):

The nesting change passed five focused report tests and `npm run check`
(lint, formatting, TypeScript, full UI tests and production build). Source-only
REUSE passed for 239 files. Browser checks against a temporary Vite server on
port 5174, proxying the existing API on 8080, confirmed one top-level report,
JSON below Markdown, initial collapse, separate lazy requests, cached reopening,
exact JSON bytes, absent action links/buttons, and 1440px/390px light/dark layouts
without page overflow. Evidence: `docs/evidence/local/browser/report-record.py`,
`report-record-result.json` and `report-record-*.png`. The temporary tab/server
were closed after checking. Tilt was unavailable on configured port 10355, so
the deployed UI on 8080 was not rebuilt. Remote CI and backend checks were not
rerun for this UI-only change.

Earlier report-endpoint acceptance (2026-11-25):

Reproduced locally: both formats through the HTTP transport, invalid formats
and UUIDs, incomplete imports, missing objects, storage failures, exact bytes,
headers and reader closure. All 35 UI tests pass, including lazy loading, cached
reopening, rendered headings/tables, unsafe HTML removal, missing-report retry
and request cancellation. Formatter/linter, backend tests/race tests,
workflowcheck, UI type checks/build, generation/module hygiene (67 unchanged
files) and REUSE (228 source files) passed. Both local Tilt images rebuilt.

The existing completed CSVmultiLevel AIP
`00f5c57b-553d-46f0-a8e7-53f2d80d5bcd` passed live report viewing: no report request
before expansion, one same-origin API request per format, JSON byte equality to
the API response, rendered Markdown tables, light/dark themes and 390px layout
without page overflow. Evidence and screenshots are
`docs/evidence/local/browser/reports-result.json` and `reports-*.png` beside it.
The first theme check assumed the initial theme incorrectly; the browser script
now explicitly selects a theme before assertions. Full import/CLI parity was
not rerun for this presentation-only change; remote CI remains unrun.

Layout follow-up: home, upload, AIP details and reports now fill the shared
content width. Breadcrumbs sit immediately after the brand; removing the detail
grid's negative row margins aligns its border with the surrounding content.
`npm run check` and REUSE passed. Browser measurements passed for all four pages
at 1440px, 1024px and 390px without horizontal page overflow. Screenshots and
measurements are `docs/evidence/local/browser/layout-*.png` and
`layout-result.json`. Browser checks disable cache to avoid reusing pre-rebuild
page assets. The local UI image was rebuilt; backend behavior was unchanged.

The header breadcrumb uses `ms-3` (16px), and the title link uses
`text-decoration-none`. UI checks and REUSE passed; the local UI rebuilt.
Browser checks confirmed the spacing and no title underline on hover or focus.
Evidence: `docs/evidence/local/browser/header-spacing-result.json` and
`header-title-hover.png` beside it.

Report naming follow-up: the section titles describe their contents, and the
JSON introduction appears inside the expanded section before the literal text.
`npm run check` and REUSE passed; the local UI image rebuilt. Browser checks
confirmed both labels, initial collapse, the explanation placement, rendered
content report, and 1440px/390px layouts without page overflow. Evidence is
`docs/evidence/local/browser/report-labels-result.json` and
`report-labels-1440.png` / `report-labels-390.png` beside it.

Page-height fix: the navbar's 64px minimum plus the header's 1px border made
short desktop/tablet pages one pixel taller than the viewport, because the
sidebar reserved only 64px. The navbar now accounts for that border, keeping the
whole header at 64px. Browser regression checks compare document and viewport
heights for short home/details pages at 1440px, plus home at 820px and 390px.
All now fit without main-page overflow; expanded structures still scroll and
the header/sidebar remain aligned. UI checks and REUSE passed; the local UI
rebuilt. Evidence is `docs/evidence/local/browser/page-height-before.json`,
`page-height-result.json`, `page-height-long-content.json`, and the
`page-height-*.png` screenshots beside them. Tree/report scrolling was unchanged.

## Package structure viewing

Added 2026-11-25 with OpenAI Codex assistance: the session generates
`am-aip-tree.txt` from TAR/7z archive entries and `ocfl-tree.txt` from the
complete generated object. The source tree is stored in
`am-aips/aips/{uuid}/`; the OCFL tree is stored in
`ocfl-objects/aips/{uuid}/` beside the reports. Neither is inserted into the
archive or OCFL object. Trees sort directories first, include implicit/empty
folders and end with counts excluding the root. Control characters and
backslashes in names are quoted; conflicting paths and unsupported special
entries fail generation instead of silently omitting entries.

`GET /aips/{uuid}/structures/{kind}` streams plain text from the fixed source
(`aip`) or output (`ocfl`) key. Completed details have an initially collapsed
**Package structures** section above the reports, with equal desktop columns
and independently scrollable `pre` elements. Medium and smaller screens (below
992px) stack the columns, as requested in the responsive layout follow-up.
Loading is lazy, reopening is cached, failures can be retried independently,
and leaving the record cancels pending requests. Missing older sidecars return
404; incomplete imports return 409. A Temporal version marker preserves the
old command sequence for histories that already passed the new generation
point. There is no backfill; re-upload creates tree sidecars for an older AIP.

Local checks passed: formatting/lint, backend tests and race tests, vet,
workflowcheck, UI lint/format/type checks/tests/build, generated/module hygiene
(67 unchanged files), and REUSE (235 files). Tests cover both archive formats
and all three profiles, exact trees/counts, empty/implicit folders, escaped
names, conflicting paths, cancellation, both bucket routes and HTTP errors,
new generation/upload failures, session retry and the legacy workflow branch.
Both local Tilt images rebuilt successfully.

Fresh browser upload `977f6bac-29a5-4b86-a329-2a4c9a343908` used the published
CSVmultiLevel TAR with `files_and_metadata` (CLI profile `b`) and fixed import
time `2026-11-25T19:28:50Z`. The AIP tree has 12 directories and 23 files; the
OCFL tree has 13 directories and 23 files. API text equals both displayed text
and stored bucket bytes. Independent Python listings of the TAR and downloaded
ZIP match the trees exactly. All 23 object files and both original reports
match a direct run of the unchanged local importer. This is one fresh parity
case, not a rerun of the twelve-case matrix below.

Browser checks passed initial collapse, section order, lazy loading, cached
reopening, full content width and equal columns at 1440/1024px, 390px stacking
without page overflow, both themes, existing reports and ZIP download.
Evidence: `docs/evidence/local/structures/result.json`,
`docs/evidence/local/browser/structures-result.json`, and `structures-*.png`
beside the browser record. Remote CI and human review remain pending.

The structure stacking breakpoint was extended from 768px to 992px at the
user's request. UI checks passed and the local UI rebuilt. Browser measurements
confirm two columns at 1200/992px and two rows at 991/820/768/390px, without
horizontal page overflow. Current evidence and screenshots are
`docs/evidence/local/browser/structures-responsive-result.json` and
`structures-responsive-992.png`, `structures-responsive-820.png`, and
`structures-responsive-390.png` beside it.

## Browser and exact CLI comparison

All twelve production-Nginx browser upload/list/show/download cases passed:
three output choices each for generated synthetic TAR, copied synthetic 7z,
published CSVmultiLevel TAR and generated missing-METS-date TAR. Each record
retains source SHA-256/basename, application profile, CLI profile, UUID and fixed
whole-second UTC creation time. Actual Uppy uploads, UI downloads and live events
were exercised using browser-use 1.0 in its isolated Chromium profile.

For every case the downloaded object's entire relative-path set and file bytes
equal the unchanged CLI output at that same import time. No JSON normalization,
inventory exclusions or timestamp substitutions were used. Only the ZIP's outer
`object/` directory was removed from the comparison root. ZIP container bytes and
filesystem metadata are outside this comparison. Both sidecar reports also match
byte for byte, separately. Profile a retains the original archive bytes under
its original basename in v1 and the exact extracted view in v2.

`rocfl 1.7.0` validated all twelve objects with fixity enabled. Validator logs
retain unsuppressed warnings. Deliberate inventory/payload changes, a missing
file and an extra file all failed the comparison helper. This is exact equality
to the CLI plus a separate OCFL validity check; it does not establish truthful
pre-enrollment history, authentication, production readiness or customer value.

Evidence: `docs/evidence/local/browser/matrix.json`, `matrix-events.json`,
`downloads/`, and `docs/evidence/local/parity/results.json`, per-case files,
validator logs and `negative-controls.json`. All twelve downloads and reports
were retained locally before reset removed the cluster's disposable imports.

Light/dark persistence, Uppy theme updates, mobile navigation, exact second-page
row counts and creation-event reset to page one (including query state) passed.
Unknown-UUID and failed-import details show errors. Importer error/warning pages
provide no download. Screenshots and `paging-result.json` are in the browser
folder. Vite-mode upload/list/show/download, empty state and a blocked-request error
followed by Retry also passed (`vite-result.json`).

## Failure and recovery evidence

Backend tests passed for malformed/profile/filename/archive inputs, one-file
multipart enforcement, copy/close failure, request cancellation with detached
cleanup, DB-create/start failures and ambiguous acceptance. Download tests cover
unknown/non-completed records and absent output blobs. Workflow/activity tests
cover invalid/missing reports, failed equivalence, importer failure/warning,
ZIP truncation/CRC, each of the three output-upload failures, terminal DB failure,
activity retries, session routing and fresh-workspace/redownload recovery.

Live malformed/profile requests returned 400. An AIP without METS and a bad
checksum AIP both ended in `error`, with no output key and download HTTP 409.
The latter's retained report says `warning`; warning was not treated as success.
See `docs/evidence/local/failures/results.json` and retained reports.
A live missing-output check returned 404; the exact downloaded ZIP was restored
and downloaded bytes checked again (`missing-blob-result.json`).

Live worker termination during conversion initially exposed a bug: the failed
session's running activity returned a heartbeat timeout, which was incorrectly
classified as a terminal import failure. The workflow now also checks
SessionStateFailed. A regression test failed before that correction, then passed.
Conversion retest `d59b2e3b-8009-49f5-a014-177935103a78` and output-upload retest
`c8cfb897-b970-4b89-ac59-ddf64bafcb77` passed. Histories prove different worker
session queues, distinct workspaces and fresh source downloads, with unchanged
input identity/profile/time. The output test used a temporary delaying S3 proxy.
Histories, summaries and the initial failure are retained under
`docs/evidence/local/recovery/`.

Live Redis fan-out passed with a publisher and two separately constructed
monitor services, including disconnect cleanup. During Redis shutdown the UI
recovered completion by polling without receiving its completion event, then
reconnected after a separate browser network interruption. Evidence:
`docs/evidence/local/browser/redis-result.json`, `redis-missed-events.json`
and screenshots. UI tests also cover duplicate/out-of-order invalidations,
reconnect, stale page responses and active polling.

## Local engineering checks

Passed: backend build, formatter/linter, full race tests, vet and workflowcheck;
external importer package tests; isolated live MySQL migration/constraint/time/
pagination tests; live Redis fan-out; UI lint/format/TypeScript/build and 31 tests;
Kustomize/Tilt validation and local server/UI image builds. Generation and module
hygiene passed with 67 unchanged files. REUSE 6.2.0 passed using a source-only
staging copy and empty executable PATH, preventing automatic Git discovery.
REUSE covered 223 source files. Runtime images retain upstream, dependency and
icon notices.

The first MySQL test mistakenly used the application schema, allowing startup
reconciliation to see fixture rows. It now requires an admin DSN without a schema,
creates/drops an isolated temporary schema and passed again. Live reset removed
the original stray fixture data. This was test isolation, not production evidence.

The initial local acceptance did not run GitHub Actions. The later reported CI
failure and local provisioning fix are recorded below. A human still reviews
origin/licensing and provides any DCO sign-off. This task claims no human sign-off.

## Deployment side effect

The first Tilt start used its default automatic Docker prune, removing 103
build-cache entries (4.731 GB), beyond project-only resource scope. The user was
informed. `docker_prune_settings(disable=True)` now prevents automatic pruning.
Cached layers may need rebuilding; application data was not pruned.

## Final deployment handoff

Two live resets passed. The first stopped an active import, confirmed its
Temporal termination, emptied the application database and both buckets, reran
migrations and restarted the app. After 65 seconds no old import had repopulated
storage. The second reset repeated successfully. Both retained earlier completed
Temporal histories and the separate temporal/temporal_visibility databases.
See `docs/evidence/local/reset/results.json` and both reset Job logs.

The installed kubectl 1.24 client intermittently timed out forwarding streams
against this 1.31 cluster. Checks inside the cluster remained healthy. Reset
verification used direct in-cluster API reads after one tunnel timeout; the Vite
browser round trip used a temporary NodePort on the local Docker node address.
That service was removed. The delayed importer override/mount/ConfigMap and
upload-delay proxy were also removed. Redis has one healthy replica.

The final default Nginx deployment is healthy. Its configuration and shipped
notices passed checks. Tilt remains running on localhost:10355 with UI :8080,
API :9000 and MySQL :23306. One completed synthetic example remains after reset. Final production-browser
navigation passed; screenshots are `browser/final-home.png` and
`browser/final-detail.png`. The implementation goal is complete; future work
requires human review and a new scope.
All test archives, histories, downloads and comparison outputs remain local under
`docs/evidence/local/` (excluded from images and future version control).

## Documentation and source-location follow-up

On 2026-11-25, project guidance and acceptance criteria were made self-contained,
with public Provenant links replacing sibling-project and research references.
`AGENTS.md` is the sole agent entry point. Development conventions are maintained
locally, adapted for Passage's human-controlled Git and GitHub workflow, with
upstream attribution retained.
Make, Docker, Tilt and CI now default to ignored `.cache/provenant-import` source.
An ignored local Tilt override selects the previously used importer directory.

Focused checks passed: cached archive extraction with a mocked HTTPS response,
digest mismatch/existing-directory rejection, Make dry runs, Docker invocation
with a stub executable for both default and explicit paths (including spaces),
matching Tilt/CI defaults, and all 32 local links across eight Markdown files.
REUSE 6.2.0 passed for 224 source files. No application build, browser acceptance
or remote CI was rerun for this documentation/configuration change.

## CI importer provisioning

On 2026-11-25, the user reported that GitHub Actions failed at importer
provisioning because both repository variables were empty. The build workflow
now carries the archive URL and SHA-256 directly, removing that manual setup
dependency. Local setup instructions use the same values. This supersedes the
initial requirement to configure repository variables before enabling CI.

The public forge's web archive URL returned HTTP 404; its API archive endpoint
worked for revision `21d9649813ac18031eee965e98aa7a54cc7be348`. The downloaded
archive SHA-256 is
`d2428d9cfd3cdfa7107461309c8884118dd69e3f47c120a4f31007fb63cd505c`.
All 39 files match `importer-source-sha256.json`, so this changes provisioning
without changing the previously tested importer source.

Reproduced locally: a real HTTPS download through `hack/provision-importer.py`
with the workflow's pinned values, exact extracted-source inventory equality,
digest-mismatch rejection using the cached archive, existing-directory
protection, workflow YAML parsing and matching README values. REUSE 6.2.0 passed
for 228 source files. Evidence: `docs/evidence/local/ci-importer/result.json`.
No application code changed; backend/UI suites and browser acceptance were not
repeated. The corrected workflow still needs a human commit/push and remote CI
run; no remote pass is claimed.

## Remote importer image builds, 2026-11-30

At the user's request, Docker and Tilt now fetch the importer from a configurable
online Git repository and branch. `IMPORTER_REPOSITORY` defaults to
`https://opencommit.eu/provenant/provenant-import`; `IMPORTER_BRANCH` defaults to
`main`. This supersedes their local `IMPORTER_SOURCE` dependency. Native Make
builds and CLI checks retain the pinned archive described above.
The helper uses a [BuildKit named Git context](https://docs.docker.com/build/concepts/context/#example-combine-local-and-remote-sources)
with an explicit branch ref. Tilt no longer watches local importer files.
The runtime image inventories the fetched source, excluding Git metadata,
instead of shipping the old baseline's fingerprint as its own.

Reproduced locally: seven helper invocation checks (defaults, absent local source,
repository/branch overrides, `.git` suffix, image tags, UI targets and invalid
target rejection); shell syntax; actual Tilt evaluation with default/custom
settings; a complete server image build using remote `main`, resolving to
`40b72049ce476f08ee77eafc05d32c11b1a3c0be`; importer `--help`; runtime licenses,
dependency notices and a 39-file source inventory; rejection of a nonexistent
remote branch. Compared with the historical inventory, five files differ:
`.forgejo/workflows/ci.yml`, `CLAUDE.md`, `README.md`, `go.mod`, and `go.sum`.
This build check does not establish CLI parity for future branch revisions.
REUSE 6.2.0 and local Markdown link/ASCII checks passed.

Evidence is under `docs/evidence/local/remote-importer/`. No application code or
UI behavior changed; broader backend/UI suites and live acceptance were not
rerun. Human review/publication and remote CI remain pending.

## Tag-triggered image publication, 2026-11-30

At the user's request, [Publish container images](../.github/workflows/publish.yml)
builds and publishes both GHCR images on new Git tag pushes. Existing-tag
updates and deletions are skipped. The workflow preserves valid container tag
names, derives package names from the lowercase GitHub repository, uses the
existing build helper and optional importer repository/branch variables, and
authenticates with `GITHUB_TOKEN` plus job-scoped `packages: write`. Both builds
must succeed before either push. Published digest references go in the run
summary. The separate CI workflow is not a publication dependency; release
tags should identify revisions whose checks have passed.

Reproduced locally: actionlint 1.7.12 with ShellCheck/Pyflakes integrations
disabled (not installed), Bash syntax checks for all shell steps, ten valid and
invalid tag cases, lowercase image references, helper build/push arguments,
custom remote importer settings, digest summary formatting, and simulated
server/UI build failures preventing publication. Docker was stubbed for these
workflow checks; no registry login or push was executed. REUSE 6.2.0 passed for
266 source files and documentation links passed. Actual image builds passed in
the preceding remote-importer work; they were not repeated for this workflow.

The [README](../README.md#publish-container-images) and
[OVH runbook](ovh-deployment.md#publish-the-two-public-images) document publication
and package access. GitHub's [registry authentication](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-container-registry#authenticating-to-the-container-registry)
and [workflow access](https://docs.github.com/en/packages/learn-github-packages/configuring-a-packages-access-control-and-visibility#ensuring-workflow-access-to-your-package)
documentation were checked on 2026-11-30. Existing package permissions were not
inspected or changed. Changes remain local and uncommitted; the first real
tag-triggered run and registry publication remain unverified.

## Exact release versions and importer pin, 2026-12-01

The user accepted the release-tagging recommendations. This supersedes the
initial publisher's verbatim Git tags and mutable importer repository variables.
New Git `vMAJOR.MINOR.PATCH[-prerelease]` tags now produce exact image versions
without `v`; no `latest`, major or minor aliases are published. SemVer build
metadata is rejected because `+` is not valid in an image tag.

The tagged [importer pin](../hack/release-importer.toml) fixes the repository and
full commit SHA at `40b72049ce476f08ee77eafc05d32c11b1a3c0be`. The build helper
accepts `IMPORTER_REVISION`; normal Docker/Tilt builds retain `main` by default.
The publisher records the pin, checks both GHCR tags before building and before
pushing, and rejects existing versions, authentication errors and uncertain
registry responses. Same-tag runs remain serialized. This is a workflow guard,
not an atomic registry lock against independent writers. A partially published
release must not be overwritten. Base images/OS repositories remain mutable, so
the importer pin alone does not establish a byte-reproducible build.
OVH already required digest-pinned application images; its deployed references
are unchanged. Deployment continues to use the published digest summaries.

Reproduced locally: importer revision tests first failed on branch selection,
then all 14 release tests passed; ten offline workflow scenarios covered stable
and prerelease versions, both registry gates, both build failures, locked importer
inputs and digest summaries. Actionlint 1.7.12 (without optional ShellCheck and
Pyflakes), shell syntax, 12 existing OVH tests, Tilt revision forwarding and
REUSE 6.2.0 (269 files) passed. The full server image built at the pinned commit
as `provenant-server:release-check`, image ID
`sha256:7fa0cbc3b736c427222cedb70e5062acf98d3897108329ba7c6f4e36c15772ad`.
Anonymous read-only GHCR requests returned HTTP 200 for the deployed server
digest and HTTP 404 with `MANIFEST_UNKNOWN` for an unused test version.

The implementation follows [SemVer 2.0.0](https://semver.org/), Docker's
[full commit Git contexts](https://docs.docker.com/build/concepts/context/#url-fragments)
and the [registry manifest/error protocol](https://distribution.github.io/distribution/spec/api/).
No images, Git tags or commits were published. The authenticated GitHub Actions
run and package permissions remain unverified; no repository settings changed.

## Single importer source URL, 2026-12-01

At the user's request, Docker, Tilt and release preparation now use only
`IMPORTER_URL`. It defaults to
`https://opencommit.eu/provenant/provenant-import.git#main`. The helper passes
this HTTPS Git context directly to BuildKit; fragments can name branches,
explicit tag refs or full commit SHAs. Omitting the fragment uses Docker's
repository-default-branch selection. This supersedes separate repository,
branch and revision environment settings.

The release pin now contains a single `url` with the same previously built
`40b72049ce476f08ee77eafc05d32c11b1a3c0be` commit. Release preparation rejects
moving branch/tag refs and abbreviated hashes, exports only `IMPORTER_URL`,
and records that URL in the run summary. Development overrides cannot replace
the tagged release pin. Native Make's source-directory setting is unchanged.

The updated source-selection tests failed against the old settings, then all
15 release tests passed. Reproduced locally: actual Tilt evaluation preserves
the URL's tag fragment and emits only the combined setting; release preparation
passes its pinned URL unchanged to a stubbed Docker invocation; actionlint
1.7.12, shell syntax and REUSE 6.2.0 (269 files) passed. This changes configuration
plumbing; the pinned Git context was already built above, so no image rebuild,
registry write or broader application test run was needed. Remote publication
remains unverified.

## OVH demo preparation, 2026-11-26

The user requested a manual OVH deployment reusing Tilt's manifests, with public
GHCR images and IP-based access to Passage, Temporal Web and SeaweedFS UI under
the same HTTP Basic Auth. The [runbook](ovh-deployment.md) records the prepared
overlays, ordered apply phases, credential handling and live acceptance steps.
No images were pushed and no OVH resources were accessed or deployed by the agent.

Reproduced locally: the local overlay renders the same Kubernetes objects as the
previous Tilt base; 11 offline deployment/credential checks pass. Both pinned
charts were downloaded and their SHA-256 digests verified. Helm 3.22.1 lint and
template rendering pass; eight edge/TLS resources validate against their chart
CRD schemas. Nginx validates the proxy template with the OVH `1g` body-size setting
using image digest
`sha256:7fc0fb4af7bf006aeb31aea88069976060f8f0a0a86b667126742cc17f4e31ae`.
The local render test caught and fixed a Secret-to-ConfigMap volume patch that
the installed Kustomize did not apply as intended. Python/YAML syntax, local
documentation links and REUSE checks pass. Evidence:
`docs/evidence/local/ovh-validation.json`.

The user subsequently reported image publication and assigned a LoadBalancer IP;
the public settings contain both image digests and the IP. ACME contact and live
deployment remain human-operated inputs and checks.
Pending live evidence: server-side validation, scheduling/storage/network-policy
behavior, trusted IP certificate issuance and renewal, Basic Auth on all three
UIs and `/api`, browser upload/events/download, and backup restoration. Backend
and Vue suites were not rerun: application logic is unchanged. Remote CI has not
run for this change.

The subsequent tool check on 2026-11-26 found kubectl 1.37.3 (Kustomize 5.8.1)
and Helm 4.3.2, replacing the old installed clients. The user reports cluster
version `1.36.6-1`; no live server query was performed. Kubernetes/Helm policies
support this client/server pairing, and cert-manager 1.21 lists Kubernetes 1.36
as supported. All 11 offline checks and both chart lint/template runs passed
again using the installed tools with `--kube-version 1.36.6`. Helm 4 reports a
non-fatal SemVer warning for the upstream cert-manager chart's `v1.21.2` label.

On 2026-11-27, the user reported a Redis Secret rendering failure during manual
deployment. Reproduced with synthetic credentials: kubectl rejects combining
`--from-env-file` and `--from-file` in one command. The helper now adds the Redis
config bytes to the rendered Secret in memory, preserving existing credential
files and the requirement to render all five Secrets before applying any.
The regression test failed on the old command and passes after the fix. It runs
real kubectl client-side rendering against a synthetic kubeconfig and intercepts
the final apply; no cluster access or real credentials are involved. All 12
offline deployment checks pass. Earlier checks validated credential generation
but missed the actual kubectl rendering path; the new test covers that gap.
The guide also removes shell-exit options from interactive setup commands.

## OVH application update review, 2026-12-01

GitHub reports successful [image publication](https://github.com/jraddaoui/provenant-passage/actions/runs/46566361900),
[build/tests](https://github.com/jraddaoui/provenant-passage/actions/runs/46566361833)
and [licensing/sign-off checks](https://github.com/jraddaoui/provenant-passage/actions/runs/46566361765)
for `v0.1.0`, commit `b8368860f5383542ebccd717c266401981385996`.
Anonymous GHCR inspection reproduced the published `linux/amd64` image digests:

- Server: `sha256:a68a6f70f144d37da58b3161d3dcd39c2cfc5c4463e9edd23259c6abb2578f10`.
- UI: `sha256:db62d10f2864d81fff4f5acce0c47ae5815811cc94953f68cf913c9c575dae80`.

The prepared OVH settings now pin those images. Inspection of the published UI
confirmed it lacks the uncommitted OVH upload-limit support. The user chose to
remove that limit for now, superseding the earlier 1 GiB policy. The OVH UI
Deployment no longer sets `PROVENANT_MAX_UPLOAD_SIZE`; local UI sources match
the released image's `client_max_body_size 0`. Resource limits and timeouts
remain in place. The [recurring update procedure](ovh-deployment.md#update-only-passage-server-and-ui)
covers digest selection, context verification, diff/dry run, the two-Deployment
rollout, interruption, post-update checks and schema-compatible recovery.

Reproduced locally: 12 OVH tests and 15 release tests passed. The application
render test now requires exactly the server and UI Deployments in `provenant`.
Comparison of all seven render phases found only the two application image
changes and removal of the UI upload-limit variable; every other object and
the IP/ACME settings are unchanged. The published UI image's normal entrypoint
and `nginx -T` passed with a loopback backend, unlimited API request bodies and
request/response buffering disabled. This is a startup/configuration check,
not an authenticated application test.

Read-only public checks returned HTTP 401 with trusted TLS for Passage, its
`/api/aips` path, Temporal Web and SeaweedFS UI; port 80 returned HTTP 404.
No credentials were sent. These checks do not establish credential acceptance,
certificate renewal, backend isolation or backup recovery.

The user subsequently supplied live command output: the OVH node is `amd64`,
both previous Deployments were ready, the server dry run named only the two
application Deployments, and the live diff contained exactly the two image
changes and upload-limit removal (plus generation increments). The user then
applied that file and reported both rollouts successful. Independent public
checks after that report again returned trusted TLS and HTTP 401 on all three
UIs and `/api/aips`. Running Pod image IDs and authenticated browser acceptance
remain pending. The agent has no OVH kubeconfig context and made no cluster
writes. Evidence is recorded in `docs/evidence/local/ovh-application-update.json`.

## OVH release tag settings, 2026-12-01

At the user's request, exact release tags replace digest-only deployment as the
OVH convention. Settings select server/UI `0.2.0` for Git release `v0.2.0`.
The renderer shares the publishing helper's SemVer grammar and accepts exact
versions/prereleases up to 128 characters, retaining SHA-256 support for content
pinning and recovery. Floating tags, a leading `v`, build metadata and invalid
versions remain rejected. Tag selection relies on the release no-overwrite
policy; it does not make registry tags intrinsically immutable. The runbook
records resolved digests and Pod image IDs as separate evidence.

Reproduced locally: the new release-tag render test failed before the change;
all 14 OVH checks and 15 release checks pass after it. Comparison of all seven
render phases found only the two application image-reference changes. REUSE
passed after moving generated Python bytecode out of the source tree; use
`python3 -B` for local checks to avoid creating that artifact. No application
build or live rollout was run for this configuration change.

Read-only GHCR inspection resolved the published `0.2.0` tags:

- Server: `sha256:8e889c84dd24b340452cbbd7d92238c4a062faa9ec0e1406e57d0c01bc2ed8d8`.
- UI: `sha256:cf9cce5e521f889c58cc2bf0e78b543350eaa0d276d4d1528dd7beff7d1001f5`.

For commit `fb4f311c43c11f406ea7f402afd16f195298ccb2`, GitHub reports successful
[publication](https://github.com/jraddaoui/provenant-passage/actions/runs/46626648814).
At inspection, the [tag build/test run](https://github.com/jraddaoui/provenant-passage/actions/runs/46626648815)
was still running. The tag's licensing workflow passed, but source inspection
shows its DCO job is skipped for tags. The same commit's
[main DCO job failed](https://github.com/jraddaoui/provenant-passage/actions/runs/46626588830)
at the human-author sign-off step; the exact cause is not established by the
public annotation. Resolve that failure and confirm build/test success before
the human-operated rollout. Cluster dry run, diff, rollout and browser acceptance
remain pending. No commits, publication or cluster writes were performed.

Later the user supplied the live OVH diff. It contains exactly the server/UI
changes from the recorded `0.1.0` digests to `:0.2.0`, plus Deployment generation
increments from 2 to 3. No configuration, resource or other workload changes
appear in that diff. This is user-supplied cluster evidence, not an agent-run
dry run or completed rollout.

The release was republished from `67f2f2550c14deb3df91d8ac661942fdf2891e00`.
Read-only GHCR inspection now resolves `0.2.0` to these digests, superseding the
earlier receipts above:

- Server: `sha256:915754b372eac26123c7c71b77de149df0b6d635ae4576ec4fa87eef6a77a148`.
- UI: `sha256:39f3d10108e07be7a78f0412a9c97dee04676cb7bc07f888013b84da7d395c35`.

GitHub reports successful [publication](https://github.com/jraddaoui/provenant-passage/actions/runs/46630617975)
and [main build/tests](https://github.com/jraddaoui/provenant-passage/actions/runs/46629620226)
for that commit. The [tag build/tests](https://github.com/jraddaoui/provenant-passage/actions/runs/46630617888)
were still running, and the [main DCO job](https://github.com/jraddaoui/provenant-passage/actions/runs/46629620007)
remained failed at that inspection.

The user subsequently supplied successful apply/rollout output for both
Deployments. Reported Pods `provenant-server-6fd94cf666-q9t2z` and
`provenant-ui-7f94fdcd6d-hgw7k` select `:0.2.0`; their reported image IDs exactly
match the refreshed GHCR digests above. This establishes the match from
user-supplied cluster output, not direct agent access to the cluster.
Post-rollout unauthenticated GETs reproduced trusted TLS and HTTP 401 for `/`
and `/api/aips`, and HTTP 404 on port 80. No credentials were sent.
Authenticated browser upload/import/events/report/download acceptance remains
pending. No agent cluster writes occurred.
