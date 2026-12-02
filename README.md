# Reef 🌊

**Your Compose projects, made simple.**

A home for your Docker containers, Compose projects and remote hosts. Check what’s
running, read logs, open a shell and ship an update — without losing your place.

Built with Go’s standard library. One application process, embedded assets,
no database and no CDN.

**Preparing 1.0.0 · Latest published release: 0.32.1** · [Changelog](CHANGELOG.md) · [Roadmap](docs/ROADMAP.md) · [GPLv3](LICENSE)

**Coming in 1.0:** the existing Reef core with an explicit compatibility promise,
reviewed recovery evidence and documented limits. No application behavior changes
from 0.32.1. [Upgrade notes](docs/V1_UPGRADE.md).

> **Upgrading from a version before 0.17.0?** Sign in with username **`admin`**
> and **your existing Reef password**. Reef now uses individual accounts, so you’ll
> need to sign in again after the upgrade. You can then change your password and
> manage users from your username in the header.
> [Accounts and upgrade details](docs/USERS.md#upgrade-an-existing-installation)

## 🚀 Get your feet wet

**Install the published image, without cloning Reef.** Public distribution uses
GitHub Container Registry: `ghcr.io/reefhq/reef` and `ghcr.io/reefhq/reef-agent`,
for Linux **amd64 and arm64**. Choose an explicit release for installations;
`latest` follows published stable versions. GitHub Actions builds and publishes
these images when a version tag reaches the public mirror.

**Ready to install:** Reef **0.32.1** and its agent are publicly available.
Follow the [image installation guide](docs/CONTAINER_IMAGES.md) to get started.

The guide covers the two-file Compose setup, initial password, LAN access,
upgrades and agents. No registry login is needed for public images.

**Prefer running from the source checkout?**

From the Reef checkout, with a running local Linux Docker engine, Docker CLI,
Compose v2 and Buildx:

```sh
./reef-local.sh up
./reef-local.sh password
```

Open the URL printed by the first command and sign in with the generated
password, using **admin** as the initial username. Reef prefers **8099** when available. Linux Docker Engine works;
on macOS, use a local Docker runtime. Docker Desktop is optional. You don’t need
Go, Node.js or Python installed to launch Reef this way.

Want to open Reef from another computer on your network?

```sh
./reef-local.sh up --lan
```

Use the **server IP printed by Reef**, not `0.0.0.0`, in your browser.
A fresh launch without a flag binds to `127.0.0.1`; later launches remember your
choice. `./reef-local.sh up --local` switches back to this machine only.

| Need to… | Run |
| --- | --- |
| Start or rebuild Reef | `./reef-local.sh up` |
| Find its URL and status | `./reef-local.sh status` |
| Read the initial admin password | `./reef-local.sh password` |
| Stop Reef | `./reef-local.sh stop` |

Account passwords can be changed from your username in the header. The command
above prints the bootstrap password, so it won’t reveal a password changed later.

**Staying a while?** Check **Remember me for 30 days** when signing in. Leave it
off for the usual 12-hour session. [Session details](docs/USERS.md#sessions-consoles-and-admitted-operations)

Your configuration and accounts survive restarts in the private `.reef-local/`
folder. Stopping Reef leaves your applications running. Rebuilding can recreate
Reef itself, so let active operations finish first.

[Local setup details](docs/LOCAL_SETUP.md) · [Deploy on a server](docs/DEPLOYMENT.md)

## 🧭 What’s on deck?

| In Reef | What you can do |
| --- | --- |
| **Containers** | Inspect containers, read logs, open consoles, restart an individual Compose container and manage standalone containers. |
| **Projects** | Connect existing Compose projects, edit and validate their main file, save backups, start, restart, stop and apply updates. |
| **Images** | Inspect usage, pull images, manage tags and review unused-image cleanup. |
| **Volumes** | Inspect references, create volumes, back up their data, restore into a new volume and review cleanup. |
| **Networks** | Inspect addressing and usage, create bridge networks and connect or disconnect running containers. |
| **Builds** | Build saved project definitions, read build results and review default-builder cache cleanup. |
| **Statistics** | Watch CPU, memory, network and disk I/O, with pause/resume and per-container measurements. |
| **Alerts** | Detect agent disconnections, unhealthy containers and restart loops, with configurable delays and recovery notifications. |
| **Accounts** | Give each person a username, role and selected hosts; manage passwords and sessions from the header. |
| **Schedules** | Run image checks, volume backups and reviewed age-based cleanup daily or weekly, with an explicit timezone. |
| **History** | Follow actions and results across hosts, with search, filters and operation details. |

Console sessions live in a bottom panel, so you can keep navigating Reef while
working in several shells. Refreshing the page restores your view, filters,
selected host and scroll position; live shells and unsaved drafts are not restored.
Switch servers and keep your current section; Reef loads the new host’s data.
In Builds, choose a managed project for its Reef build history; **Refresh cache**
reads the selected host’s default builder.
Light, dark or system theme? Your choice.

**Keep your channel in the loop.** Discord webhooks show clear action cards with
status colors, host, target and batch results. JSON receivers get the same card in a `presentation` block alongside the original
event, ready for your own display. Choose the notification categories you want
in Webhooks; your full action History stays available in Reef. **Updates available**
can notify you about project images and newer Reef versions while the interface is
closed. Each unchanged update is remembered across restarts. [Webhook setup](docs/WEBHOOKS.md)

**A newer Reef on the horizon?** The header lets you know when a newer stable
version is tagged on GitHub. Open **Reef updates** for the changelog and last check;
global administrators can also **Check now**. Checks run at startup and every six
hours. Reef does not update itself, and a tag may appear before its Docker image
is ready. [Update checks](docs/REEF_UPDATES.md)

The **Manage** panel refreshes container status without moving your reading position.
Forms share control heights, action groups wrap on narrow screens and dialog close
buttons stay within reach while you scroll. Loading, empty results and failed reads
have distinct messages, including Builds and Schedules.

[Explore the usage guide](docs/USER_GUIDE.md) · [Standalone containers and safe updates](docs/STANDALONE_CONTAINERS.md)

## 🛠️ Bring your existing projects

Reef starts by discovering containers. **Seeing a project does not give Reef
permission to manage it.**

1. Open **Projects**, then **Manage this project** beside the Compose project.
2. Check its existing folder, Compose file order and any interpolation env files.
   Reef resolves visible folder aliases and shows the physical path before confirmation.
3. Review and confirm. Its editor and Compose actions become available.

Your files stay where they are. Project mounts must preserve the same absolute
paths on the host and inside Reef. Registration uses configured authorized roots;
by default, these come from the parent of the Reef installation directory.
If a NAS alias exists only on the host, **Allowed folders & mounting help** can
propose a matching folder. Confirm the correspondence once; Reef remembers it
without editing JSON or restarting. [Folder aliases](docs/CONFIGURATION.md#project-folder-aliases).

**Save file** validates and saves without restarting services. **Apply update**
pulls and recreates the project, checks running/healthcheck state and removes
eligible replaced images. Expect downtime during recreation. Image-update checks
also run automatically, with a manual check available. For public Docker Hub
images, Reef can suggest a newer patch tag in the same version series and variant.
**Review tag change** prepares an unsaved editor draft; saving and deploying stay
your decision. The **Image updates** panel distinguishes a **new image for the
current tag** from a **new version**. **Update project** applies current-tag image
updates after confirmation; it updates the whole project and can interrupt services.
Need a quick restart? Open a managed project and choose **More actions → Restart
project**. Reef asks before interrupting its existing containers. Use **Apply
update** when you want new images or Compose changes. To restart just one running
Compose container, use its **Restart** button in Containers, review its identity
and confirm in the container panel.

**Browse tags** searches Docker Hub, LinuxServer (`lscr.io`) and compatible
Registry V2 repositories,
including references with an implicit `latest`, and prepares a chosen tag as an
unsaved draft. Private repositories use the Docker login available on their host.
Saving and deploying remain separate. [Registry access](docs/CONFIGURATION.md#registry-tag-browsing)

[Project workflow and recovery](docs/USER_GUIDE.md#working-with-existing-projects) · [Paths and configuration](docs/CONFIGURATION.md)

## 🌍 One Reef, several hosts

Connect remote Docker hosts through agents with outbound HTTPS connections.
Select a host and use its projects, logs, consoles, images, volumes, networks,
builds and statistics. Features depend on the agent’s negotiated capabilities;
an older agent shows an upgrade message when needed.

Prepared agents can be updated from **Manage hosts** to the same stable version
as central Reef, preserving their identity and configuration. Open **Manage hosts →
Diagnostics** for connection freshness, negotiated features and recent observations
with troubleshooting steps — without running a probe on the agent.

[Set up or upgrade an agent](docs/AGENT_SETUP.md) · [Agent diagnostics](docs/AGENT_DIAGNOSTICS.md)

## 📬 Keep track without keeping a tab open

**History** records action metadata even with webhooks disabled. Starts and
results are grouped by operation, with up to **2,000 events or 30 days** retained.
It’s a best-effort journal; storage failures or queue overflow are reported.

**Schedules** takes the night shift: daily/weekly checks, volume backups and
reviewed cleanup policies, with explicit timezones and visible results. Missed
slots are skipped; uncertain operations wait for your review.

**Alerts** watches hosts in the background once enabled. Configure disconnect,
health and restart thresholds, then follow incidents and collection coverage.
Opening and recovery notifications use the existing webhook destination.

**Webhooks** sends action results to Discord or a generic JSON endpoint. Configure
it once, send a test and check delivery status from Reef. These events contain
selected metadata, without terminal contents, application logs or credentials.

[Scheduled operations](docs/SCHEDULES.md) · [Monitoring alerts](docs/MONITORING.md) · [Action history](docs/ACTION_HISTORY.md) · [Webhook setup and payloads](docs/WEBHOOKS.md)

## ⚓ A few things to know

- Docker access gives Reef substantial authority over the selected host. Keep
  the UI on a trusted network or behind an authenticated HTTPS reverse proxy.
- Give each person their own account: **Viewer** for read-only access or **Admin**
  for changes, limited to assigned hosts. Viewers can read Compose files and logs,
  which may contain secrets. [Accounts and recovery](docs/USERS.md).
- Cleanup previews name their targets, but deleting a volume still deletes data.
  Use [volume backups](docs/VOLUME_BACKUPS.md) for compatible local volumes; keep an independent copy off the host.
- Logs and consoles can show application secrets. Review them before sharing.
- Compose updates can interrupt services. Reef does not automatically roll back
  or replay interrupted operations.

**Keeping Reef itself current.** Renovate runs on a weekly GitLab schedule and
proposes updates to base/tool images and pinned GitHub actions. Maintainers review
its merge requests before merging.
[Setup and coverage](docs/DEPENDENCY_MAINTENANCE.md).

**Ready for the 1.0 milestone.** The maintainer accepted the qualification
coverage and limits, and authorized preparing **1.0.0** on December 2.
[Read the results](docs/V1_QUALIFICATION.md), [compatibility promise](docs/V1_READINESS.md#what-1x-compatibility-means)
and [upgrade notes](docs/V1_UPGRADE.md). Publication and deployed-health checks
remain pending in [#52](https://gitlab.renaudbaivier.com/reef/reef/-/issues/52).
Use the published **0.32.1** images until the 1.0 publication checks succeed.

## 📚 Pick your next stop

| Looking for… | Start here |
| --- | --- |
| Local startup, LAN access and Docker contexts | [Local setup](docs/LOCAL_SETUP.md) |
| Everyday actions, limits and recovery | [Usage guide](docs/USER_GUIDE.md) |
| Config fields, mounts and manual installation | [Configuration](docs/CONFIGURATION.md) |
| Public images and installation without cloning | [Container images](docs/CONTAINER_IMAGES.md) |
| Server installation and versioned CI delivery | [Deployment](docs/DEPLOYMENT.md) |
| User accounts, host permissions and access recovery | [Accounts](docs/USERS.md) |
| Timed checks, backups and cleanup policies | [Schedules](docs/SCHEDULES.md) |
| Volume archives, retention and restoration | [Volume backups](docs/VOLUME_BACKUPS.md) |
| Remote hosts and agent upgrades | [Agent setup](docs/AGENT_SETUP.md) |
| Architecture of remote operations | [Multi-host agents](docs/MULTI_HOST_AGENTS.md) |
| Dependency updates and bot setup | [Dependency maintenance](docs/DEPENDENCY_MAINTENANCE.md) |
| Development checks and versioning | [Development](docs/DEVELOPMENT.md) |
| Public GitHub workflow audits and reports | [Plumber audit](docs/GITHUB_CI.md) |
| Changes and upcoming work | [Changelog](CHANGELOG.md) · [Roadmap](docs/ROADMAP.md) |

Made by **ReefLabs** · Public mirror: [ReefHQ/reef](https://github.com/ReefHQ/reef).
Licensed under [GPL-3.0-only](LICENSE). Bundled xterm.js components retain their
MIT licenses in `web/vendor/`.


