<p align="center">
  <img src="assets/icons/icon.png" width="96" alt="pbr icon" />
</p>

<h1 align="center">pbr</h1>

<p align="center">
  Windows command-line tool that routes traffic through SOCKS5 or HTTP proxies,<br>
  or sends it direct or blocks it by YAML rules.<br>
  <sub>Independent project built on <a href="https://github.com/InterceptSuite/ProxyBridge">ProxyBridge</a> 4.4.0 — not affiliated with InterceptSuite</sub>
</p>

<p align="center">
  <a href="https://github.com/zxcursedzxc0721/pbr/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/zxcursedzxc0721/pbr/build.yml?branch=main&style=for-the-badge&label=build" alt="Build"></a>
  <a href="https://github.com/zxcursedzxc0721/pbr/releases/latest"><img src="https://img.shields.io/github/v/release/zxcursedzxc0721/pbr?style=for-the-badge&label=release" alt="Release"></a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/github/license/zxcursedzxc0721/pbr?style=for-the-badge&label=license&color=blue" alt="License">
</p>

<p align="center">
  <a href="https://github.com/zxcursedzxc0721/pbr/releases/latest"><b>Download pbr</b></a>
</p>

<p align="center">
  English | <a href="README.ru.md">Русский</a>
</p>

`pbr` is a small command-line wrapper around the **ProxyBridge 4.4.0** engine for
Windows. One `pbr.exe` and one YAML file: it redirects Windows traffic through your
SOCKS5 or HTTP proxies, or lets it go direct or blocks it according to rules,
without a GUI, a Windows service, or an installer.

`pbr` is an independent project. It is **not** an official InterceptSuite product
and is not affiliated with or endorsed by InterceptSuite. It embeds and loads the
unmodified MIT-licensed `ProxyBridgeCore.dll` (v4.4.0) and uses WinDivert (LGPLv3).
See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

> **New to the configuration?** A detailed, beginner-oriented guide (in Russian)
> that explains every parameter, with ready-made templates and troubleshooting, is
> in [CONFIG.md](CONFIG.md). A commented example is in
> [config.example.yaml](config.example.yaml).

## Features

- **One executable + one YAML file** — start with `pbr.exe -c pbr.yaml` or just
  `pbr.exe` when `pbr.yaml` is next to the executable or in the current directory.
- **Proxies:** SOCKS5 (`socks5://`, `socks5h://` for remote DNS) and HTTP CONNECT
  (`http://`), with optional username/password in the URL.
- **Ordered rules:** match by process (executable name, `*` wildcard, or full path),
  domains, IPs/CIDR/patterns, ports/ranges, and protocol (TCP/UDP); action `proxy`,
  `direct`, or `block`.
- **Engine policies:** default action, DNS (port 53) direct or via SOCKS5, UDP via
  SOCKS5/direct/block, IPv6 via proxy/direct/block, LAN and localhost direct, and
  fail-closed behavior when the proxy is unavailable.
- **Safe configuration check without interception:** `pbr.exe check` validates the
  YAML, prints the compiled engine rules in evaluation order, and probes every
  proxy (SOCKS5 CONNECT and authentication, UDP ASSOCIATE, HTTP CONNECT). No
  administrator rights are required.
- **Clear English logs:** every connection record shows the process, PID, protocol,
  destination, and route; consecutive identical records fold; engine warnings are
  translated to plain English; JSON Lines output is available for machine parsing.
- **Clean shutdown** with Ctrl+C, a single instance per machine, and no hot reload.

## Requirements

- Windows 10 or 11 x64.
- `run`: administrator rights (WinDivert intercepts traffic at the kernel level).
- `check`: no administrator rights.
- Building from source: Go 1.26 or newer. The build cross-compiles for
  `windows/amd64` and does not need CGO.

## Build

`dist\pbr.exe` is a build artifact: it is ignored by git and is not shipped in the
repository. Build it after cloning from the project root:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

The script sets `GOOS=windows`, `GOARCH=amd64`, and `CGO_ENABLED=0`, then runs
`go test ./...`, `go vet -unsafeptr=false ./...`, and
`go build -trimpath -ldflags '-s -w'` to produce `dist\pbr.exe`. It prints the
resulting version and file size. Pass `-SkipTests` to skip tests and vet.

Manual build (from the project root):

```powershell
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go test ./...
go vet -unsafeptr=false ./...
go build -trimpath -ldflags '-s -w' -o dist\pbr.exe .
```

## Quick start

1. Make sure your proxy is running. The example configuration expects a local
   SOCKS5 proxy at `127.0.0.1:1080`.
2. Copy `config.example.yaml` to `pbr.yaml` and edit it for your setup.
3. Validate the configuration and probe the proxy **without interception**
   (no administrator rights needed):

   ```powershell
   .\dist\pbr.exe check -c pbr.yaml
   ```

   Exit code `0` means everything is ready; `3` means a proxy failed the check
   (details are printed); `1` means an argument or configuration error.
4. Open a terminal **as administrator** (Win+X, then Terminal (Admin)) and run:

   ```powershell
   .\dist\pbr.exe run -c pbr.yaml
   ```

   Startup prints the compiled rules, then connection records such as:

   ```text
   [INFO] [2026-12-26 12:00:00] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
   ```
5. Stop with **Ctrl+C**. `pbr` waits for the engine to stop and releases WinDivert.

If the configuration file is named `pbr.yaml` and is located next to `pbr.exe` or
in the current directory, `-c` can be omitted: use `pbr.exe` or `pbr.exe check`.

> **Important:** do not run `pbr` together with the installed `ProxyBridgeSvc`
> service or the GUI ProxyBridge application. Two WinDivert interceptors interfere
> with each other. Stop the service first (as administrator:
> `sc stop ProxyBridgeSvc`) or disable its automatic start
> (`sc config ProxyBridgeSvc start= demand`).

## Commands and options

```text
pbr.exe [run] -c <file> [options]                 start traffic redirection (admin)
pbr.exe check -c <file> [--target host:port]     validate config and proxy availability
pbr.exe version                                  print version
pbr.exe help                                     print help
```

`run` is the default command. The configuration path can also be passed as a
positional argument (`pbr.exe pbr.yaml`, `pbr.exe check pbr.yaml`).

| Option | Command | Description |
|---|---|---|
| `-c`, `--config <file>` | run, check | YAML configuration. Default: `pbr.yaml` next to `pbr.exe`, then `pbr.yaml` in the current directory. |
| `--log-level <level>` | run | `debug`, `info`, `warning`, or `error` (case-insensitive). Overrides `log_level`. Use the full level name `warning`; abbreviations are rejected. |
| `--log-file <path>` | run | Also write logs to a file; overrides `log_file`. An empty value (`--log-file=`) forces console-only logging. |
| `--log-format <format>` | run | `text` (default) or `json` (one JSON object per line). |
| `--log-all-connections` | run | Log every connection instead of only the first one per process and destination (enables the engine's every-connection mode at INFO). Alias: `--log-connections`. |
| `--no-color` | run, check | Disable colors. Colors are also disabled by the `NO_COLOR` environment variable, when output is not a terminal, and for JSON. Accepted for `check`, whose output is always plain. |
| `--target <host:port>` | check | Target for the tunnel test. Default: `example.com:443`. |
| `-h`, `--help` | any | Print help and exit. |
| `--version` | any | Print the version and exit. |

Logging options (`--log-level`, `--log-file`, `--log-format`,
`--log-all-connections`) apply only to `run`; using them with `check` is an
argument error. `--target` applies only to `check` and is rejected for `run`.

`pbr.exe version` prints:

```text
pbr 1.0.0 (engine ProxyBridgeCore 4.4.0, embedded)
```

Exit codes:

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | Argument or configuration error. |
| 2 | Missing administrator rights, driver/engine error, startup failure, or `pbr` is already running. |
| 3 | `check` failed (a proxy is unreachable or does not support required UDP). |

`check` prints the compiled engine rules and probes every configured proxy. If
`proxies` is empty, it prints `Proxy check: no proxies configured, nothing to
check.` and `Check passed.` and exits with code 0.

## Configuration

The configuration is strict YAML: unknown fields are rejected, so typos and
removed fields fail validation instead of being silently ignored.

Top-level keys are `log_level`, `log_file`, `engine`, `proxies`, and `rules`.
`log_level` and `log_file` are **top-level keys**, not part of `engine`.

```yaml
log_level: info            # debug | info | warning | error (default: info)
log_file: ""               # empty = console only (default)

engine:
  default_action: proxy    # proxy (default) | direct | block
  proxy: main              # proxy used by proxy policies and rules without their own proxy
  dns: direct              # direct (default) | proxy
  udp: block               # proxy (default) | direct | block
  ipv6: proxy              # proxy (default) | direct | block
  allow_lan: true          # LAN and localhost direct (default: true)
  on_unavailable: block    # only block is supported

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 10s           # probe timeout for check: 1s-120s (default: 10s)

rules:                     # evaluated top to bottom; first match wins
  - name: "Telegram direct"
    enabled: true
    process: [Telegram.exe]
    action: direct
    protocols: [tcp, udp]
```

### Logging keys (top level)

- `log_level`: `debug`, `info`, `warning`, or `error`, case-insensitive. Default
  `info`; an empty value also means `info`. Use the full level name `warning`;
  abbreviations are rejected.
  - `debug`: everything, including raw engine lines with source `engine` and
    service messages that are hidden at other levels. At debug level, repeated
    connection events from the same process, PID, protocol, destination, and port
    are logged only once.
  - `info` (default): connections, warnings, errors, startup and shutdown.
  - `warning`: warnings and errors only.
  - `error`: errors only.
- `log_file`: path to a log file; empty (default) means console only. The file is
  appended to, parent directories are created, and records are written without
  colors in the selected format (`text` or `json`).
- `--log-level` and `--log-file` override these values for a `run`. An empty
  `--log-file` disables file logging even when `log_file` is set in the config.

### `engine`

| Field | Values | Default | Notes |
|---|---|---|---|
| `default_action` | `proxy`, `direct`, `block` | `proxy` | Action for traffic that matches no rule. |
| `proxy` | proxy name | — | Proxy for `default_action: proxy`, proxy policies, and rules that do not name their own proxy. Optional when there is only one proxy; with several proxies it must be set whenever a proxy is selected implicitly. |
| `dns` | `direct`, `proxy` | `direct` | DNS (port 53, TCP+UDP). `proxy` requires a SOCKS5 proxy and breaks domain rules (a warning is printed). |
| `udp` | `proxy`, `direct`, `block` | `proxy` | UDP policy for traffic not matched by rules. `proxy` requires a SOCKS5 proxy with UDP ASSOCIATE; HTTP proxies cannot carry UDP. |
| `ipv6` | `proxy`, `direct`, `block` | `proxy` | IPv6 policy for traffic not matched by earlier rules. |
| `allow_lan` | `true`, `false` | `true` | Adds a first rule sending LAN, loopback, link-local, CGNAT, and multicast addresses direct. |
| `on_unavailable` | `block` | `block` | When the proxy is unavailable, connections are not established. `direct` is rejected. |

### `proxies`

A map of proxy name to settings: `url` (required) and `timeout` (optional, `1s`
to `120s`, default `10s`, used only by `check`). At most 32 proxies; YAML order is
preserved.

| URL scheme | Transport | DNS resolution | Default port | UDP |
|---|---|---|---|---|
| `socks5://host:port` | SOCKS5 | resolved locally by `pbr` | 1080 | Yes, if the proxy supports UDP ASSOCIATE |
| `socks5h://host:port` | SOCKS5 | resolved by the proxy (remote DNS) | 1080 | Yes, if the proxy supports UDP ASSOCIATE |
| `http://host:port` | HTTP CONNECT | resolved by the proxy | 8080 | **No, TCP only** |

- Credentials go in the URL: `socks5h://user:pass@host:port`. Percent-encode
  special characters (`@` → `%40`, `:` → `%3A`, and so on). Credentials are masked
  in output and logs (`user:***@`).
- `https://` (HTTP proxy over TLS) is not supported by the engine; IPv6 literals
  as the proxy host are also rejected. Use an IPv4 address or a hostname.
- URLs must not contain a path, query, or fragment.
- `timeout` accepts a duration such as `30s` or `1m`, or a plain integer meaning
  seconds. It only affects `check`, not traffic redirection.

### `rules`

Each rule is an entry in the `rules` list. Fields:

| Field | Description |
|---|---|
| `name` | Optional label shown in `check` output and warnings. |
| `enabled` | `true` (default) or `false`. Disabled rules are skipped and not passed to the engine. |
| `process` | Executable name (`chrome.exe`), wildcard (`chrome*.exe`), or full path with wildcards (`C:\Games\*\game.exe`). Only `*` is a wildcard; `?` is literal and triggers a warning. Regular expressions are not supported. Omitted or `*` means all processes. |
| `domains` | `example.com`, `*.example.com` (the domain and its subdomains), or `*` patterns such as `*google*`. |
| `ips` | IP addresses, CIDR subnets, octet patterns (`192.168.*.*`), and IPv6 prefixes/addresses. |
| `ports` | A port (`443`), a range (`8000-9000`), or `*`. |
| `protocols` | `tcp`, `udp`, or `both` (default). |
| `action` | Required: `proxy`, `direct`, or `block`. |
| `proxy` | Proxy name for `action: proxy`; only valid with `action: proxy`. Defaults to `engine.proxy`, or the only configured proxy. |

- Within one value list, entries are combined with OR. Across fields they are
  combined with AND. `domains` and `ips` in the same rule are combined with **OR**
  (an address **or** a domain matches). An omitted filter means "any".
- Values in `process`, `ips`, `domains`, and `ports` must not contain commas or
  semicolons; use separate list items. `ports`, `ips`, and `domains` are trimmed.
- An HTTP proxy cannot carry UDP, so a rule with `action: proxy` pointing at an
  HTTP proxy must specify `protocols: [tcp]`. `dns: proxy` and `udp: proxy`
  require SOCKS5.

### Compiled rule order

`pbr` compiles the configuration into engine rules in this order (first match
wins):

1. **LAN** (when `allow_lan: true`) — direct for private, loopback, link-local,
   CGNAT, and multicast addresses.
2. **Enabled user rules** in YAML order.
3. **DNS policy** — port 53 (TCP+UDP): direct, or via SOCKS5 with `dns: proxy`.
4. **UDP policy** — remaining UDP: via SOCKS5, direct, or block.
5. **IPv6 policy** — remaining IPv6: via proxy, direct, or block.
6. **Default action** — all remaining traffic.

The LAN policy uses explicit LAN ranges, the DNS and UDP policies use an explicit
all-addresses filter, and the IPv6 policy uses `::/0`, so they keep their
configured position. The default rule, and any user rule with `process: "*"` and
no domains/ips/ports filter, is treated by the engine as an unfiltered fallback
and evaluated last; `check` and `run` print a warning when such a user rule is not
the last enabled rule.

The engine also bypasses its own process (`pbr.exe`) and the configured proxy
endpoints, and sends DHCP direct.

## Logging

All program output is plain English ASCII, with no emojis or decorative
separators.

Text format:

```text
[LEVEL] [YYYY-MM-DD HH:MM:SS] [source] message
```

- Levels: `DEBUG`, `INFO`, `WARNING`, `ERROR`.
- Sources: `pbr` (main program), `check`, `engine`, `conn` (connection records).
- Time is local time.

Connection records:

```text
[INFO] [2026-12-26 12:00:00] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
[INFO] [2026-12-26 12:00:01] [conn] Telegram.exe (4321) UDP 149.154.167.50:443 -> direct (UDP)
[INFO] [2026-12-26 12:00:02] [conn] game.exe (555) TCP 203.0.113.10:443 -> blocked
[INFO] [2026-12-26 12:00:03] [conn] game.exe (555) UDP 203.0.113.10:9000 -> blocked (UDP)
```

The record is `<process> (<pid>) <TCP|UDP> <destination>:<port> -> <route>`.
Routes are `direct`, `blocked`, or `proxy <proxy>` (for example
`proxy SOCKS5://127.0.0.1:1080`). UDP routes end with ` (UDP)`. IPv6 destinations
are shown in brackets (`[2001:db8::1]:443`), and an unknown process name is shown
as `unknown process`.

Example session:

```text
[INFO] [2026-12-26 12:00:00] [pbr] pbr 1.0.0 starting
[INFO] [2026-12-26 12:00:00] [engine] Windows Firewall: added an inbound allow rule for pbr.exe.
[INFO] [2026-12-26 12:00:00] [pbr] pbr is running: traffic is redirected according to the rules. Press Ctrl+C to stop.
[INFO] [2026-12-26 12:00:01] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
[WARNING] [2026-12-26 12:00:02] [engine] SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration. (x3)
```

### Folding

Consecutive identical records (same level, source, event, message, and fields)
are folded into one output record:

- In text format the line gets a ` (xN)` suffix, for example `... (x3)`.
- In JSON format the object gets `"count": N`. A single record has no `count`
  field and no suffix.

A folded group is written when a different record arrives, when its 300 ms flush
timer fires, or when the logger is closed on exit.

### Connection volume and debug mode

- By default the engine reports only the first connection per process and
  destination. `--log-all-connections` (alias `--log-connections`) enables the
  engine's every-connection mode at INFO level, so each new connection produces a
  record (and consecutive identical records fold).
- At DEBUG level, `pbr` logs raw engine lines from source `engine` (including
  startup noise that is hidden at other levels) and deduplicates repeated
  connection events from the same process, PID, protocol, destination, and port:
  each such tuple is logged once per run.
- Engine messages are translated to plain English records (warnings, errors, and
  the firewall notice) at INFO level; raw engine text is visible at DEBUG.

### JSON Lines

`--log-format json` writes one JSON object per line:

- Common fields: `time` (local time with milliseconds and UTC offset, e.g.
  `2026-12-26T12:00:00.000+03:00`), `level` (uppercase `DEBUG`, `INFO`, `WARNING`,
  `ERROR`), `source`, `event` (`log` or `connection`), `msg`.
- Connection records add `process`, `pid`, `proto` (`TCP` or `UDP`),
  `destination`, `port`, `route` (short route label), and `route_raw` (the raw
  engine route string).
- Folded records add `count` (only when greater than 1).

```json
{"destination":"example.com (1.2.3.4)","event":"connection","level":"INFO","msg":"chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080","pid":42,"port":443,"process":"chrome.exe","proto":"TCP","route":"proxy SOCKS5://127.0.0.1:1080","route_raw":"Proxy SOCKS5://127.0.0.1:1080","source":"conn","time":"2026-12-26T12:00:00.000+03:00"}
{"count":3,"event":"log","level":"WARNING","msg":"SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration.","source":"engine","time":"2026-12-26T12:00:02.000+03:00"}
```

### Colors and log files

- Colors are applied only to the level tag, only on an interactive console
  during `run`, and only in text format. They are disabled by `--no-color`, by a
  non-empty `NO_COLOR` environment variable, when output is redirected or piped,
  for JSON, and for `check` (whose output is always plain).
- `log_file` / `--log-file` mirror records to a file in the selected format
  (text or JSON) without colors. Parent directories are created and the file is
  appended to. An empty `--log-file` value disables file logging for that run.
- `check` output always uses source `check` and plain text; it does not apply
  `log_level`, `log_file`, or `--log-format` to its output (the configured
  `log_level` value is still validated as part of the configuration).

## How it works

```text
pbr.exe
 +- internal/config  - YAML parsing, validation, compiled engine rules
 +- internal/probe   - proxy checks for check (SOCKS5, UDP ASSOCIATE, HTTP CONNECT)
 +- internal/logx    - text/JSON logger, folding, colors, file mirroring
 +- internal/engine  - extracts and loads ProxyBridgeCore.dll, calls the C API
 +- assets           - embedded ProxyBridgeCore.dll, WinDivert.dll, WinDivert64.sys, licenses
```

`pbr` itself does not intercept packets and does not implement SOCKS5 or HTTP. On
`run` it extracts the three embedded binaries to
`%ProgramData%\pbr\runtime\<hash>` (fallback: `%LOCALAPPDATA%\pbr\runtime\<hash>`,
then `%TEMP%\pbr\runtime\<hash>`), loads `ProxyBridgeCore.dll` from there with
`LoadLibraryEx`, and drives the engine through its C API
(`ProxyBridge_AddProxyConfig`, `ProxyBridge_AddRule`, `ProxyBridge_Start`,
`ProxyBridge_Stop`, log and connection callbacks).

When the engine starts, it adds a Windows Firewall inbound allow rule for
`pbr.exe` named `ProxyBridge relay <hash>`. The rule can be deleted after stopping
`pbr` if it is not wanted.

## Limitations and caveats

- **Not a VPN, does not decrypt TLS.** `pbr` only routes connections by process,
  address, domain, port, and protocol; HTTPS stays end-to-end encrypted.
- **No regular expressions for processes.** Only `*` is a wildcard; `?` is literal
  (a warning is printed) and `process_regex` is rejected.
- **Domain rules depend on observed direct DNS.** The engine learns hostnames from
  plain DNS answers (UDP/53) that go direct. With `dns: proxy` such rules will
  usually not match (a warning is printed). DoH/DoT, manual hosts entries, and
  connections made directly to an IP bypass this mechanism. Use `ips` for
  reliability. The engine flushes the Windows DNS cache at startup.
- **HTTP proxies are TCP-only.** `http://` uses HTTP CONNECT without TLS;
  `https://` is rejected. HTTP proxies cannot be combined with `udp: proxy`,
  `dns: proxy`, or rules that send UDP through them, and an IPv6 literal as the
  proxy host is rejected.
- **UDP through SOCKS5 requires UDP ASSOCIATE.** `check` verifies UDP ASSOCIATE on
  every SOCKS5 proxy and fails if a proxy that must carry UDP does not support it.
  For TCP-only proxies use `udp: block` (recommended: no leaks, browsers fall back
  to TCP) or `udp: direct`.
- **`on_unavailable: direct` is not supported.** Only `block` is accepted; when
  the proxy is unavailable, connections assigned to the proxy simply fail.
- **No hot reload or multiple profiles.** Restart `pbr` after editing the config.
- **No proxy chains or load balancing**, at most 32 proxies.
- **One `pbr` instance per machine.** A global mutex prevents a second instance.
- **Cannot run alongside ProxyBridge.** Stop `ProxyBridgeSvc` and the GUI
  ProxyBridge before running `pbr`.

## Troubleshooting

### `check` passes configuration but a proxy fails (exit 3)

The YAML is valid; the problem is the proxy or network. Read the English error
after `[FAIL]` (or the `UDP ASSOCIATE: not supported - ERROR` note):

- `actively refused` / `connection refused` — nothing is listening on that
  address and port; start the proxy or fix the port in `url`.
- `timeout` — the proxy does not answer; check the address, port, firewall, and
  whether the proxy is running.
- `SOCKS5: ... username or password` / `requires a username and password` — fix
  the credentials or their URL encoding.
- `UDP ASSOCIATE ... not supported - ERROR` — the config requires UDP or DNS
  through a proxy that only supports TCP. Set `udp: block` or `udp: direct` and
  `dns: direct`, or use a proxy that supports UDP ASSOCIATE.

### `[OK] ... UDP ASSOCIATE: not supported` is shown, but `check` passes

This is informational: UDP is not routed through that SOCKS5 proxy by the current
configuration (`udp: block` or `udp: direct`), so UDP support is not required.

### Proxy is unavailable while `pbr` is running

With `on_unavailable: block`, connections assigned to the proxy fail instead of
leaking direct. Only traffic routed through the proxy is affected; with
`default_action: direct`, other applications keep working. Verify the proxy with
`pbr.exe check -c pbr.yaml`.

### UDP or HTTP proxy restrictions

HTTP proxies cannot carry UDP, so they cannot be used with `udp: proxy`,
`dns: proxy`, or rules that include UDP. Give HTTP proxy rules
`protocols: [tcp]`, and keep `dns: direct` and `udp: block` or `udp: direct`.
For a TCP-only SOCKS5 proxy, set `udp: block` (recommended) or `udp: direct`;
DNS still works because the DNS rule is evaluated before the UDP policy.

### Do not run with ProxyBridgeSvc or GUI ProxyBridge

Two WinDivert interceptors interfere with each other and can cause startup or
traffic problems. Stop the service as administrator:

```powershell
sc stop ProxyBridgeSvc
sc config ProxyBridgeSvc start= demand
```

### Firewall rule, runtime extraction, and antivirus

- On `run`, the engine writes `ProxyBridgeCore.dll`, `WinDivert.dll`, and
  `WinDivert64.sys` to `%ProgramData%\pbr\runtime\<hash>` (falling back to
  `%LOCALAPPDATA%` or `%TEMP%`), and adds an inbound firewall allow rule named
  `ProxyBridge relay <hash>` for `pbr.exe`.
- If antivirus quarantines `WinDivert64.sys`, add `%ProgramData%\pbr\runtime` to
  its exclusions. The runtime folder is recreated automatically from the embedded
  copies when needed.
- Startup errors explain the WinDivert failure code, for example: missing driver
  (antivirus), access denied (not elevated), signature check failure (delete the
  runtime folder and retry), disabled WinDivert service
  (`sc delete WinDivert`, then retry or reboot), or driver blocked by security
  policy.
- To remove the firewall rule after stopping `pbr`, delete the
  `ProxyBridge relay ...` rule in Windows Firewall.

### Connections are missing from the log

- By default the engine reports only the first connection per process and
  destination. Use `--log-all-connections` to log every connection.
- At DEBUG level, repeated connection events with the same process, PID,
  protocol, destination, and port are logged only once.
- Identical consecutive records are folded into `(xN)`; check for the suffix.
- Verify the exact executable name in the log. Child processes have their own
  names and need their own `process` entries.

### A local proxy client only works in "selected apps" mode

If the proxy client runs on the same computer and `default_action: proxy` sends
everything through it, the client's own outbound connections can be intercepted
and sent back into the same proxy, causing a loop and warnings such as
`WARNING ... Failed to connect to proxy ... (10048)` or `(10055)`. Use
`default_action: direct` and proxy only the needed applications, or add `direct`
rules for the proxy client process and its destinations.

### Internet stopped working after starting `pbr`

1. Stop `pbr` with Ctrl+C and make sure the `pbr.exe` process has exited.
2. If `default_action: proxy` is set and the proxy is down, traffic assigned to
   the proxy is blocked by design (`on_unavailable: block`). Verify the proxy
   with `check`.
3. Make sure `ProxyBridgeSvc` or the GUI ProxyBridge is not running.
4. Re-run with `--log-level debug` to see raw engine messages.
5. Check whether antivirus is blocking `WinDivert64.sys` in the runtime folder.

### `pbr` does not start

- `run` requires administrator rights; open a terminal as administrator. `check`
  does not need elevation.
- If `pbr` reports that it is already running, stop the other instance with
  Ctrl+C first.
- If WinDivert cannot be opened, check for `ProxyBridgeSvc`, antivirus exclusions,
  and the failure code explanation in the error message.

### Configuration errors

- Unknown fields and typos are rejected. Logging is configured with top-level
  `log_level` and `log_file`; the old logging section inside `engine` is no
  longer part of the schema and fails validation.
- Duplicate YAML keys (for example two `rules:` sections) are invalid YAML;
  merge them into one section.
- Use the full level name `warning`; the short form is not accepted.

## Uninstall / cleanup

1. Stop `pbr` with Ctrl+C, then delete `pbr.exe`, `pbr.yaml`, and any log files
   you created.
2. Optionally delete `%ProgramData%\pbr` (and `%LOCALAPPDATA%\pbr` or `%TEMP%\pbr`
   if fallback folders were used).
3. Optionally delete the Windows Firewall rule `ProxyBridge relay <hash>` created
   by the engine.

`pbr` does not install a service or any permanent system components.

## Licenses

- `pbr` source code — MIT, see [LICENSE](LICENSE).
- ProxyBridge engine (`ProxyBridgeCore.dll`, v4.4.0) — MIT,
  Copyright (c) 2025 Anof-cyber/InterceptSuite; full text in
  [assets/LICENSE-ProxyBridge.txt](assets/LICENSE-ProxyBridge.txt).
- WinDivert (`WinDivert.dll`, `WinDivert64.sys`) — dual-licensed LGPLv3 / GPLv2;
  `pbr` uses LGPLv3. Full texts in
  [assets/LICENSE-WinDivert.txt](assets/LICENSE-WinDivert.txt).
- `gopkg.in/yaml.v3` — MIT / Apache-2.0; full text in
  [assets/LICENSE-yaml.v3.txt](assets/LICENSE-yaml.v3.txt).

See also [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
