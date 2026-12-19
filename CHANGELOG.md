# Changelog

## 1.1.0 — publication pending

- Default Discord webhooks to Results only, with All events available in Webhooks. Keep outcomes, monitoring alerts, recovery notices and update announcements subject to the selected categories. History and JSON receivers still receive operation starts.

## 1.0.1 — publication pending

- Show tag review progress and Compose or registry validation errors inside the tag browser. Keep the chosen tag available for retry after a failed review.

## 1.0.0 — 2026-12-02

- Establish the 1.x compatibility promise for documented configuration, installation commands, persisted operator state, negotiated agent capabilities and generic webhook fields. Review the qualification evidence and accepted limits in the release documentation.
- Promote the existing 0.32.1 application core to 1.0.0. No application code, dependency, configuration format or agent capability changes are included; accounts, projects and enrolled identities remain in their existing state directories.
- Add upgrade/recovery guidance and a publication checklist. Update central first, preserve agent identities and wait for versioned image publication before pulling the release. Qualification used frozen 0.32.1 artifacts; 1.0 release CI, public image/revision checks and deployed central health passed December 2. The maintainer confirmed sign-in, project retention and an agent reconnect.

## Unreleased — maintenance

- Record maintainer acceptance of the 0.32.1 qualification coverage, operational evidence and disclosed limitations on December 2; keep authorization and publication of 1.0 separate.

- Complete the technical qualification review against frozen 0.32.1 image digests: record AMD64 emulated runtime, Local/remote logs/cache/permissions, eight real Docker integration checks and scoped browser console/navigation/error recovery. Keep coverage limits and maintainer release approval explicit; no version change.

- Record 0.32.1 project/archive recovery, active-consumer safeguards, corrupt/existing-destination rejection, 0.32.0-to-0.32.1 cold recovery, actual scheduled backups without restart duplicates, and narrow light/dark backup-dialog checks. Qualification evidence only; no application release.

- Record actual 0.32.1 Local and TLS-agent build qualification: verified scratch artifacts, controlled build failures and unchanged logs/history after restart. Track remaining 1.0 qualification separately from the completed criteria definition; no new application version or release.

- Document proposed 1.0 compatibility/readiness criteria and a separate candidate qualification record, including public-image delivery and Local/remote workflows. Criteria review does not qualify a candidate or authorize a 1.0 release.

- Prepare self-hosted Renovate schedules for dependency merge requests in GitLab, with a default full dry run, mandatory human merge review and coordinated base/tool/helper/action updates. Cover SHA-pinned GitHub Actions and the Plumber binary together; retain manual maintenance for embedded terminal assets.
- Validate Renovate configuration and real offline dependency extraction in CI without bot credentials. No application dependency versions or release images are changed by this setup.
- Copy Renovate validation inputs through the Docker API so containerized shell runners can use their host daemon without matching checkout paths; retain failure propagation and temporary-container cleanup.

## 0.32.1 — 2026-11-26

- Keep the volume-backup dialog stable during polling: reserve the loading indicator's space, retain unchanged record controls and operation output, and preserve reading position and restoration drafts as progress changes.
- Use a viewport-bounded dialog height so loading and completed operations do not recenter the window. This central UI fix also applies to remote hosts; agents need no upgrade for it.

## 0.32.0 — 2026-11-03

- Build and publish public Reef and agent images on GHCR through GitHub Actions for Linux amd64/arm64, using the automatic GitHub token and version/revision/latest tags; retain independent GitLab production delivery. Preserve original source revisions across the public mirror for agent-update compatibility, without changing older tags.
- Add a Compose installation without cloning or registry credentials, private idempotent configuration preparation and explicit LAN access.
- Default new agent preparations to GHCR and preserve the installed registry during reviewed updates; existing GitLab installations keep their registry. Include license, source and version metadata in both images.

## 0.31.0 — 2026-11-02

- Notify when a managed project image or newer stable Reef version is available, using existing startup/background/manual checks without an open interface or automatic deployment.
- Add Updates available to webhook categories and shared Discord/JSON cards, with project/service/image or installed/available Reef metadata. Remember the last accepted target per host/service/kind across restarts; retry failed/cancelled delivery only after a new successful observation.
- Negotiate update-notices-v1 for remote project image notices (agent0.31.0+), retain existing checks on older agents, and keep remote event batches within the existing byte budget. History groups repeated observations and explicitly distinguishes availability from deployment.

## 0.30.0 — 2026-11-02

- Choose webhook notification categories for Discord and JSON, with Select all / Select none and persistent central preferences. Existing installations keep all categories enabled.
- Filter Local/remote delivery while retaining complete History and remote acknowledgements; excluded events do not count as delivery failures. Explicit Send test remains available independently of category choices.
- Preserve category drafts during polling, reject invalid selections and keep saved preferences when an older API client omits the category fields.

## 0.29.0 — 2026-11-02

- Present Discord webhook events as status-colored cards with friendly action titles, host/target fields, batch results, operation references and native timestamps. Distinguish alert incidents and recovery; add the same shared presentation block to generic JSON while preserving existing schema/event fields and delivery behavior.

## 0.28.0 — 2026-11-02

- Add Restart project to More actions, with host/project confirmation and downtime notice; run Compose restart on existing containers without pulling images, recreating containers or saving a draft.
- Restart a single running Compose container by exact ID from Containers, with an isolated restart review, unchanged sibling containers and existing administration/dependency protections. Remote hosts negotiate compose-container-restart-v1.
- Preserve revision checks, operation locks, recovery guidance, progress and History/webhook events for restarts. Require negotiated project-restart-v1 on remote agents (0.28.0+).

## 0.27.0 — 2026-11-02

- Treat missing image tags as implicit latest when browsing and preparing tag changes; preserve the full repository and leave the saved Compose file untouched.
- Browse public lscr.io/linuxserver tags with scoped anonymous GHCR access, bounded cursor pagination/search and unchanged LSCR image references.
- Browse compatible HTTPS Registry V2 repositories with bounded pagination/search, Basic/Bearer authentication using host-local Docker credentials, exact token-origin policy and explicit private-network opt-in. Distinguish authentication, rate limits, unavailable APIs and network errors.
- Negotiate image-tag-registries-v1 for these additional cases, while preserving existing explicit Docker Hub browsing on older agents.

## 0.26.0 — 2026-11-01

- Browse and search public Docker Hub tags in pages of 50; choose a tag to prepare a reviewed unsaved Compose draft after verifying deployed platforms and that only the selected service image changes. Remote hosts negotiate image-tags-v1 (agent 0.26.0+).
- Distinguish changed images behind current tags from newer patch tags in the Image updates panel; group technical notes under expandable Check details.
- Add Update project beside detected configured-tag image updates, reusing Apply update confirmation and safety checks. The shortcut requires a saved Compose editor and clearly announces whole-project downtime.
- Preserve expanded check details across polling and revalidate host/project, editor state and permissions before dispatching a confirmed action.

## 0.25.1 — 2026-10-30

- Align full-size toolbar/form buttons with input and select heights; use a consistent Refresh button and wrap action groups on narrow screens.
- Keep dialog titles and close buttons accessible while scrolling, using shared spacing across settings and details panels.
- Distinguish loading, failed reads and successful empty results in Builds, build history/cache and Schedules; retain and mark stale schedules after a failed refresh.

## 0.25.0 — 2026-10-30

- Notify signed-in users in the header when a newer stable Reef tag is available on GitHub, with changelog, current/latest versions and last-check status. Check centrally at startup and every six hours; global administrators can check manually. No automatic deployment or agent update.
- Report unavailable or incomplete checks explicitly and preserve a previously detected update during a network failure.

## 0.24.1 — 2026-10-30

- Add a commit-pinned Plumber audit to the public GitHub mirror, with downloadable reports and trusted-context Code Scanning uploads. Run on workflow/config changes, weekly and manually; findings are advisory while runtime failures remain errors.
- Preserve the public workflow through the historical mirror privacy rewrite.

## 0.24.0 — 2026-10-30

- Discover newer patch tags in the same major/minor series and exact variant for public Docker Hub images, independently of configured-tag digest comparison. Verify the proposed manifest for deployed platforms and report unsupported or incomplete searches explicitly.
- Prepare confirmed literal image changes as unsaved editor drafts after checking that normalized Compose settings change only the selected service image. Preserve manual Save/Apply confirmation and all project files during preparation.
- Clarify configured-tag status instead of claiming every image version is current.

## 0.23.0 — 2026-10-30

- Resolve visible project folder aliases before review, show the physical folder and original alias, and persist only the confirmed canonical path.
- Suggest plausible matches for host-only folder aliases and let administrators verify, confirm, persist and remove mappings directly in project setup, without JSON edits or a restart. Suggestions never activate themselves.
- Keep configured `project_path_aliases` as an optional operator override, with authorized-root restrictions, private persistent UI mappings and host-local agent execution.

## 0.22.3 — 2026-10-29

- Keep Buildx client metadata in private temporary storage so cache inspection and Compose builds work with the read-only filesystem used by Reef and agents. Registry credentials remain read-only; upgrade affected agents as well as central Reef.

## 0.22.2 — 2026-10-29

- Keep the current navigation section when switching Docker hosts, including previously visited hosts and agents without support for that section.
- Open Projects at its overview on a different host, retain same-host project detail during capability refreshes and notify resource views only after their host context resets.

## 0.22.1 — 2026-10-29

- Keep the Manage container dialog stable during refresh: reserve loading-indicator space, retain unchanged metadata/result nodes and preserve the current scroll position when content changes.

## 0.22.0 — 2026-10-29

- Manage standalone containers on Local and compatible agents: reviewed start, stop, restart, image update/recreation and deletion without removing volumes or images.
- Keep current configuration, named/anonymous mounts, network settings and published ports; pull before downtime, retain the old container until startup checks pass and attempt bounded rollback on failure.
- Exclude Compose/Swarm, Reef administration, auto-remove and namespace-dependent containers; revalidate immutable identity/configuration before mutations and keep private inspect data off browser/relay/history payloads.
- Journal operation phases privately before Docker writes, require explicit host review after interruption, and record container actions in History/webhooks. Remote management requires the containers-v1 capability (agent 0.22.0+).

## 0.21.0 — 2026-10-29

- Add an opt-in Remember me choice for a fixed 30-day sign-in; keep the default 12-hour session, restart persistence and immediate logout/account revocation.
- Isolate session cookies per installation so Reef instances on the same hostname do not overwrite each other's login; migrate valid legacy cookies without extending their expiry.
- Keep existing agent command lifetime limits when using remembered sessions, without requiring an agent upgrade.

## 0.20.0 — 2026-10-29

- Add read-only per-agent diagnostics in Manage hosts: authenticated contact/inventory freshness, accepted version/protocol, negotiated features and actionable troubleshooting guidance.
- Retain a bounded in-memory observation history for connection/inventory/communication transitions, with generation-bound association and no new agent probes, commands or incoming ports.
- Distinguish current, historical, incompatible, unavailable and unreported states; withhold arbitrary agent error/version text and never expose private identities, credentials or raw transport data.

## 0.19.0 — 2026-10-29

- Add central daily/weekly schedules with explicit IANA timezones, next/last results and reviewed activation for project image checks, volume backups, old untagged-image cleanup and old default-builder cache cleanup.
- Persist claims before dispatch, skip missed/offline/busy slots, handle daylight-saving gaps/folds and block future host schedules after uncertain mutations until explicit review.
- Bind schedules to an authorizing account and host permissions; reuse Local/agent APIs and resource locks without storing passwords or requiring a new agent scheduling capability.

## 0.18.0 — 2026-10-29

- Add host-local volume backups with an explicit downtime review, temporary stop and restart of previously running containers, private verified archives and configurable retention.
- Restore verified backups into a new named volume, preserving numeric ownership, Unix modes and supported links while keeping existing volumes and application configuration intact.
- Add the Backups dialog in Volumes, bounded archive/catalog storage, interrupted-operation recovery guidance, host permissions and the negotiated volume-backups-v1 agent capability.

## 0.17.0 — 2026-10-29

- Replace shared browser access with individual admin/viewer accounts, host assignments, account management and self-service password/session controls.
- Enforce permissions centrally on every UI/API/console route, filter hosts/history/alerts before exposing data and block delayed responses after session revocation.
- Bootstrap admin from the existing password, invalidate shared-login cookies, preserve per-user sessions across restarts and provide offline administrator recovery.
- Require Go 1.24+ for the standard-library password KDF; retain zero external Go dependencies.

## 0.16.0 — 2026-10-28

- Add opt-in monitoring alerts for agent disconnections, unhealthy containers and restart loops, with configurable thresholds and observed-recovery notifications.
- Collect bounded snapshots in the background on Local and compatible agents without blocking heartbeats; distinguish collection failures, maintenance and unavailable coverage.
- Persist incidents and a deduplicated transition outbox, integrate Discord/JSON webhooks and History, and add the Alerts view with policy settings and host filters.

## 0.15.0 — 2026-10-28

- Group resource views before Statistics and History in navigation; replace the long README with a friendly quick start and linked usage/setup/development guides.

- Add persistent action history for Local and remote hosts, with grouped operation outcomes, filters, details and stable pagination.
- Record metadata independently of enabled webhooks, with bounded asynchronous local writes, retention and explicit persistence/loss warnings.
- Deduplicate remote event retries and preserve Docker operation results when history storage fails.

## 0.14.0 — Unreleased

- Add Statistics for Local and upgraded agents: CPU, memory, network and block I/O with explicit counters/rates, search, state filters and 32-container pages.
- Collect bounded non-streaming snapshots only while visible, with pause/resume, cancellation, a short shared cache and per-host concurrency limits.
- Restore statistics filters, page and scroll after reload; distinguish stopped/unavailable metrics from measured zero values.

## 0.13.0 — Unreleased

- Add Networks for Local and upgraded remote agents: inventory, addressing details, bridge creation, targeted unused-network removal and cleanup.
- Connect/disconnect running containers with confirmation; protect built-in and Reef administration networks and retain stopped-container references.
- Restore the Networks view and filters across reloads, and include network actions in webhook events.

## 0.12.3 — Unreleased

- Highlight a managed project only while its detail is displayed, keeping editor drafts when returning to Projects.

## 0.12.2 — Unreleased

- Remember dismissed cleanup results across page reloads, scoped by host and panel.
- Keep Dismiss in a sticky panel heading instead of below all result rows.

## 0.12.1 — Unreleased

- Hide image, volume and build-cache operation panels after successful completion.
  Keep failed/partial outcomes readable with a dismiss control that survives polling.

## 0.12.0 — Unreleased

- Add explicit local launcher --lan and --local modes, preserve existing private
  runtime/host ports, and explain local/network access in CLI output.

- Print actual Docker-published access URLs after local startup/status, including
  server network addresses for wildcard bindings and IPv6/custom-port support.

## 0.11.1 — Unreleased

- Keep the Webhooks button above the managed-project navigation so switching to
  Projects does not move it down the sidebar.

## 0.11.0 — Unreleased

- Send action starts/results to Discord or a generic JSON webhook, with private
  destination settings, an explicit test action and visible delivery status.
- Persist bounded queues, sanitize metadata and retry transient delivery failures
  with rate-limit handling; keep webhook failures separate from Docker operations.
- Relay remote action events through authenticated HTTPS with generation-scoped
  capability negotiation, durable acknowledgements and host-bound deduplication.

## 0.10.0 — Unreleased

- Update prepared remote agents from Manage hosts to central Reef's exact stable
  version and revision, with explicit confirmation and durable progress/outcomes.
- Preserve identity and private configuration; reject busy hosts and active
  consoles, validate downloaded images and require the replacement to reconnect.
- Add optional one-time host updater setup and agent-update-v1 negotiation;
  report interrupted/uncertain outcomes without automatic replay or rollback.

## 0.9.0 — Unreleased

- Build saved managed Compose services explicitly, with no-cache/base-image pull
  options, bounded logs and persistent per-project build history.
- Inspect default-builder cache and review exact reclaimable records for targeted
  cleanup, retaining mutable/in-use/changed records and shared storage safeguards.
- Add a host-scoped Builds page with isolated log refresh and builds-v1 agent
  negotiation; serialize builds/cache operations with project/storage mutations.

## 0.8.2 — 2026-10-27

- Accept the full image selection in one cleanup request, process it in automatic
  batches and report live per-image progress instead of stopping at 100 images.
- Scan inventory once per batch, recheck exact images before removal and retain
  container/identity protections; negotiate large selections with remote agents.

## 0.8.1 — 2026-10-27

- Show visible loading/refreshing indicators across inventory lists, preserve
  existing rows and layout during refresh, and distinguish unavailable inventories.

## 0.8.0 — 2026-10-27

- Show host-scoped total counts for Images and Volumes in the main navigation,
  refreshed in the background independently of page filters.

- Manage Docker volumes on Local and upgraded remote agents: inventory, details,
  creation, explicit deletion and reviewed batch cleanup of unused volumes.
- Protect running/stopped container references and changed volume identities;
  confirm permanent data loss and serialize volumes/images/Compose mutations.
- Negotiate volumes-v1 per agent connection and restore the Volumes view on reload.

## 0.7.0 — 2026-10-27

- Manage Docker images on Local and remote hosts: inventory/details, pull,
  add/remove tags, selected deletion and reviewed cleanup of unused images.
- Retain images used by stopped/running containers, recheck changed references,
  and report bounded background operations per host without force/global prune.
- Negotiate images-v1 with upgraded agents and restore the Images view on reload.

## 0.6.1 — 2026-10-27

- Remove Docker Desktop as a launcher requirement on Linux/macOS. Accept local
  Unix-socket Docker contexts and mount the selected native Linux engine socket,
  including rootless Docker, while retaining installation engine identity checks.

## 0.6.0 — 2026-10-27

- Extend outbound agents with remote logs, consoles, project registration, Compose
  editing/actions, image checks and targeted cleanup using the shared Reef engine.
- Keep editor drafts, operation state and console routing isolated by host; preserve
  agent identities when upgrading and negotiate capabilities with older agents.

## 0.5.0 — 2026-10-27

- Check managed-project image updates automatically and on demand by comparing
  registry manifests with deployed image contents for the matching platform.
- After a successful Apply update, remove replaced untagged images only when
  updated containers are running/healthy and no container still uses the image.

## 0.4.0 — 2026-10-27

- Restore the current page, managed project, Docker host, filters and scroll
  position after reloading the same browser tab.

## 0.3.3 — 2026-10-27

- Generate bootstrap secrets with OpenSSL on NAS systems without od, keeping
  existing installation files intact when preparation is retried.

## 0.3.2 — 2026-10-26

- Build release platforms separately with Docker's integrated builder and assemble
  registry manifests afterward, avoiding a nested BuildKit/runc incompatibility.

## 0.3.1 — 2026-10-26

Buildx provisioning succeeded; initial image publication then failed in the nested
BuildKit runtime while masking /proc/acpi. No server deployment occurred.

- Release builds supply Buildx from the official Docker CLI image when the shell
  runner lacks it, using an isolated job configuration without changing runners.

## 0.3.0 — 2026-10-26

Source tag created; initial image publication failed because Buildx was unavailable
on the build runner. No server deployment occurred.

- Prepared opt-in stable-tag delivery: immutable release tags, multiarch registry
  images, authenticated deployment webhook and exact version/revision health
  checks. Production target and CI activation remain operator-configured.

- Shared Reef SVG favicon on the login, main application and console pages.

- GPLv3 licensing and a GitLab-to-GitHub mirror for ReefHQ/reef (ReefLabs), with
  private session notes removed from every public branch/tag and its history.

- Multi-host inventory through outbound HTTPS agents, with one-use enrollment,
  durable identities/revocation, host selection and stale inventory indicators.
  Agents are disabled by default; remote logs, consoles and Compose operations
  remain unavailable. Local workflows retain their existing configuration.

## 0.2.0 — Previous development baseline

- Prevented the console frame from flashing white while its document loads.

- Login sessions survive Reef restarts/rebuilds until their original 12-hour
  expiry; logout and password changes revoke them durably.

- Removed the offline demo mode and its launcher/fixtures; Reef now uses Docker
  only, with explicit configuration/password and strict origin validation.

- Consistent input/select heights with original filter width proportions;
  local Reef installations use `restart: unless-stopped`, including migration
  of existing UI service definitions on launcher `up`.

- Read-only container/application stdout/stderr logs, with service selection,
  stream filters, bounded history and quiet automatic refresh.
- Persistent multi-session container console inside Reef, with explicit Connect,
  sh/bash selection, terminal resizing and session ownership checks. Accessible
  from Containers, project rows and the project editor, with a service picker.
  Sessions survive navigation, tab switches, panel reduction and resizing;
  configurable defaults are 8 per login and 16 per instance.
- CI validates SemVer in `VERSION` and checks release tags against that file.
- Container details from inventory and managed projects, with consistent
  Logs/Console action ordering and individual service/container access.

## 0.1.0 — Initial development baseline

- Local Docker inventory, Compose project registration, editing, operation logs,
  save/update/start/stop workflows and system/light/dark themes.

These headings do not imply that Git tags or published releases exist.
