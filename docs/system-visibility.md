# System-wide visibility architecture

**Status:** Architecture foundation. The privileged Collector is not implemented yet.

## Goal

ProcMosaic must not silently present a partial process or TCP/UDP socket inventory as if it were complete. The target architecture separates the ordinary CLI from a local, read-only Collector that is explicitly installed with administrative authorization.

The design target is the broadest visibility the operating system safely exposes to an authorized local service. It is not a promise to bypass protected-process, kernel, namespace, or other security boundaries.

## Components

1. **CLI** — runs in the interactive user's session; routine commands do not require an elevated terminal.
2. **Collector service** — runs locally with the privileges required for system-wide inventory.
3. **Platform providers** — use native operating-system APIs rather than assuming every OS exposes identical data through one library.
4. **Coverage reporting** — describes what was discovered, returned, partially inspected, or blocked, including the reason.
5. **Local IPC** — exposes read-only queries only, authenticates local clients, and never listens on a network interface.

## Windows collection strategy

- Host the Collector through the Windows Service Control Manager.
- Enumerate processes using documented Windows APIs and collect PID, PPID, image path, owner, and start time where available.
- Enumerate TCP and UDP ownership tables with Windows IP Helper owner-PID table variants, then correlate socket owners with the process inventory.
- Protect the named pipe with a restrictive DACL. Expose only the required read-only inventory operations to the intended local users.
- Use additional privileges only when required. Do not inject into processes or attempt to defeat Protected Process Light (PPL), critical-process, or kernel protections.

## Linux collection strategy

- Host the Collector as a systemd system service, installed with explicit root authorization.
- Enumerate process metadata through procfs and inspect file descriptors to map socket inodes to process IDs.
- Enumerate IPv4/IPv6 TCP and UDP sockets through Linux socket diagnostics (NETLINK_SOCK_DIAG), with procfs as a documented fallback where appropriate.
- Treat network namespaces as a separate coverage dimension. A process in another network namespace must not be silently treated as part of the current namespace.
- Use a local Unix-domain socket, verify peer credentials, and restrict access through filesystem permissions and the configured local ProcMosaic group.

## Local protocol

The IPC protocol is versioned and request/response based. Initial operations:

- \`status\` — Collector version, platform, privilege mode, and collection coverage.
- \`processes.list\` — process inventory.
- \`process.inspect\` — details for one PID.
- \`connections.list\` — TCP/UDP sockets and process attribution.

The protocol has no operation for terminating, suspending, injecting into, or modifying another process.

## Coverage model

Every collection result should include counts and restrictions, not just a data array:

- **discovered** — records found by the platform source.
- **returned** — records returned to the CLI.
- **partial** — records returned with one or more fields unavailable.
- **unavailable** — records or fields blocked by an explicit access failure.
- **restriction** — structured reason, affected resource (when identifiable), and source API.

Expected reason codes:

- \`permission_denied\`
- \`protected_resource\`
- \`namespace_not_visible\`
- \`unsupported_by_platform\`
- \`process_exited_during_scan\`
- \`ownership_not_reported_by_kernel\`
- \`transient_collection_error\`

A process with an unreadable name must remain in the inventory. A socket without an owning PID must remain in the result with an explicit attribution state; ProcMosaic must never guess an owner.

## Security requirements

- Installation is explicit and may require administrator/root authorization.
- The Collector is read-only and local-only.
- IPC clients are authenticated and access is restricted through Windows pipe ACLs or Linux peer credentials and filesystem permissions.
- Requests are limited to known inventory operations with bounded input sizes.
- No remote listener, arbitrary command execution, process injection, or security-control bypass.
- Run the service with the least privileges that still meet the documented collection goal.

## Delivery stages

1. **Protocol and coverage contract** — shared request/response types and reason codes. (Current foundation.)
2. **Linux Collector** — systemd service, procfs process inventory, socket inode correlation, and coverage output.
3. **Windows Collector** — Windows Service, process inventory, owner-PID TCP/UDP tables, and coverage output.
4. **CLI integration** — automatic local Collector use with direct mode as a transparent fallback; routine commands remain usable by a standard user.
5. **Namespace and edge-case coverage** — Linux network namespaces, Windows protected-resource reporting, race conditions, and comparison tests.

## Acceptance criteria

- A standard user can query the authorized local Collector without launching the CLI as root or Administrator.
- The Collector returns system-wide process and supported TCP/UDP socket records available to its configured service identity.
- Socket-to-process correlation is explicit; unknown ownership is represented, not guessed.
- Every partial or blocked collection is visible in coverage output with a reason.
- Windows and Linux tests compare direct-user collection with Collector collection.
- Documentation never promises access to resources the operating system intentionally protects.
