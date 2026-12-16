# Changelog

What changed in each release. Each version's section becomes its GitHub release notes, so add the
entry here before pushing a version tag.

## [Unreleased]

## [1.3.2] - 2026-12-17

- Keep sharing new proxy connections after a slow TCP handshake. Destination failover pins require an observed connection error.
- Account for active upload demand before upload-capacity estimates exist.

## [1.3.1] - 2026-12-17

- Scan adapters every second and close TCP and UDP sockets on a removed link. Check Internet reachability more frequently.
- Share new connections across healthy links using capacity and current load, including repeated short connections to the same endpoint.

## [1.3.0] - 2026-12-17

- One automatic Windows tray policy balances capacity and load and keeps routing with a single adapter.
- New TCP connections start a second adapter after a 400 ms delay when the preferred path is slow. The first successful handshake wins.

## [1.2.5] - 2026-11-25

- Give Game mode a separate bulk route whenever a link outside the game session has spare capacity.
- Keep Round robin in sequence when links become unavailable and during connection retries.
- Give Fast download its own download-capacity learning at startup and preserve Smart's mixed download/upload balancing.

## [1.2.4] - 2026-11-25

- Avoid locking download mode to the first measured link and avoid treating short or slow transfers as sustained capacity changes.
- Improve Game mode scoring and recover faster when the old path is clearly worse.
- Re-evaluate TCP failover paths sooner after transient errors.

## [1.2.3] - 2026-11-24

- Refresh existing desktop shortcuts on upgrade and point Windows shortcuts at a versioned icon file.

## [1.2.2] - 2026-11-24

- Retry installation of the pinned Windows resource compiler and fall back to the upstream source on Go proxy errors.

## [1.2.1] - 2026-11-24

- Use the new NetMerge logo for the tray, Windows executables, setup, uninstall and shortcuts.
- Updated the documentation and packaged desktop icons to match.

## [1.2.0] - 2026-11-24

- Retry new TCP connections independently by destination and pin successful fallback paths temporarily.
- Show a short Windows popup when a different adapter is confirmed to work for a destination.

## [1.1.0] - 2026-11-21

- Added Fast download mode for internet links with very different download speeds.
- Persisted the selected tray distribution mode and displayed it beside the distribution menu label.

## [1.0.0] - 2026-11-20

- Removed the tray's standalone load tests and match reports.
- Smart routing now learns directional throughput and considers remaining capacity and speed caps.
- Reduced per-flow scheduling work and track long-lived UDP traffic when balancing.
- Retained game routing and the existing Windows tray layout.

## [0.9.0] - 2026-11-20

- Directional, load-aware game caps recover progressively after stable probe samples.
- Game routing measures the actual UDP destination where comparable ICMP samples exist and shows the probe source in the tray.
- New flows wait for repeated improvements before switching the preferred link. Existing flows stay pinned.
- Added per-adapter under-load testing and before/after match recordings.
- Shortened native tray rows and separated Persian titles from speed units and detailed diagnostics.

## [0.8.0] - 2026-11-20

- Added Game mode for low-latency UDP routing and automatic headroom for downloads sharing a game link.
- Added adapter RTT, jitter, and probe failure information to the tray.
- Smart distribution now also considers observed link utilization. Removed the unused single-connection option.

## [0.7.0] - 2026-11-20

- Restored the standard Windows tray menu and removed the separate dashboard.
- Added Persian and English switching directly from the tray menu.
- Removed retired dashboard files when upgrading a checkout.

## [0.6.0] - 2026-11-20

- Replaced the Windows dashboard backend with a native Windows Forms window. Launch failures now show an error instead of silently closing.
- Added a compact dark tray panel and a dark dashboard with Persian and English interface options.
- Exposed Smart and Round robin controls, with a relay requirement shown for single-flow bonding.
- Kept manual Windows release builds available for existing tags.

## [0.5.0] - 2026-11-19

- Added the native Windows dashboard with live link speeds, adapter status, and merge controls.
- The installer and portable build open the dashboard on launch. The tray also has an Open dashboard shortcut.
- Releases and update checks now use `0fariid0/netmerge`.
- Added a Git Bash publisher for the Windows installer and portable ZIP.

## [0.4.0] - 2026-11-19

- Added round-robin distribution for new TCP and UDP flows, alongside the original weighted scheduler.
- Reject a non-positive adapter rescan interval before starting the ticker.
- Publish Windows x64 installer and portable ZIP only.

## [0.3.7] - 2026-11-09

### Fixed
- **`net-merge limit` on Windows no longer fails now and then with "Access is denied".** The running
  instance could not save the new cap while the command was reading the saved caps to see it applied.

## [0.3.6] - 2026-10-28

### Added
- **Speed limits per connection** from the tray menu: click a connection and pick 1, 2, 5, 10, 20, 50 or
  100 Mbit/s (or *Unlimited*). The cap covers that connection's downloads and uploads across all of its
  flows and takes effect immediately; the choice is saved and applied again after a restart (on macOS
  it is kept under `/Library/Application Support`, so it survives a reboot too). From a
  terminal, `net-merge limit <adapter> <Mbit/s>` sets any other speed, and `net-merge limit` lists the
  saved caps. Only traffic net-merge relays is capped, so an app bound directly to an adapter is not
  affected.

### Changed
- **net-merge has a new home: [github.com/net-merge/net-merge](https://github.com/net-merge/net-merge).**
  Old links, the install commands and Homebrew keep working. New Homebrew installs use
  `brew install net-merge/tap/net-merge`. If your Linux update fails with "404 Not Found" for
  `rohit267.github.io`, see *Troubleshooting* in the README.

### Fixed
- **A fast link no longer gets skipped because it holds many idle connections** (chat apps and browsers
  keep some open). New connections now go by how busy each link really is. Speed estimates are smoothed,
  so one burst doesn't flip which link is preferred, and they start over when an adapter gets a new
  address. Thanks to @vwidmer (#48).
- **The built-in SOCKS5 proxy checks a request before it reads it.** A request with a non-zero reserved
  byte is now dropped, and a command other than CONNECT gets its "not supported" answer straight away.
  Thanks to @b0r1ssh (#61).

## [0.3.5] - 2026-10-24

### Changed
- **The Linux repositories have a new address: `pkg.net-merge.org`.** This update moves your apt, dnf,
  zypper, apk or pacman setup to it by itself, so there is nothing to do. New installs use it from the
  start. net-merge also has a website now: [net-merge.org](https://net-merge.org).

## [0.3.4] - 2026-10-23

### Added
- **The tray menu shows the version** you are running (like `v0.3.3`), on the line above *Quit*, so a
  bug report has it without opening a terminal. It also asks GitHub for the newest release, at start and
  then every 6 hours, and turns into *Update to v0.3.4* when there is one; click it to open the release
  page.

### Fixed
- **net-merge no longer fails to turn on when another app already uses its address** (#43). The
  adapter used to always take `198.18.0.1`, which VPN and proxy apps such as Clash, sing-box and v2rayN
  often use as well. It now picks a free range at start.
- **Turning on is more reliable on Windows.** net-merge now waits for its adapter to appear before giving
  it an address, and tries again if the first attempt fails.
- **Errors in the tray now show the reason.** The menu has room for only the start of an error, and that
  used to be taken up by the command that failed, so the reason never showed (#43).

## [0.3.3] - 2026-10-20

### Added
- **Start at sign-in from the tray menu** on Windows, macOS and Linux (#28): tick *Start at sign-in*. It
  does what `net-merge autostart on` does, without a terminal. On a Mac it needs `sudo net-merge install` once,
  as before.

### Fixed
- **Windows: fewer antivirus false positives.** `net-merge.exe` and `net-merge-tray.exe` now carry a
  name, version, icon and manifest. Bare unsigned Go programs are what antivirus machine-learning models
  flag (Microsoft Defender's `Trojan:Win32/Wacatac.B!ml` on VirusTotal).

## [0.3.2] - 2026-10-19

### Fixed
- **Windows: no more PowerShell window flashing when a new adapter connects** (#10). The adapter capability
  check now hides its PowerShell window, the way the other helper commands in `internal/tun` already did.

## [0.3.1] - 2026-10-19

### Added
- **One-line install.** `curl -fsSL https://raw.githubusercontent.com/rohit267/net-merge/main/install.sh | sh` on
  macOS and Linux (it uses Homebrew, apt, dnf, zypper, apk or pacman when it can, the release tarball
  otherwise, and starts the tray), and `irm https://raw.githubusercontent.com/rohit267/net-merge/main/install.ps1 | iex`
  in PowerShell on Windows.
- Releases also carry the downloads under names without the version (`net-merge-setup.exe`,
  `net-merge-macos-universal.tar.gz`, `net-merge-linux-$(uname -m).tar.gz`), so
  `releases/latest/download/...` links always give the newest one.
- **One-line uninstall** on macOS and Linux: `curl -fsSL https://raw.githubusercontent.com/rohit267/net-merge/main/install.sh | sh -s -- uninstall`
  stops net-merge and removes it the way it was installed, with its repository and key. The README has the
  Windows line and every manual way.

### Fixed
- **macOS: the wired Ethernet disappeared when an Android phone was connected through TetherKit** (#20).
  When the phone became the primary connection, macOS could not add its own route for the Ethernet next
  to net-merge's, and net-merge then removed its route, leaving the Ethernet with none until the cable was
  plugged in again. net-merge now leaves that route to macOS.
- **Windows: turning on merging could stop all internet, with every adapter showing "no internet"**
  (#10). On an adapter with *weak host send* or *forwarding* turned on, which Mobile Hotspot, Internet
  Connection Sharing, Hyper-V and some VPNs do, Windows ignores the adapter a connection is pinned to, so
  net-merge's own connections went back into its virtual adapter. While merging, net-merge now turns those
  two settings off on the adapters it uses and puts them back afterwards (sharing that connection pauses
  meanwhile). It also re-applies its virtual adapter's address when Windows drops it right after start.
- `sudo net-merge install` refused on Macs where `/usr/local/bin` is writable by your user (Intel Macs
  with Homebrew). It now puts its root-owned copy in `/opt/net-merge/bin` there, and links `net-merge` into
  `/usr/local/bin`.

## [0.3.0] - 2026-10-17

### Added
- **net-merge as a normal package on every Linux distribution.** Releases now include a `.deb`, `.rpm`,
  `.apk` (Alpine) and Arch package for every CPU: x86-64, ARM64, ARMv7, ARMv6 (Raspberry Pi), x86 32-bit,
  RISC-V, PowerPC (ppc64le), s390x and LoongArch, plus a tarball for each. They are also published as signed
  repositories on GitHub Pages, so `sudo apt install net-merge`, `sudo dnf install net-merge`,
  `sudo zypper install net-merge`, `sudo apk add net-merge` and `sudo pacman -S net-merge` work after a
  one-time setup. The packages give net-merge its network rights themselves, and add an app-menu entry,
  icons and AppStream information.
- **Pauses by itself when only one connection works, and resumes when two do.** With fewer than two
  connections that reach the internet there is nothing to merge, so the tray pauses merging ("Paused: one
  connection") and starts it again when a second connection works. Pausing or starting by hand always wins,
  and it waits for things to settle first: 10 seconds with nothing moving (2 minutes if a download or
  upload is still going) before pausing, 3 seconds before resuming, and at least 30 seconds between
  automatic switches.
  Untick *Pause when there is only one connection* in the tray menu, or run `net-merge tray -auto-pause=false`.

### Changed
- On macOS, pausing and resuming no longer removes and recreates the virtual adapter, so it no longer
  drops a TetherKit (Android) link. Starting and quitting still do.
- New connections no longer wait while the once-a-second adapter speed reading runs (thanks @b0r1ssh).

## [0.2.0] - 2026-10-16

### Added
- **Downloads for macOS and Linux.** Each release now also has `net-merge-X.Y.Z-macos-universal.tar.gz`
  (Apple Silicon and Intel) and `net-merge-X.Y.Z-linux-x86_64.tar.gz` / `-linux-aarch64.tar.gz`. The steps
  to run them are in the README.
- **macOS support** (Apple Silicon and Intel). System-wide mode, the menu-bar tray, the SOCKS5 proxy, live
  per-adapter speeds and start at login (a LaunchAgent) all work. The TUN is a utun, flows are pinned with
  `IP_BOUND_IF` plus a scoped default route per adapter, and adapters come from the routing table. iPhone
  hotspot over USB works as is; Android USB tethering needs the TetherKit app. `sudo net-merge install`
  sets up a passwordless rule for `net-merge tray`.
- **Linux support**, including NixOS. System-wide mode, the tray icon (any desktop with
  StatusNotifierItem support: KDE, GNOME with the AppIndicator extension, XFCE, Cinnamon, ...), the
  SOCKS5 proxy, live per-adapter speeds and autostart (XDG autostart entry) all work. The TUN and
  its routes are set up over netlink, flows are pinned with `SO_BINDTOIFINDEX`, and adapters are
  detected from sysfs and the routing tables. Needs root or `CAP_NET_ADMIN` (`setcap`).
- **Nix flake** with a package and a NixOS module: `programs.net-merge.enable` installs a capability
  wrapper so the tray runs without root, and `programs.net-merge.autostart` starts it in every
  graphical session.

### Changed
- Clicking the tray icon no longer turns merging on or off (it was easy to hit by accident). Open the
  menu (right-click) and choose *Pause merging* / *Start merging*.
- The source is split into packages: `cmd/net-merge` (the command) and `internal/...` (engine, nics,
  tun, tray, platform, state, icon, logx). Build with `go build ./cmd/net-merge`.

## [0.1.1] - 2026-10-14

### Added
- **Speeds on hover.** Hovering the tray icon shows each adapter's download/upload speed and a Total
  line. The numbers come from Windows' own adapter counters, so every app counts, including apps that
  bypass net-merge (qBittorrent binds to adapters directly), and they show while paused too.
- **Real speeds in the menu.** The right-click menu shows each adapter's speed, how many connections
  net-merge put on it, and whether it has IPv6.
- `net-merge status` shows each adapter's total traffic ("link") next to the part net-merge relayed.
- `-mtu` flag to change the virtual adapter's MTU (default 9000).
- `-pprof` flag to serve Go's profiler on a localhost address, for diagnosing CPU use.
- README: screenshots, features and how to use.

### Changed
- **About 3x less CPU.** The virtual adapter now runs at MTU 9000 instead of 1500, so about 5x fewer
  packets go through the userland network stack. Measured on the same machine and links: 0.54 → 0.18
  CPU cores per 100 Mbit/s.
- Tray wording: **Merging** / **Paused**, and *Pause merging* / *Start merging* in the menu (was ON/OFF
  and *Turn on* / *Turn off*).
- Idle UDP sessions end after 30 seconds instead of 60, which means fewer sockets and less memory with
  torrent clients.
- Quieter log: torrent traffic no longer writes a warning for every dropped packet.

### Fixed
- **Tray icon missing after sign-in.** With "start at sign-in" on, the tray could start before the
  taskbar existed and stay invisible and inactive. It now waits for the taskbar, and the sign-in task
  retries if the tray fails to start. If you enabled autostart in 0.1.0, install 0.1.1 with the option
  ticked to update it.
- UDP datagrams larger than 1500 bytes going through the virtual adapter were silently dropped.
- Tooltip cut off after "Ethernet 4 ↓": Windows 11 shows only 64 characters of a tray tooltip, so the
  text now fits that limit.
- A garbled "…" appeared when long tooltip text was shortened.
- Errors from the tray library were not written to the log in the windowless build.

## [0.1.0] - 2026-10-13

First release.

### Added
- System-wide per-connection balancing: every new TCP and UDP connection, IPv4 and IPv6, is pinned to
  one adapter, so parallel connections use Wi-Fi, Ethernet and phone/USB tethers at the same time.
- Tray app: left-click turns it on or off, right-click shows per-adapter speeds, optional start at
  sign-in without a UAC prompt.
- Automatic adapter detection: real hardware with a default gateway is used, while VPN and virtual adapters
  (Tailscale, WireGuard, Hyper-V, WSL) are skipped; `net-merge list` shows why.
- Per-adapter internet checks: a link without internet gets no connections until it recovers.
- Connections are spread by each adapter's measured speed, separately for IPv4 and IPv6.
- IPv6 policy (`-ipv6 auto|on|off`): when only some adapters have IPv6, apps are steered to IPv4 so
  every adapter stays in use.
- Crash-safe: the virtual adapter and its routes disappear with the process.
- Command line: `on`, `off`, `quit`, `status`, `list`, `autostart`, `cleanup`, plus a SOCKS5 mode
  that needs no admin.
- Installer and portable zip.
