# Moving to Reef 1.0 🌊

[← Back to Reef](../README.md) · [Qualification](V1_QUALIFICATION.md)

**1.0.0 was published December 2, 2026.** Release pipelines, anonymous GHCR
central/agent amd64/arm64 metadata and deployed central health were verified.
The maintainer confirmed sign-in, preserved projects and an agent connection.
[Publication evidence](V1_QUALIFICATION.md#10-publication-and-deployment--december-2).

## What changes

1.0 formalizes the existing core and its [1.x compatibility promise](V1_READINESS.md#what-1x-compatibility-means).
Compared with qualified 0.32.1, this release changes version metadata and
documentation only. It adds no account migration, configuration rename, agent
capability or new application behavior. Newly built images may differ; their
version, original source revision and platform manifests must still be verified.

## Upgrade without losing your place

1. Let active operations and shells finish. Record the installed central and
   agent versions and keep their current image references.
2. Back up the private installation configuration and state, project files and
   agent identities using the private backup checklist below. Keep copies
   private. Volume archives alone do not back up Reef's accounts or agent state.
3. After publication is verified, update central using the procedure for your
   installation: [public Compose](CONTAINER_IMAGES.md#upgrade-this-installation),
   [CI deployment](DEPLOYMENT.md), or [source launcher](LOCAL_SETUP.md).
   Keep the same mounts and state directories; do not initialize a new installation.
4. Check health version/revision, sign-in, project registration and agent
   reconnection. Then update agents to the matching release using their existing
   registry and [agent update procedure](AGENT_SETUP.md). Preserve their identity
   volumes; re-enrollment is not required for this version-only release.
5. Check Local and a remote host: inventory, logs, a disposable console session,
   build history/cache and backup records. Check that updates did not replay work.

Existing accounts keep their usernames and passwords. The password file contains
only the bootstrap password; it does not reveal a password changed in the UI.
For installations older than 0.17, read the [account upgrade notes](USERS.md#upgrade-an-existing-installation).

## Private backup checklist

- Save the installation's private configuration, environment and secret files,
  central state directory and any separately configured archive directory. Record
  absolute host mounts and the Compose project identity without publishing them.
- Save each agent's private identity volume, managed configuration/state and any
  separate archive directory. An identity copied to two running agents is not a
  supported recovery arrangement; start only the intended replacement.
- Preserve managed Compose files and application data with their own backup
  procedure. Stop Reef and the relevant agent before making a cold state copy;
  allow active operations to finish first. Preserve numeric ownership and modes.
- Store backups privately and verify that they can be read. An older copied
  session registry can restore revoked sessions; invalidate restored browser
  sessions as part of deliberate recovery rather than trusting old cookies.
  Test restoration in a separate disposable installation before relying on it.

## Recovery and supported limits

The qualification record includes successful same-version recovery and a
0.32.0 → 0.32.1 cold-copy upgrade. This is not a new executed 0.32.1 → 1.0.0
upgrade result. The subsequent 1.0 deployment checks confirmed central health,
sign-in, projects and an agent reconnect; the exact previous production version
was not collected. Do not downgrade
migrated private state automatically; use a verified compatible image and its
matching private backup if recovery is needed.

The [qualification record](V1_QUALIFICATION.md#defects-and-limitations) retains
accepted limits: AMD64 test execution under emulation, no exhaustive device or
screen-reader certification, and the unexplained initial Ego cache-read error.
Retrying a read is not proof of a fix. Volume backups do not establish database
consistency or preserve every NAS ACL; follow the application's own backup process.

## Release closeout

The release is merged and publication checks are recorded in the qualification
record. Keep this checklist for future releases:

- GitLab MR, protected-master/tag and release checks succeed.
- Public mirror carries the expected original source revision; GitHub publication
  succeeds and central/agent 1.0.0 images are anonymously available for both
  advertised architectures. Record their new digests separately from 0.32.1.
- Deployed central health reports 1.0.0 and the release source revision; verify
  account/project retention and a compatible agent's reconnection and smoke checks.
- Update the README's published-version status, complete the qualification record,
  then move #52 to Done and close it explicitly.
