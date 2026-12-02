# Reef 1.0 qualification record

**Technical review completed November 30; coverage and limitations accepted
by the maintainer December 2. 1.0.0 published and deployed December 2.**
The frozen baseline is 0.32.1. All newly executed checks below passed after
correcting the disposable test harness. This is a scoped evidence review, not
a claim that every scenario was manually exercised. The later 1.0 publication
and operator confirmation are recorded separately below.
See [the reviewed release criteria](V1_READINESS.md). Remaining work is tracked
in [#52](https://gitlab.renaudbaivier.com/reef/reef/-/issues/52); #40 completed the
criteria definition, not the release qualification.

Qualification baseline: Reef 0.32.1, reviewed through November 30, 2026.
Current published release: Reef 1.0.0, verified December 2.
Historical 0.32.0 checks, 0.32.1 recovery and the 0.32.0 → 0.32.1 upgrade below
retain their exact scopes and versions.
The versioned 0.32.1 artifacts below are now frozen for this review. The final
1.0 source comparison is recorded below; no existing tag was moved.

## Candidate and agreed scope

| Item | Record |
| --- | --- |
| Maintainer / decision date | Criteria accepted via !65 on November 26; evidence coverage, operational feedback and disclosed limitations accepted December 2. Preparation authorized December 2; publication/deployed-health verified and operator retention/reconnect confirmed the same day. |
| Criteria decision | Reviewed scope/eight gates accepted via !65. Reuse applicable evidence; no mandatory fresh seven-day wait. |
| Operational feedback | Maintainer reports weeks of stable use on November 25; exact versions, dates, environments and exercised workflows not yet recorded. |
| Frozen 0.x version / source commit | 0.32.1 / `856eaa4b1a217dc89b2a931d638f8ee03b689106`, selected for technical review November 30. |
| Central and agent image digests | Public GHCR index and architecture manifests recorded in the frozen-artifact table below. |
| Previous stable version / upgrade path | Operator-driven cold-copy 0.32.0 → frozen 0.32.1 tested November 30. |
| Advertised platforms and tested central/agent pairs | Linux ARM64 central/agent natively; AMD64 central startup/authentication and AMD64 agent with ARM64 central under emulation on the same ARM64 engine. Both 0.32.1. Native Intel Ubuntu operation is maintainer feedback, not a new native AMD64 run. |
| Accepted operational history / additional observation | Weeks of stable QNAP/two Intel Ubuntu use and successful upgrades support unchanged backend workflows. No new waiting window is proposed; exact production digests/dates are not invented. Maintainer accepted this operational evidence and the disclosed coverage on December 2; no additional observation window is required. |
| Final release commit and differences from candidate | !70 source `850bba62824bb0adc7ef183f8708959672527795`, merge/tag `a01f447bb40563405073babc064d7d10412cb012`. VERSION and documentation only; no application, dependency or CI changes relative to the frozen source. Published digests below. |

## Joint review — November 25, 2026

| Point | Confirmed evidence | Remaining question |
| --- | --- | --- |
| Installed version | Maintainer reports the latest central and agents. This feedback preceded publication of 0.32.1. | Exact installed health/version/revisions and image digests have not been independently collected. |
| Routine upgrades | Maintainer confirms central and at least one agent were upgraded while retaining accounts, projects and connections. | Record tested version pairs; this is real upgrade evidence, not an offline-restoration test. |
| Operational stability | Weeks of stable use reported across a QNAP and two Intel Ubuntu servers. | QNAP model and Ubuntu minor versions were explicitly declined by the maintainer; these are not additional prerequisites. Exact production architecture/tool versions remain unverified. Isolated ARM64 evidence is recorded below. |
| Restoration | Disposable remote volume backup/restore passed on Ego on November 25: exact file content/SHA-256, UID/GID 1234:1235 and mode 0640 preserved. | Isolated central account/registry and actual agent identity restoration passed on November 26, detailed below. November 30 fixtures additionally verify configured/registered project recovery, schedules, archives, active consumers, links and cross-version recovery; see the dated scenarios below. This is not every application filesystem or outage case. |
| Builds report | Safari inspection of the NAS Local host confirms Builds 6, uptime-kuma selected, 0 buildable services, no recorded builds, and a populated cache table with 242 records / 16.5 GiB cumulative after Refresh cache. Maintainer also reports no recorded builds for miam shopping. | Local cache loading is verified. Read-only Safari check of remote Vision / deluge, including Refresh cache, returns 0 records / 0 B without a visible error; Builds count is 3 and deluge has 0 buildable services and no recorded builds. This verifies remote UI refresh/empty response, not independent Docker cache completeness or a real build/history round trip. Counter wording remains ambiguous. |
| Remote Ego cache | Initial Refresh cache failed with a generic Buildx error. Maintainer checks: agent 0.32.0 / revision 780a080ddc107a5c242b65d000ff35f75dc62b7b; Buildx works with normal and isolated environment (920 JSON rows / 318519 bytes, normal run 1s). Subsequent Safari refresh succeeds: 920 records / 22.6 GiB cumulative, consistent with Docker 24.23 GB decimal. | Successful real remote cache read confirmed. Initial failure is intermittent/unexplained; no code fix, restart or cleanup performed. A cold-start/deadline explanation remains a hypothesis. No real build/history round trip checked. |
| Real builds and history | Published 0.32.1 central/agent ARM64: successful scratch builds and controlled failures through Local and TLS-relayed APIs; artifact contents and persisted logs/history verified after central/agent restarts. | Uses one local engine with separate fixture projects/state volumes. Does not certify two physical servers, RUN steps, registry base pulls or browser log rendering. |
| Existing automated coverage | Release pipeline 14488 jobs 20198 (Go) and 20199 (frontend), plus delivery/mirror/build/deploy, rechecked successful on November 25. | These are release-baseline results, not newly executed tests or proof of actual restoration/platform behavior. |

Relevant existing regressions include the permission matrix and delayed-result
revocation (`internal/app/permissions_test.go`), persisted accounts and recovery
(`internal/accounts/store_test.go`), remembered sessions after restart
(`internal/app/remember_test.go`), enrollment/revocation/capability isolation
(`internal/agents/registry_test.go`), and updater preservation/exact reconnect/
no replay (`internal/agentupdate/worker_test.go`). Updater tests inject Docker
responses; they complement the maintainer's real upgrade experience.

`TestDockerVolumeBackupsIntegration` is explicitly opt-in and skipped by ordinary
CI. It was executed successfully on November 30, as recorded below; its presence
alone would not be a passed restoration result. It creates owned fixtures,
checks restored content/ownership and failure behavior, and removes its own data.
Private-state disaster recovery is a separate check from volume archive recovery.

## Remote volume restoration — passed November 25

Maintainer performed the workflow on Ego (Intel Ubuntu, agent 0.32.0 / original
revision `780a080ddc107a5c242b65d000ff35f75dc62b7b`), using only named disposable
local volumes and a network-disabled Docker CLI helper.

1. Created `reef-v1-restore-1795647215-525556`, containing `check.txt` with
   `Reef restore check` followed by a newline, owner 1234:1235 and mode 0640.
2. Backed up through Reef; record reported succeeded at 23:54:37, November 25
   (displayed local time). Small archive size rounded to 0.0 MiB.
3. Restored through Reef to the new volume
   `reef-v1-restored-1795647215-525556`; record reported succeeded at 23:55:30.
4. Read the restored volume through a read-only mount. Content matched exactly;
   source and restored SHA-256 both were
   `ebf16ed299e5af920c7b22a3dbdc8ea1234c81829f0563f2aa5e092df9aa5480`;
   numeric ownership and mode both matched `1234:1235 640`.

**Pass for this scenario.** It does not establish database consistency, NAS ACLs,
links, active-consumer restart behavior or central/agent private-state disaster
recovery. Source/restored volumes and backup record have not been cleaned up.
Maintainer reported the backup panel jumping during progress refresh. This was
addressed separately in 0.32.1 / #51, with desktop fixture verification and
publication evidence below. The narrow backup-dialog check passed November 30; a real mobile device was not tested.
No application code changes are included in this documentation branch.

## Isolated private-state restoration — passed November 26

Used the published **0.32.0** central and agent images with original revision
`780a080ddc107a5c242b65d000ff35f75dc62b7b`, Linux ARM64 under local Docker.
All accounts, passwords, cookies, machine credentials, certificates and volumes
were generated solely for these fixtures. No host bind mounts or Docker socket
were attached. Ephemeral container roots were writable for fixture file copying;
this run does not validate production read-only-root behavior.

### Central account and agent-registry state

- Started central with no network and a private anonymous state volume. Created
  an admin, a Local-only viewer and a synthetic enrolled peer using shipped APIs.
- Confirmed viewer mutation denial, stopped central, copied its private state,
  then restored into a different container and new volume. Removed only the
  copied session registry, following the documented older-backup recovery policy.
- Confirmed existing account IDs, roles, host scopes and passwords match; the
  discarded old browser session is rejected and viewer mutation is still denied.
- Confirmed the same synthetic machine credential authenticates after central
  restoration; the already-used enrollment token cannot be replayed.
- Ran the shipped offline `-recover-admin` command against the stopped restored
  fixture. Verified unchanged user ID, intended all-host admin recovery, old
  password rejection and invalidation of the user's previous session.

### Actual agent identity state

- Ran another disposable central, a TLS gateway with a generated trusted test
  certificate and the actual published agent on a dedicated **internal-only**
  Docker network. No ports published, external network or Docker socket.
- Enrolled the agent, stopped it and copied its state into a new agent volume.
  The replacement received the trust certificate but **no enrollment token**.
- Confirmed it reconnects as the same single host; private identity bytes and an
  explicitly synthetic managed-state marker match after restoration.
- Docker inventory is intentionally unavailable without a socket. This does not
  test inventory recovery, an agent upgrade or real registered project recovery.

Image config IDs used: central
`sha256:033e97b8212089b032e1dbaf0596a401c60c419dd547b456de990d552434d14f`, agent
`sha256:b1d8b08021cca43a8a8dc7c931f0b38f0fbe70d4e1fa92f935e99f9981defd1f`.
All owned containers, anonymous volumes and the internal network were removed
by the fixture cleanup. Production installations were untouched. These scoped
passes do not mark the entire upgrade/recovery or platform gates complete.

## Real builds and history — passed November 26

Used the actual published **0.32.1** central and agent, original revision
`856eaa4b1a217dc89b2a931d638f8ee03b689106`, Linux ARM64 under local Docker.
Engine **29.9.3** (linux/arm64), Compose **v5.6.1**, Buildx **v0.38.1**
(`0dbe87f36ed472fe36b6796c3f70b4210a731fc5`) were recorded.
Both ran with read-only roots, writable private anonymous state/fixture volumes
and `/tmp`. Their engine access was the local Docker socket. The TLS agent and
central communicated over an internal-only fixture network with a generated
trusted certificate; no listening ports were published or credentials mounted.
All accounts and enrollment credentials were generated only for this test.

Two uniquely named Compose projects each had one buildable service. Each used
`FROM scratch`, a fixture label and `COPY marker /marker`; `.dockerignore` allowed
only the Dockerfile and marker. No RUN step, base-image pull or application
startup was requested. Each build created only a uniquely named fixture tag.

For Local, then for the real agent through central's relay:

1. GET `/api/builds/project` identified the saved revision and buildable service.
2. POST `/api/builds/action` with confirmation/CSRF, exact revision/service,
   no-cache enabled and pull disabled returned 202. The operation completed.
3. The actual Docker image existed with the fixture ownership label; reading
   `/marker` from a never-started disposable container verified the exact contents.
4. Replaced only the fixture Dockerfile with a deliberately missing COPY source.
   A second accepted build failed visibly; the earlier successful history survived.
5. Read both `/api/builds/history` and `/api/builds/log`. After central restart
   for Local and agent restart for the remote path, exactly the same two build
   identities remained and both log SHA-256 values matched their pre-restart values.
6. Central's login remained valid, the agent retained its identity, host histories
   remained separate, and no extra build or application deployment appeared.

**Pass for these Local and relay scenarios.** Central and agent shared one local
engine, so this does not certify two independent physical hosts. It does not
cover registry authentication/base pulls, RUN steps, browser log layout, cache
pruning or interruption during an in-flight build. No production project was used.
Fixture containers, anonymous volumes, tagged images and the internal network
were removed. No broad cache prune was performed; small build-cache entries may
remain in the local default builder.

Image config IDs: central
`sha256:97cac7a650158defb028cab3f8097abe1d916dd5c71cee9d2bf4421af83a9ca0`, agent
`sha256:944476f8611ab4ab9d00c1c74ae48c4339db75f681e83e2107a6c3b0ce442f23`.
These observed ARM64 config IDs match the frozen 0.32.1 artifacts below.

## Project/archive recovery and scheduled execution — passed November 30

Published central and agent **0.32.1**, original revision
`856eaa4b1a217dc89b2a931d638f8ee03b689106`, ran as read-only containers on
Engine 29.9.3 Linux ARM64, with separate fixture/state volumes and an internal
TLS relay. Both hosts used the same local engine, not two physical servers.
All credentials, projects, archives, volumes and consumers were disposable.
No production state or credentials were mounted.

### Cold recovery into new containers and volumes

- Created one configured and one UI-registered project per host. Registration
  used stopped, labelled fixture containers and exact existing project files;
  these containers were never deployed. Seeded one real scratch build/log per
  configured project and created disabled backup schedules for Local and agent.
- Backed up a distinct test volume on each host with one running and one already
  stopped consumer. Only the running consumer's start timestamp changed; it was
  running again after backup. The already stopped consumer remained stopped.
- Stopped the fixture agent and central, copied configuration/project files and
  private state, then restored into new containers and anonymous volumes. Removed
  copied browser sessions per recovery policy and removed the used enrollment
  token before starting the replacement agent.
- Project identities, names, directories, Compose file lists and UI-registration
  status matched. Build identities/log SHA-256 values, disabled schedule records
  (including owner authorization and targets), archive catalog and checksums
  matched; the same agent identity reconnected without a duplicate host. Old
  browser cookies were rejected and the administrator could sign in again.
- Restored both recovered archives through Reef into new Docker volumes. Verified
  source and destination checksums, regular contents, hard/symbolic links,
  ownership 1234:1235, file mode 0640 and directory mode 0700. Sources and original
  consumer states remained intact.
- Negative checks passed: restoration to an existing volume failed without
  overwriting it; a corrupted archive failed before destination creation; a
  recovered registry with a missing registered Compose file refused startup
  rather than silently discarding the project.

### Cross-version recovery

Repeated the necessary state-recovery path with **0.32.0** central/agent creating
state and **0.32.1** recovering it. Source revision was
`780a080ddc107a5c242b65d000ff35f75dc62b7b`; target revision is listed above.
Configured/registered projects, build logs, schedule ownership/targets, archive
checksums, restored contents and agent identity were preserved. This is an
operator-driven cold-copy upgrade, not an agent self-updater test, in-place
service replacement, downgrade or guarantee for every historical version.

### Real due schedule and completed-slot restart

In another fixture, enabled one Local and one remote volume-backup job for an
actual future UTC minute. No system clock was changed. Both completed once through
central's real scheduler, preserving data and restarting only their running test
consumer. After central restart and another scheduler tick, last-result/slot
identities and the single archive per host were unchanged: no duplicate backup.
A crash during an uncertain claim and a missed/offline slot were not induced.

All owned containers, volumes, tagged scratch images and networks were cleaned
up. Public test/helper images remain cached and no broad builder prune was run.
Self-contained private test drivers live under ignored `work/qualification`;
they are not shipped tests or CI claims. Database consistency and NAS ACLs remain
outside the advertised archive scope. Exact QNAP model and Ubuntu minor-version inventory is not required for these
scenarios; this evidence does not claim an exhaustive distribution matrix.

## Narrow backup-dialog review — passed November 30

Safari displayed a **390 × 760 CSS-pixel iframe** with the real backup dialog,
stylesheet and browser scripts and synthetic responses. In both light and dark:
no horizontal overflow, zero loading-induced top/height movement, unchanged record
focus, retained running/completion scroll and unchanged restoration draft/focus.
Screenshots were inspected. Native Safari Option-Tab moved from the name input
to Review restoration; Escape closed the modal. The preview's diagnostic overlay
is fixture-only and not product UI. No real backup, restore or delete was sent.

This completes the formerly blocked narrow backup-dialog check, not every screen,
keyboard path, touch keyboard or real-phone layout. The later browser review and
Ego assessment are recorded below; coverage acceptance was recorded December 2.

## Environment and scenario evidence

For each test environment, record OS/architecture, Docker/Compose/Buildx/browser
versions, central/agent versions and a non-sensitive host label. For every row in
the readiness scenario matrix, record Local/remote **Pass / Fail / Not run**,
date, reproduction steps and redacted evidence. A central-only case can be N/A on
an agent, with a reason. No runtime result may be inferred from a successful build.

Keep credentials, Compose secrets, cookies, account/agent state archives and
private host paths out of published evidence. Store recovery material privately;
record only the outcome and non-sensitive resource identities here.

| Gate | Review outcome | Evidence and limits |
| --- | --- | --- |
| Core Local/remote workflows | Scoped runtime checks passed; existing regressions reused | Local/relay builds, logs, remote console/navigation/cache and recovery; real Docker resource/standalone integrations. See coverage mapping below for simulated versus physical execution. |
| Upgrade and recovery | Passed for 0.32.0 → 0.32.1 cold-copy path | Accounts, configured/registered projects, build logs, schedules, archives and agent identity retained. Offline admin recovery tested separately on unchanged backend. Self-updater behavior uses existing worker tests and reported operational upgrades. |
| Isolation and permissions | HTTP checks passed; candidate CI reused | Real Local-only viewer gets 403 for remote state and a volume mutation. Candidate permission/session/agent/console regression suites cover revocation, stale targets and replay. No production access changes. |
| Data safety | All eight opt-in integration checks passed | Referenced resources retained, stale targets refused, standalone recreation/rollback and archive failure checks. Real recovery/active-consumer checks above. No production cleanup or broad prune. |
| Platforms | Both advertised architecture images ran | ARM64 native; AMD64 central auth and real agent logs/cache/console under emulation. QNAP/Intel Ubuntu operation reported by maintainer. Native AMD64 qualification was not repeated locally. |
| UI and diagnosis | Scoped visual review passed with observations | Safari desktop light/dark, real loading/empty/disconnect/reconnect states, host/section refresh and two consoles; 390px backup fixture already passed. Zoom/reflow inspected; no full mobile/browser/accessibility certification. Historical Ego error remains unexplained. |
| Quality and delivery | Candidate release checks and public metadata verified | GitLab 16754 / GitHub 45722844528; anonymous index/manifests/configs verified, original revision retained. Subsequent master changes are Markdown only. Plumber maintenance review recorded below. |
| Observation and blockers | No blocking defect observed in executed scenarios | Stable-use feedback supports unchanged workflows; scope limits and two diagnosis observations listed below. Maintainer accepted the residual coverage and classifications December 2. Preparation authorized December 2; publication and operator confirmation recorded below. |

## Frozen artifacts and final runtime checks — November 30

Original source revision: `856eaa4b1a217dc89b2a931d638f8ee03b689106`.
Version labels, source labels and health responses match 0.32.1. Anonymous GHCR
manifest/config reads verified both architectures. ARM64 config IDs exactly match
the previously exercised recovery/build images. AMD64 images were pulled by
immutable child manifest, without replacing an ARM64 local tag.

| Image | Index digest |
| --- | --- |
| `ghcr.io/reefhq/reef:v0.32.1` | `sha256:c1d7a7da8da8c974bb5de84f09b6cc23689bc688f28aae597950bf4cc2cf3916` |
| `ghcr.io/reefhq/reef-agent:v0.32.1` | `sha256:39a9782f9060b3ecf295fe824b3d3e684f7becdc71bdd961de1a48992f9ad634` |

| Image / architecture | Manifest digest | Config ID |
| --- | --- | --- |
| reef / amd64 | `sha256:f3099da0f58159e917394e3e658ee9dd3a1f0343ca25ed3cef8cbe3fa40d10d8` | `sha256:30e5907803104e0fb9741a79cd2013d86764cf869dc4fab5dd4efa3535d1a638` |
| reef / arm64 | `sha256:c76735c905cf87d3e38d7adb7c296aa19152abe8f3aa105af0e6374ebb573b88` | `sha256:97cac7a650158defb028cab3f8097abe1d916dd5c71cee9d2bf4421af83a9ca0` |
| reef-agent / amd64 | `sha256:a39c49caf756d62da579290e288675bbec8ef51b494bde0e7db7894e2fe4241a` | `sha256:262f852b5c40f6805b34eba1801828f32173c022ef0b44a16f38c186348e343b` |
| reef-agent / arm64 | `sha256:8cca8f7940d7a287e4ac9a510ee6563079e4372fc4e7eb5944cbf7347ded5fde` | `sha256:944476f8611ab4ab9d00c1c74ae48c4339db75f681e83e2107a6c3b0ce442f23` |

Environment: Docker Engine 29.9.3 linux/arm64, Compose 5.6.1, Buildx 0.38.1.
ARM64 runs natively in the local macOS Docker runtime; Linux AMD64 runs under
emulation. Exact macOS/Safari versions were not collected. Tests use disposable
accounts, generated certificates, private fixture/state volumes and read-only
application roots. Central and agent use the same local engine; this is not
another independent physical host. The UI proxy publishes only a loopback port.

- AMD64 central starts, reports the expected version/revision, and accepts an
  actual login and authenticated profile request. The AMD64 agent enrolls over
  trusted TLS; inventory/capabilities and real relayed requests work.
- Both stdout and stderr marker streams are read independently for Local and
  remote fixture containers. A Local-only viewer is denied remote state and
  volume mutation (403), using actual HTTP requests.
- Three consecutive cache reads per host return 113 records: Local 0.140–0.173s,
  emulated agent 0.658–0.738s. Later browser reads return 115 records after the
  integration tests added build cache; changing counts are expected.
- Eight existing opt-in Docker integration tests execute successfully:
  `TestDockerImageCleanupIntegration`, `TestDockerImageCatalogIntegration`,
  `TestDockerVolumesIntegration`, `TestDockerNetworksIntegration`,
  `TestDockerStandaloneContainerIntegration`, `TestDockerStatisticsIntegration`,
  `TestDockerReadOnlyBuildxIntegration`, `TestDockerVolumeBackupsIntegration`.
  The test binary was compiled from the unchanged candidate backend using Go
  1.27 with dependency downloads disabled. It is source-level evidence alongside
  the published-image tests, not the shipped binary itself.
- These tests verify exact image/tag cleanup, stopped-container protections,
  stale resource fingerprints, network connect/disconnect, standalone recreation
  preserving configuration/volumes and rollback after an unhealthy replacement,
  real statistics/cache reads, archive data/links/ownership/modes and injected
  stop/export/restart failures around real Docker actions. Standalone image
  delivery is simulated by local retagging; external registry authentication is
  not newly tested. No broad cache prune is performed.

Harness issues were corrected before counting results: an initial emulated agent
handshake missed the harness deadline; later runs and browser reconnection passed.
An internal-only test gateway had no published host port, so a separate loopback
edge was added. Three raw Docker fixture builds initially attempted to write to
read-only `/root/.docker/buildx`; setting a private temporary `BUILDX_CONFIG`
allowed all three to pass. Five other tests passed in the first run. None of
these harness corrections changes Reef or establishes the cause of the Ego incident.

### Browser observations on the actual frozen application

Native Safari uses a separate disposable application tab and generated login;
no password is saved. Desktop screenshots were inspected in light and dark.
Containers filtering, Local log output, the Projects list/remote detail, Images,
Volumes, Networks, Builds, Statistics, Alerts, Schedules, History and the webhook
form were inspected. No real project/resource was mutated through the UI.

- Image/volume/network/statistics loading is explicit; image filtering gives an
  explicit empty result. Remote cache moves from pending to a populated table.
  A project with zero buildable services correctly disables Build and shows no
  recorded history. The Builds badge is the number of managed projects.
- Switching Local → agent stays in Builds and clears the previous host's project
  selection; browser reload retains the agent and section. No stale Local result
  was acted on. The remote project detail displays the saved fixture Compose file.
- Two shells connect to the remote fixture container; a `printf` marker appears
  once. Navigation to Projects retains both connected sessions; closing each
  removes it cleanly. The command only prints generated text.
- Stopping only the disposable agent yields an explicit disconnect/error, retains
  a labelled stale inventory and never substitutes Local data. The pending cache
  read ends in an error. Restart reconnects the same host; manual cache refresh
  succeeds again with 115 records.
- The webhook form is visually readable and Escape closes it. Safari's native
  accessibility tree did not expose this form's descendants during this run;
  screen-reader acceptance is **not** claimed. The backup dialog's previously
  recorded keyboard/focus/390px tests remain scoped to that dialog.
- Additional zoom/reflow inspection keeps the header/navigation available, with
  intentional horizontally scrollable navigation. This is not a measured 390px
  review of every screen or a real touch-device test.

All recorded fixture containers, anonymous/named volumes and networks are removed
after review. Public/tool images and small build-cache entries remain cached;
no unrelated resources, production credentials or configuration are changed.

### Coverage mapping for scenarios not repeated manually

Candidate release pipeline 16754 runs Go tests with the race detector, Go vet,
frontend regressions, delivery and mirror checks. Backend/runtime code has not
changed since the frozen source; later master comparisons contain Markdown only.
This supports reuse under the agreed criteria, without claiming physical actions
that the suites simulate.

| Scenario | Evidence used | Physical case not newly run |
| --- | --- | --- |
| Install / launcher / mounts | Real published-image startup, maintainer NAS/Linux installs, launcher/delivery/path-registration regressions | A second fresh NAS installation or full public two-file installation |
| Accounts / navigation / isolation | Actual login/viewer 403/recovery; candidate permissions, remembered-session, registry and navigation tests | Every role/host combination through Safari |
| Project updates / restarts / tags | Existing update/config/tag/restart and remote-pinning regressions; maintainer's earlier successful GitLab tag update | A new registry-backed whole-project deployment during this review |
| Standalone / resources | All eight real Docker integrations; existing relay/capability regressions | Repeating each mutation on a second physical engine |
| Logs / consoles / builds | Real published Local/remote logs, builds/history/recovery; browser two-shell test; console transport/revocation regressions | Network loss in the middle of physical terminal input |
| Background features | Real due schedules/restart plus existing monitoring, webhook category/delivery, update-notice deduplication and uncertain-claim tests | Sending to an external Discord destination or waiting for another production incident |
| Agent update | Preserved identity in cross-version recovery; maintainer's successful updates; updater/disconnect/source-revision regression tests | Executing the opt-in self-updater against a new physical agent in this review |

These are disclosed coverage limits for the release decision, not additional
results marked Pass. No new waiting period or hardware inventory is imposed.

## Existing evidence to reuse carefully

These observations are real, but qualify only their recorded version and scope.
Map them to the selected candidate and record its digests; repeat checks where
behavior changed or the evidence does not cover the gate.

- **Maintainer feedback, November 25:** Reef has been used for weeks and is
  reported stable. This is accepted as operational feedback, without inventing
  an exact start date, installed version, incident history or scenario coverage.
  A new seven-day wait is not automatically required. Restoration, authorization
  and untested platform behavior still need their own evidence.

- **0.32.0 delivery, November 3:** [GitLab release pipeline 14488](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/14488)
  passed quality/build/deploy/mirror; [GitHub image publication 41637283645](https://github.com/ReefHQ/reef/actions/runs/41637283645)
  succeeded. Anonymous GHCR manifest/config reads verified central/agent Linux
  amd64/arm64, version 0.32.0 and original source revision
  `780a080ddc107a5c242b65d000ff35f75dc62b7b`. This is not native runtime evidence
  for both architectures, a fresh-install exercise or a restored-state test.
- **Renovate, November 24:** [real schedule pipeline 16601](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/16601)
  created dependency MRs after a full dry run. Its configuration and runner tests
  passed. This proves maintenance activation, not compatibility of every proposed
  dependency upgrade.
- **Workflow maintenance, November 25:** [GitLab master pipeline 16723](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/16723)
  and [GitHub Plumber run 45659244913](https://github.com/ReefHQ/reef/actions/runs/45659244913)
  succeeded after the action updates. The artifact reports Plumber 0.7.23,
  A/100 and zero findings; SARIF upload/post-processing succeeded. This does not
  establish application security or an absence of all vulnerabilities.

## Backup dialog fix and 0.32.1 delivery — November 26

[#51](https://gitlab.renaudbaivier.com/reef/reef/-/issues/51) completed after
[MR !64](https://gitlab.renaudbaivier.com/reef/reef/-/merge_requests/64), source
`8af8de55e08bca39d01a4a7dda0263b22d6a61a3`, merged as
`856eaa4b1a217dc89b2a931d638f8ee03b689106`. MR pipeline 16752, master 16753
and [release pipeline 16754](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/16754)
passed. [GitHub image publication 45722844528](https://github.com/ReefHQ/reef/actions/runs/45722844528)
succeeded. Anonymous GHCR config reads verified central and agent v0.32.1 for
amd64 and arm64 with that original source revision.

All 226 frontend tests pass. Four new regressions fail against the previous
implementation. The real Safari desktop synthetic fixture showed about 10px
of loading-induced movement before the fix and zero after it, preserving record
focus, scroll and restoration draft through running/completed updates. An extra
390px viewport check was blocked by lost browser window access at that time.
It was completed successfully on November 30 for the scoped cases below.
No production backup/restore/delete was performed during fix verification.

Runtime source comparison from 0.32.0 to 0.32.1 shows only `web/style.css` and
`web/volume-backups.js` changed; `cmd`, `internal`, `Dockerfile` and `go.mod` are
unchanged. Reuse relevant older evidence with this scope, without relabelling
0.32.0 recovery executions as 0.32.1 tests or assuming rebuilt images are identical.
This patch publication alone did not select a candidate or authorize 1.0;
the separate November 30 review now freezes its artifacts. No complete visual
or 1.0 sign-off is inferred. #51 was moved Done before explicit closure.

## Defects and limitations

Record each finding as a GitLab issue with severity, affected supported scenario,
reproduction, version/environment, outcome risk and verification after the fix.
List open blockers separately from accepted limitations with a usable workaround.
The maintainer accepted the classifications below on December 2; a recurring or
new failure still requires reassessment.

Final assessment of reported symptoms:

- **Builds count:** reproducible expected implementation, not missing history.
  It counts managed projects. The empty history for image-only services is correct.
  The badge wording is a usability limitation; choose a project for its history
  and use Refresh cache separately. No data loss or unavailable build is observed.
- **Initial Ego cache error:** real read-only failure on 0.32.0, followed by a
  successful 920-record retry without a fix/restart. New repeated reads and the
  disconnect/reconnect fixture pass on 0.32.1, but do not explain the old failure.
  Non-blocking classification accepted December 2: recoverable diagnostic failure with a
  usable retry, no mutation or false success observed. If recurring failure makes
  a supported host unusable, reopen diagnosis before release rather than treating
  it as fixed.
- **Residual coverage:** native AMD64 hardware was not repeated here; emulation
  is explicit. No claim is made for all browsers, touch devices, screen readers,
  database-consistent backups, NAS ACLs, arbitrary historical downgrades or all
  crash timings. The maintainer accepted these disclosed limits December 2;
  they remain part of the record and do not become passed physical tests.

The November 30 GitLab open-issue review found #52 (this qualification decision),
#50 (future multi-project Renovate evaluation) and #49 (dependency dashboard);
no separate open blocking bug was listed.

No blocking defect was found in the executed checks. This is an evidence-based
technical assessment, not proof that no defect exists. On December 2, the
maintainer accepted the disclosed coverage, operational evidence and limitation
classifications in response to this review. No new test results are inferred from that acceptance. The subsequent
December 2 instruction authorizes preparing the 1.0.0 release.

## Release decision

- Criteria review: maintainer accepted the reviewed definition through !65 on
  November 26. Applicable evidence can be reused; no mandatory fresh seven-day
  wait. #40 is Done/closed; #52 tracks remaining qualification.
- Technical evidence review: completed November 30 against frozen 0.32.1 artifacts;
  all newly executed checks passed. Candidate release CI is reused for unchanged
  code. The tables distinguish actual, simulated and unexecuted physical cases.
- Open blocking defects observed in executed scenarios: none. Ego's initial
  read-only cache failure remains unexplained; its non-blocking classification and
  the Builds badge usability limitation were accepted by the maintainer December 2.
- Coverage and limitation acceptance: **accepted by the maintainer December 2**.
  Existing operational evidence is accepted without a new observation window.
  A complete physical/manual scenario matrix is not claimed; no unexecuted case
  is relabelled Pass.
- Operational evidence: weeks of stable QNAP/two Intel Ubuntu operation and
  preserved central/agent upgrades; no additional waiting period proposed.
- Maintainer decision: **prepare the 1.0.0 release**, authorized December 2
  after acceptance of coverage and limits. [Upgrade/release checklist](V1_UPGRADE.md).
- Final 1.0 commit, pipelines and public digests: verified December 2, detailed
  below. Deployed health matches; maintainer confirms access, projects and an
  agent reconnect. No new exhaustive physical/manual scenario run is inferred.

#52 is complete following release/publication verification and maintainer
confirmation. VERSION is 1.0.0. Tags and deployment were produced by the existing
CI after the maintainer merged !70; no manual tag or production mutation was
performed during these read-only verification checks.


### 1.0.0 preparation checks — December 2

On `release/1.0.0`, VERSION is 1.0.0 and `CI_COMMIT_TAG=v1.0.0` validation passes.
All 226 frontend tests, the Go race suite, Go vet and Linux amd64/arm64 central/
agent compilations pass; the local launcher also compiles. Delivery/public-image
and mirror-privacy suites pass. Relative documentation links and whitespace pass.
Source comparison against the frozen revision confirms no changes to application,
embedded assets, dependencies, Dockerfile or CI workflows. Changes are VERSION
and documentation, including the upgrade guide and current agent deployment notes.
These are preparation checks, not successful 1.0 publication/deployment claims.


## 1.0 publication and deployment — December 2

[MR !70](https://gitlab.renaudbaivier.com/reef/reef/-/merge_requests/70), source
`850bba62824bb0adc7ef183f8708959672527795`, merged as
`a01f447bb40563405073babc064d7d10412cb012`; tag `v1.0.0` points to that merge.
[MR pipeline 17402](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/17402),
[master 17404](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/17404) and
[tag 17405](https://gitlab.renaudbaivier.com/reef/reef/-/pipelines/17405) succeed.
All tag jobs pass: Go/frontend, mirror, delivery, Renovate validation, build,
deploy and public mirror.

[GitHub publication 46903962882](https://github.com/ReefHQ/reef/actions/runs/46903962882)
succeeds for public tag commit `2f0f710d663fd795041342e8fe8ca770d9f99397`.
The rewritten public tag's `.github/source-revision` contains the original merge
revision above. Anonymous GHCR reads verify version **1.0.0** and that original
revision in central/agent image configs for **linux/amd64 and linux/arm64**.

| Image | Published index digest |
| --- | --- |
| `ghcr.io/reefhq/reef:v1.0.0` | `sha256:1b64d6a2e95bc1c0fd24d351c1d5b7fe3569b23b3d054932d3f3a4bef2bb4db6` |
| `ghcr.io/reefhq/reef-agent:v1.0.0` | `sha256:65a2b5c7b11d89f0c884ba2c25864907dde65283a1084d2226deda970fb0f1a9` |

| Image / architecture | Manifest digest | Config ID |
| --- | --- | --- |
| reef / amd64 | `sha256:f35555b7a5c0de59b6dc78e5d3455a7806f0eecd4cca2ffb1827b5d882e361d4` | `sha256:fe8e90d9f277d57e83ff3325f864b7baedb11aa0bf2626b337a1df506b6d07c7` |
| reef / arm64 | `sha256:5e4436e6006e824a9dffc4e4f63eb60a01f5586f7badbe4cbb94d492ce8c3b30` | `sha256:95878119bf90b0dc9fe9367cd174510b7182aabe06b4afbeaa7ca31aab3d0166` |
| reef-agent / amd64 | `sha256:4d7fdc3b0d759a67de6c37729ba9864460d23f7e9528daa7a186458440b745a2` | `sha256:60742ed71ca6e39dc3ddfaf7fab7411c2791e6032663c082ce3adad9bbd3c665` |
| reef-agent / arm64 | `sha256:37832adce02a77290c60b6592260a370ed7a73fce3c005420ef4eb6ff14fd765` | `sha256:e70a2fd23e6362db34c2d3aabd14b1531d874832eca07b7330d048f8d50f5d83` |

These are new built artifacts, separate from the frozen 0.32.1 digests. Source
comparison shows only VERSION/documentation changes; a new digest is not treated
as byte identity with the qualification image.

A read-only request to the deployed central's `/healthz` returns `status=ok`,
`version=1.0.0`, `revision=a01f447bb40563405073babc064d7d10412cb012`.
The maintainer then confirms all three operator checks: successful sign-in,
projects still present, and at least one connected agent. Exact previous
production version and agent versions were not collected; this confirmation is
not a claim that every agent was upgraded to 1.0 or every workflow was replayed.
Earlier fixture evidence and accepted limitations retain their original scope.

The release closeout is complete. Future defects are assessed on their impact;
Ego's original cache error remains unexplained and is not described as fixed.
