# NetMerge Windows

<img src="docs/icon.png" alt="NetMerge logo" width="96">

Windows x64 distribution based on [net-merge v0.3.7](https://github.com/net-merge/net-merge/tree/v0.3.7).
The upstream MIT license and third-party notices are included.

## Use on Windows

Start `net-merge-tray.exe` and approve the Windows admin prompt. Use the notification area icon to open the menu.
The menu shows link traffic, per-adapter caps, language settings and distribution controls.

Windows tray mode selects routes automatically and continues with a single working adapter. Older saved mode choices are ignored. New TCP connections and UDP associations share healthy adapters in proportion to measured capacity and load, including sequential connections to the same proxy endpoint. A pending TCP handshake gets a second path after 400 ms when available. The first successful connection carries application data. An alternative that succeeds after a connection error is remembered temporarily for that host and port.

With ZeroOmega using v2rayN at 127.0.0.1:10808, the local proxy handles browser requests. NetMerge can select the physical adapter for new outbound TCP connections to the remote proxy server. It cannot identify individual sites inside an encrypted multiplexed connection or move an established TCP session between public IP addresses.

### TCP destination failover

When a new TCP connection times out, is refused, or reports a retryable network error, NetMerge
tries the other available adapters if the request is still active. After a successful retry, it
prefers that adapter for the same host and port for 30 seconds (up to two minutes after a recently repeated failure). An unreachable, disconnected, or
reconfigured adapter can be replaced sooner. Windows tray mode shows a short non-activating notice
when another adapter is confirmed to work. Notices are rate-limited.

This applies to new TCP connections. UDP and HTTP/3 use different reachability semantics. A TCP
connection that succeeds but later returns an HTTP or TLS error is outside TCP connect failover.

## Publish v1.3.2

Extract the source ZIP and run `bash install-release.sh` in Git Bash with GitHub CLI installed.
It targets `0fariid0/netmerge` and defaults to `$HOME/github-projects/netmerge` for the local checkout.
Set `REPO` to override the local checkout path. The script pushes the branch and tag, then waits for GitHub Actions
to build and publish the Windows x64 installer and portable ZIP.

For local packaging, install Go 1.27 and Inno Setup 6 and run `scripts/build.ps1 -Version 1.3.2` with PowerShell.
