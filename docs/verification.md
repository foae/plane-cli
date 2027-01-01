# Acceptance and final review

Approved strategy: official documentation plus deterministic mocks/fake HTTP servers. **Live Plane end-to-end tests are not required.** Passing mocked protocols is not proof a particular Community/Commercial/Cloud deployment exposes them.

## Test at the consumer boundary

Use `httptest.Server` (and TLS servers where appropriate) with a real CLI parser, configuration resolution, HTTP client and renderer. Inject only remote endpoints, credential backend, deterministic clock/randomness and OS IO seams where necessary. Each request fixture asserts method, trailing-slash path, encoded query, selected auth header and exact meaningful body semantics; each scenario asserts stdout JSON, stderr/error code, files and exit status.

Use isolated temp directories, `t.Setenv` where safe, per-test servers and a fresh command tree. Do not combine process-global env mutation with parallel tests. No real home config/keyring, production network, wall-clock sleeps, global ports or credentials. Use fake clocks and deterministic cancellation synchronization. Binary process tests build once per package/test harness and prove actual exit/stream behavior; do not rebuild per table row.

Tests must catch plausible consumer failures, not source wording, registration counts, private helper shapes or tautological mocked return values. Group cases around behavior; fixture reuse must not hide per-operation method/body differences. Tests accompanying implementation are explicitly requested mock acceptance in this plan.

## Foundation acceptance matrix

| Area | Required scenarios | Evidence |
| --- | --- | --- |
| Offline discovery | Empty home, nested schema paths, version availability, installed binary outside repo | No requests/writes or root-file dependency |
| JSON/output | Large integer, unknown field, null vs 204, closed pipe/SIGPIPE | Exact result/status and cleanup |
| Input | PATCH omission/null/false/zero/empty, duplicate keys, invalid/trailing JSON | Correct bytes or no request |
| Destination | Prefix preservation, escaped IDs, malformed base, changed credential binding | Exact route/auth isolation |
| External auth | Fresh subprocess env, non-loopback logical host, ignored token env, proxy injection | API receives proxy auth only |
| TLS/proxy | Custom CA, untrusted TLS, NO_PROXY, configured HTTP without opt-in | Safe transport; setup-only HTTP warning |
| Secrets | Intentional JSON, ordinary-read redaction, protected-file preflight/delivery failure | No unintended disclosure or repeated mutation |
| Redirects | API/OAuth cross-origin refusal, storage isolation, same-origin policy | No leaked headers |
| Storage | Permissions/symlinks, concurrent updates to different connections, interrupted writes | No lost updates or corrupt files |
| Backends | File default, opt-in keyring, env overrides, external bypass | No silent downgrade or env-token refresh |
| OAuth user | Listener bind, state expiry/replay, headless cleanup, refresh without original env | Persisted bundle and safe lifecycle |
| OAuth bot | Installation grant and renewal, wrong installation, failure | Correct grant/header/body |
| Auth races | Refresh/logout/delete/recreated name, rotation persistence failure, lock timeout | No stale resurrection; partial outcome visible |
| Pagination | Both v2 styles, actual v1 shapes, empty page with next, repeated token | Correct bounded traversal |
| Failures | 401/402/403/404/409/429/5xx, HTML, malformed/oversized JSON | Stable safe error/exit |
| Cancellation | Deadline/interrupt during HTTP, login, wait/lock, transfer | Prompt stop and cleanup |
| Mutations | Missing --yes, dry-run, unknown outcome, documented partial/accepted cases | No unsafe request/replay; correct error precedence |
| Files | Three-phase upload, failed confirm, redirects, HTTP/private storage, overwrite | Exact bytes; no API credentials at storage |
| Tables | Declared columns, absent sparse fields, control characters | Stable safe projection |

Native keyring backends are covered through controlled doubles and cross-builds in required acceptance. Document that these do not prove an unlocked macOS Keychain or Linux Secret Service works on every machine. Optional manual native smoke or live Plane acceptance may add evidence later; neither is silently made a release gate against the user's instruction.

## Per-operation completion

A verified operation has reviewed source provenance, complete request/response/side-effect schema, a real leaf implementation, applicable table/help behavior, exact fake-server request fixture, meaningful success/error scenario and catalog entry linked to those scenarios. Shared harnesses are allowed; blindly generating tests from the same mapping under test proves little. Compare request expectations to independently reviewed official fixtures/contract excerpts.

Catalog promotion to `verified` requires links to the exact reviewed source/hash, fixture/scenario identifiers, owning packet and recorded acceptance result. A source-page alias is not a second operation. Accepted/partial/bulk scenarios are required only where that operation's evidence supports them; shared transport tests exercise generic mechanics without inventing upstream contracts. Review source licensing before committing excerpts or snapshots, retain required notices and record provenance.

A family is complete only when all indexed/supplemental operations are accounted for, including non-CRUD actions and version-specific exceptions. Unsupported **deployment** capabilities are legitimate upstream errors; missing **CLI** mappings within approved scope are unfinished work. Never label an entire family complete because one CRUD path works.

## Planner review gates

1. P00: CLI envelope, exit/safety policy, command mapping conventions, provenance/catalog format and tool/CI baseline.
2. P01/P02: credential binding, proxy/external behavior, secure storage and OAuth mechanics before mass command work.
3. P03: one complete dual-version work-item lifecycle demonstrates architecture and mocks without avoidable abstraction.
4. P04–P09: bounded domain packets; verify exact evidence, typed input presence, pagination and side effects. Review shared contract changes before dependents.
5. P10: reconcile all scope, run release acceptance, review dependency/licensing/security/tool results and install artifacts. No publication without separate authorization.

## Final gate

- Every requested public operation is verified against the documented mock contract, or its genuine upstream documentation gap/conflict is recorded as an approved package-specific completion exception in [API contract gaps](reference/api-contract-gaps.md). Exceptions close source reconciliation, not implemented API coverage. Available but unread documentation and unfinished implementation remain blockers.
- `make check`, race, security and four-target cross-build pass; native fake-server CLI tests pass on Linux/macOS. Record actual commands/versions/results; no rerun just to relabel a failure.
- Snapshot archives/checksums/version metadata, `go install` path and Homebrew formula are exercised per [releases](releases.md).
- Release-version tooling enforces per-work-item SemVer impact, tag/metadata agreement and immutable `v1.0.0` promotion gates. The matching versioned agent skill passes packaged recipe/disclosure checks; explicit update checking passes fake-GitHub scenarios and never adds network access to ordinary commands. See [P10 slices](implementation/10-delivery.md#bounded-delivery-slices).
- No hooks, credentials in artifacts/fixtures, runtime schema download, automatic version fallback, hidden prompts or network-dependent help.
- Documentation examples/catalog agree with actual commands; root status changes from planned to implemented only when true. Compatibility notes explicitly say documentation-backed/mock-tested, not universally live-certified.

If official sources conflict or an operation cannot be mapped from accessible evidence, the implementation model reports exact evidence and asks the planner. It does not invent a fixture as proof of the guessed contract, waive coverage or downgrade scope without approval.

## P10 acceptance record — 2026-11-15

The coordinator accepts the documented mock-tested scope: 820 operations across
P03–P09. The catalog's per-operation verification links identify the operation
record and runnable expectation file; `acceptance_scenario_ids` identify the exact
scenarios. The 27 approved upstream source exceptions are not implemented
operations. The inventory contains 987 indexed sources and six supplements.

Independent bounded planner reviews approved P03/P04 (252 operations), P05/P06
(157), P07 (224), and P08/P09 (187), conditional on coordinator acceptance.
Those conditions are satisfied by the results below. Review repairs cover empty
project archive/unarchive responses, storage-success/output-failure evidence,
download metadata, governance sensitivity and explicit portfolio cursor inputs.
This approval is documentation-backed mock verification, not live edition
certification or authorization to publish.

Executed acceptance:

- `make check PACKET=P10`: passed formatting, lint (zero issues), all Go tests,
  module consistency, packet reconciliation, local docs and version checks.
- After recording planner approvals: `make generate`,
  `go run ./internal/cmd/checkapi --release` and `make docs-check` passed.
  Release reconciliation reported 820 documented/verified operations, 27 approved
  upstream source exceptions and no pending sources.
- `make race`: passed all packages with `-race -timeout=20m`.
- `make security`: zero reachable vulnerabilities; two advisories in required
  modules were reported as not called by this code.
- `make cross`: built Linux/macOS amd64/arm64.
- Native macOS arm64, Go 1.27.4: `make test` passed in an isolated source copy;
  the subsequently added `TestP07PortfolioManualCursor` also passed there.
- `make snapshot`, `make artifact-check` and `make installation-check`, with
  `ARTIFACT_DIR=/tmp/plane-p10-final.Ni1P8I/snapshot`: passed four-target archive,
  checksum, identity, license-notice and packaged-skill acceptance; isolated
  `go install` discovery checks; Homebrew syntax, four-target audit, staged
  local-HTTP installation and formula test on Linux amd64. These are snapshot
  installation checks, not published-release installation evidence.

The default five-seat review (Opus, Sol, Sonnet, Astra, Terra; all completed,
scoring disabled) reviewed the frozen working tree based on
`e23a1b8b4cdf68625fa5a2ef2211394cef29e616`, run `20261115-134757`.
Validated major findings were repaired: immutable publication identity and asset
sets, installation gates, artifact path resolution and release-tool fixture
dependencies. The coordinator's checks above cover the repaired tree.
Configured HTTP remains intentional policy; malformed update metadata remains a
protocol error rather than silently ignored data. Neither is a publication gate
waiver. No tags, releases or external Homebrew taps were published or changed.

Installation acceptance exposed formula style issues and local HTTP-server
lifetime issues, which were repaired before the passing run. Homebrew still
emits its third-party RuboCop configuration warning and nonstandard-prefix
warning for the intentionally isolated test installation; neither failed
acceptance. Native credential services and live Plane deployments remain outside
this deterministic acceptance evidence.

## Upstream API sync acceptance — 2027-01-01

The current verified mock-tested baseline covers 897 operations across P03–P09
(1077 indexed sources, 6 supplements, 27 approved upstream source exceptions),
including the v2 `page-labels` catalog (5 endpoints) and `workspace-pages` label
assignment operations (2 endpoints), plus refreshed `v2-errors` provenance and
allowlisted problem codes.

Default-panel adversarial review (Astra, Opus, Sol; all completed and scored)
reviewed the frozen working tree based on `097e962`, run `20270101-204905`.
Validated findings were repaired before release preparation: conditional `--yes`
confirmation for nonempty `workspace-page label manage` removals, required
request bodies on `page-label update` and `workspace-page label manage`, UUID
and non-blank name validation, list pagination bounds/enums, refreshed
`v2-errors` provenance, explicit cursor-pagination reconciliation, expanded
request/safeguard/pagination tests, and updated skill scope/confirmation
guidance.

This remains documentation-backed deterministic mock acceptance, not live
Plane edition or native keyring certification.
