[← Back to README](../../README.md) · English | [Русский](../ru/how-it-works.md)

# How It Works

`pbr` is a small command-line wrapper around the **ProxyBridge 4.4.0** engine
for Windows. This page describes the architecture and the data flow from the
command line and YAML file to kernel-level packet interception.

`pbr` itself does not intercept packets and does not implement SOCKS5 or HTTP
for traffic redirection. It parses and validates the configuration, prepares
ordered rules, loads the unmodified ProxyBridge engine, and passes proxies and
rules to it through the engine's C API. The engine, built on WinDivert, does the
actual interception and routing.

`pbr` is an independent project. It is **not** an official InterceptSuite
product and is not affiliated with or endorsed by InterceptSuite.

## Architecture

```text
pbr.exe
 +- internal/config  - YAML parsing, validation, compiled engine rules
 +- internal/probe   - proxy checks for check (SOCKS5, UDP ASSOCIATE, HTTP CONNECT)
 +- internal/logx    - text/JSON logger, folding, colors, file mirroring
 +- internal/engine  - extracts and loads ProxyBridgeCore.dll, calls the C API
 +- assets           - embedded ProxyBridgeCore.dll, WinDivert.dll, WinDivert64.sys, licenses
```

In addition to the packages above, the `main` package contains the CLI, the
`run` and `check` commands, the plan summary output, and the engine log
translator.

Runtime dependency chain:

```text
pbr.exe (Go, CLI + wrapper)
  -> ProxyBridgeCore.dll 4.4.0 (unmodified, MIT) - loaded from the runtime folder
       -> WinDivert.dll (LGPLv3)
            -> WinDivert64.sys (kernel driver)
                 -> Windows network stack: packet interception and redirection
```

`pbr` calls the engine through the exported C API of `ProxyBridgeCore.dll`:

- `ProxyBridge_AddProxyConfig`
- `ProxyBridge_AddRule`
- `ProxyBridge_SetLogCallback`
- `ProxyBridge_SetConnectionCallback`
- `ProxyBridge_SetLogEveryConnection`
- `ProxyBridge_Start`
- `ProxyBridge_Stop`

## Configuration flow

1. **Arguments.** The CLI parses the command (`run` by default, `check`,
   `version`, `help`), options, and the configuration path. Without `-c`,
   `pbr.yaml` is looked up next to `pbr.exe`, then in the current directory.
2. **YAML parsing.** `internal/config` decodes the file with strict field
   checking: unknown fields and typos are rejected. Top-level keys are
   `log_level`, `log_file`, `engine`, `proxies`, and `rules`.
3. **Validation.** Values, proxy URLs, ports, timeouts, proxy names, HTTP/UDP
   restrictions, `on_unavailable`, and the 32-proxy limit are validated. All
   problems are collected and printed together under
   `Configuration error in file ...`.
4. **Rule compilation.** User rules are compiled into engine rules in evaluation
   order (see below). Disabled rules are skipped. Warnings are collected for
   `check` and `run` output.
5. **Summary.** The proxy list (passwords masked), the policy summary, the
   compiled rule list, the disabled-rule count, and warnings are printed.

## Rule compilation and evaluation order

`pbr` compiles rules into engine rules in this order (first match wins):

1. **LAN** (when `allow_lan: true`) — direct for private, loopback, link-local,
   CGNAT, and multicast addresses.
2. **Enabled user rules** in YAML order.
3. **DNS policy** — port 53 (TCP+UDP): direct, or via SOCKS5 with `dns: proxy`.
4. **UDP policy** — remaining UDP: via SOCKS5, direct, or block.
5. **IPv6 policy** — remaining IPv6: via proxy, direct, or block.
6. **Default action** — all remaining traffic.

To keep generated policies at their configured position, `pbr` gives the LAN
rule explicit LAN ranges, the DNS and UDP policies an explicit all-addresses
filter (`0.0.0.0/0;::/0`), and the IPv6 policy `::/0`. The engine treats a
rule with `process: "*"` and no address/domain/port filters as an unfiltered
fallback and evaluates it last; `pbr` therefore warns when a user rule of that
shape is not the last enabled rule (and the default rule intentionally has that
shape). See [Rules](rules.md#compiled-rule-order) for details.

## `run` flow

1. **Logger setup.** The logger is created from `log_level`, `log_file`, and
   the `--log-*` flags. If the log file cannot be opened, `run` exits with code
   1.
2. **Privilege check.** If the process is not elevated, `pbr` prints the
   administrator-rights error and exits with code 2.
3. **Single instance.** A global Windows mutex ensures only one `pbr` instance
   runs per machine. A second instance prints
   `pbr is already running (another instance was found). Stop it (Ctrl+C in its window) and try again`
   and exits with code 2.
4. **Startup output.** `pbr` logs the version, the configuration path, and the
   plan summary (proxies, policy, compiled rules, warnings).
5. **Runtime extraction.** The three embedded binaries are written to a
   content-addressed runtime folder:
   - `%ProgramData%\pbr\runtime\<hash>` (preferred);
   - `%LOCALAPPDATA%\pbr\runtime\<hash>` (fallback);
   - `%TEMP%\pbr\runtime\<hash>` (fallback).

   `<hash>` is a short content hash derived from the embedded engine files, so
   a new version of the files gets a new folder. If the shared folder is locked
   or cannot be written, a per-process fallback folder is tried under the same
   base location. Existing files with the correct contents are reused; missing
   or different files are replaced atomically.
6. **Engine loading.** `ProxyBridgeCore.dll` is loaded from the runtime folder
   with `LoadLibraryEx` (with an altered DLL search path pointing at the runtime
   folder so `WinDivert.dll` resolves from there). The required C API functions
   are resolved with `GetProcAddress`.
7. **Callbacks and options.** Log and connection callbacks are registered, and
   the engine's every-connection mode is enabled when
   `--log-all-connections` / `--log-connections` is set. Callbacks are
   installed before proxies and rules are added so early engine messages are
   captured.
8. **Proxies and rules.** Each proxy is passed to `ProxyBridge_AddProxyConfig`
   (type, host, port, username, password, remote DNS flag), then each compiled
   rule is passed to `ProxyBridge_AddRule` (process, hosts, ports, domains,
   protocol, action, proxy ID).
9. **Start.** `ProxyBridge_Start` starts interception. If WinDivert cannot be
   opened, `pbr` reads the engine's failure line and prints an explanation with
   the failure code and troubleshooting hints, then exits with code 2. The
   engine also adds a Windows Firewall inbound allow rule for `pbr.exe` named
   `ProxyBridge relay <hash>` and logs
   `Windows Firewall: added an inbound allow rule for pbr.exe.` (if adding the
   rule fails, a non-critical warning is logged).
10. **Running.** `pbr` logs
    `pbr is running: traffic is redirected according to the rules. Press Ctrl+C to stop.`
    and waits for an interrupt signal.
11. **Stop.** Ctrl+C (or SIGTERM) triggers `ProxyBridge_Stop`, which stops
    interception, waits for engine threads, and releases WinDivert. `pbr` logs
    `Stopping...` and `pbr stopped.`, drains queued log events, and exits with
    code 0.

`pbr` does not install a service or any permanent system components. The
runtime folder and the firewall rule remain until deleted manually.

## Engine callbacks and the event loop

The engine calls back into `pbr` from its own threads through two C callbacks:

- **Log callback** — receives a raw engine log line.
- **Connection callback** — receives the process name, PID, destination IP,
  destination port, and route information (`proxy_info`).

Because callbacks must not block engine threads, `pbr` queues events into a
buffered channel, and a dedicated event-loop goroutine processes them:

- Raw engine lines go through a translator. Known messages are converted into
  plain English records at warning, error, or info level; noise and internal
  lines are hidden at normal levels and shown as raw debug records with source
  `engine` at DEBUG; unrecognized lines are logged as raw debug records.
- Connection events are formatted as source `conn` records. At DEBUG level,
  repeated events with the same process, PID, protocol, destination, and port
  are deduplicated once per run.
- All records go through the logger, which applies level filtering, folding of
  consecutive identical records, text or JSON formatting, optional colors, and
  optional file mirroring.

If the queue overflows, events are dropped and `pbr` reports the count with a
warning (`... events were dropped from the log (queue overflow)` or
`... connection events were dropped from the log (queue overflow)`).

## `check` flow

`check` is a safe, non-intercepting validation path:

1. Load and validate the YAML with `internal/config`.
2. Validate `--target` (`host:port`, default `example.com:443`).
3. Create a plain-text logger with source `check` and print the plan summary
   (proxies, policy, compiled rules, warnings).
4. If there are no proxies, print
   `Proxy check: no proxies configured, nothing to check.` and `Check passed.`
   and exit with code 0.
5. Otherwise probe every configured proxy in parallel using `internal/probe`
   (pure Go): TCP connect, protocol handshake and optional authentication, a
   real tunnel to the target, and for SOCKS5 a UDP ASSOCIATE probe. Print
   `[OK]` or `[FAIL]` for each proxy in configuration order.
6. Exit with code 0 when all proxies pass, or code 3 when any proxy fails.

`check` does not load `ProxyBridgeCore.dll`, does not load WinDivert, does not
extract runtime files, does not add firewall rules, and does not require
administrator rights.

## What is never intercepted

- **`pbr.exe` itself** — the engine bypasses its own process.
- **Configured proxy endpoints** — connections to the proxies are bypassed to
  avoid loops.
- **DHCP** — sent direct by the engine.
- **LAN, loopback, link-local, CGNAT, multicast, and broadcast addresses** —
  sent direct by the first compiled rule when `allow_lan: true` (the default).
  With `allow_lan: false`, this rule is not created.
- **HTTPS contents** — `pbr` is not a VPN and does not decrypt TLS; it only
  routes connections by process, address, domain, port, and protocol. Domain
  matching relies on hostnames learned from direct DNS answers, so DoH/DoT,
  manual `hosts` entries, and direct IP connections can bypass domain rules.

## Third-party components

- **ProxyBridge engine** (`ProxyBridgeCore.dll`, v4.4.0) — MIT, Copyright (c)
  2025 Anof-cyber/InterceptSuite. Embedded and loaded unmodified; full text in
  [assets/LICENSE-ProxyBridge.txt](../../assets/LICENSE-ProxyBridge.txt).
- **WinDivert** (`WinDivert.dll`, `WinDivert64.sys`) — dual-licensed
  LGPLv3/GPLv3/GPLv2; `pbr` uses it under LGPLv3. Full texts in
  [assets/LICENSE-WinDivert.txt](../../assets/LICENSE-WinDivert.txt).
- **gopkg.in/yaml.v3** — MIT/Apache-2.0; full text in
  [assets/LICENSE-yaml.v3.txt](../../assets/LICENSE-yaml.v3.txt).

See [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md), the
[LICENSE](../../LICENSE) file, and the [Licenses](licenses.md) page.
