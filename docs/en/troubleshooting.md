[← Back to README](../../README.md) · English | [Русский](../ru/troubleshooting.md)

# Troubleshooting and FAQ

This page covers the most common problems and their fixes. Start with the quick
diagnostics below, then jump to the matching section.

## Quick diagnostics

1. Stop `pbr` with Ctrl+C in its console window and make sure the `pbr.exe`
   process has exited.
2. Run `pbr.exe version` and write down the version.
3. Run `pbr.exe check -c pbr.yaml`. It does not need administrator rights, does
   not intercept traffic, and does not load WinDivert.
4. Exit code 1 means an argument or configuration error; read the
   `Configuration error in file ...` block and see
   [Configuration errors](#configuration-errors).
5. Exit code 3 means the configuration is valid but a proxy check failed; read
   the `[FAIL]` or `[ERROR]` line and see
   [a proxy fails the check](#check-passes-configuration-but-a-proxy-fails-exit-3).
6. Before running again, make sure `ProxyBridgeSvc` and GUI ProxyBridge are not
   running, and that the terminal is elevated.
7. For engine details, start `run` with `--log-level debug` (and optionally
   `--log-file pbr.log`).

## `check` passes configuration but a proxy fails (exit 3)

The YAML is valid; the problem is the proxy or the network. Read the English
error after `[FAIL]` (or the `UDP ASSOCIATE: not supported - ERROR` note):

- `failed to connect to proxy ...: ... actively refused it` /
  `connection refused` — nothing is listening on that address and port; start
  the proxy or fix the port in `url`.
- `timeout` / `i/o timeout` — the proxy does not answer; check the address,
  port, firewall, and whether the proxy is running.
- `SOCKS5: invalid username or password`, `SOCKS5: proxy requires a username
  and password, but none are configured`, or `SOCKS5: proxy rejected the offered
  authentication methods ...` — fix the credentials or their URL encoding in
  `url` (see [Proxies](proxies.md#credentials)).
- `HTTP proxy requires authentication (407)` — add `user:pass@` to `url` or fix
  the username/password.
- `SOCKS5: invalid version in reply ...` or
  `SOCKS5: proxy did not reply to greeting ...` — the port belongs to something
  that is not a SOCKS5 proxy.
- `HTTP proxy: invalid response ...` — the address is not an HTTP proxy.
- `UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)` —
  the configuration requires UDP or DNS through a proxy that only supports TCP.
  Set `udp: block` or `udp: direct` and `dns: direct`, or use a proxy that
  supports UDP ASSOCIATE.

Recovery steps:

1. Confirm the proxy is running and listening on the address and port written
   in `url`.
2. Confirm the scheme matches the proxy: `socks5://` or `socks5h://` for SOCKS5,
   `http://` for HTTP CONNECT. `https://` is not supported.
3. Fix credentials, URL-encode special characters (`@` -> `%40`, `:` -> `%3A`,
   `#` -> `%23`, `%` -> `%25`, `/` -> `%2F`), and re-run `check`.
4. If UDP is not available, set `udp: block` or `udp: direct` and `dns: direct`
   (and `protocols: [tcp]` on rules that use an HTTP proxy).
5. Remove unused broken proxy entries from `proxies`: any failing entry makes
   `check` return code 3.
6. Re-run `pbr.exe check -c pbr.yaml` until all proxies are `[OK]` and the exit
   code is 0.

## `[OK] ... UDP ASSOCIATE: not supported` is shown, but `check` passes

This is informational. Example:

```text
[INFO] [2026-12-26 12:00:01] [check] [OK] main (127.0.0.1:1080): TCP 1 ms, tunnel 15 ms, UDP ASSOCIATE: not supported (not critical: UDP will not use this proxy)
```

UDP is not routed through that SOCKS5 proxy by the current configuration
(`udp: block` or `udp: direct`, or no rule sends UDP to that proxy), so UDP
support is not required. The proxy is fully usable for TCP. If you later switch
to `udp: proxy` or `dns: proxy` with this proxy, the same note turns into an
error and `check` fails with exit code 3.

## Proxy is unavailable while `pbr` is running

With `on_unavailable: block` (the only supported behavior), connections assigned
to the proxy fail instead of leaking direct. Only traffic routed through the
proxy is affected; with `default_action: direct`, other applications keep
working.

1. Verify the proxy with `pbr.exe check -c pbr.yaml`.
2. Start or restart the proxy, or fix its address/port in `url`.
3. If only selected applications should depend on the proxy, use
   `default_action: direct` with explicit `action: proxy` rules.
4. Do not use `on_unavailable: direct`: it is rejected by validation.

## UDP or HTTP proxy restrictions

HTTP proxies cannot carry UDP, so they cannot be used with `udp: proxy`,
`dns: proxy`, or rules that include UDP. Give HTTP proxy rules
`protocols: [tcp]`, and keep `dns: direct` and `udp: block` or `udp: direct`.
Related validation errors:

```text
rule #1 "Downloader via HTTP proxy": HTTP proxy "second" does not support UDP; use protocols: [tcp] or a SOCKS5 proxy
engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy "web" does not support UDP (traffic would silently go direct). Set udp: direct, udp: block, or use a SOCKS5 proxy
engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy "web" cannot carry UDP DNS. Use dns: direct or a SOCKS5 proxy
```

For a TCP-only SOCKS5 proxy, set `udp: block` (recommended: no leaks, browsers
fall back to TCP) or `udp: direct`; DNS still works because the DNS rule
(port 53) is evaluated before the UDP policy.

See [Template 6](configuration.md#template-6-http-proxy-only-tcp-traffic) for a
complete HTTP-only configuration.

## Do not run with ProxyBridgeSvc or GUI ProxyBridge

Two WinDivert interceptors interfere with each other and can cause startup or
traffic problems. Stop the service as administrator:

```powershell
sc stop ProxyBridgeSvc
sc config ProxyBridgeSvc start= demand
```

Then close the GUI ProxyBridge application if it is running, and start `pbr`
again.

## Firewall rule, runtime extraction, and antivirus

- On `run`, the engine writes `ProxyBridgeCore.dll`, `WinDivert.dll`, and
  `WinDivert64.sys` to `%ProgramData%\pbr\runtime\<hash>` (falling back to
  `%LOCALAPPDATA%\pbr\runtime\<hash>` or `%TEMP%\pbr\runtime\<hash>`), and adds
  an inbound firewall allow rule named `ProxyBridge relay <hash>` for `pbr.exe`.
- If antivirus quarantines `WinDivert64.sys`, add `%ProgramData%\pbr\runtime` to
  its exclusions. The runtime folder is recreated automatically from the embedded
  copies when needed.
- Startup errors explain the WinDivert failure code; see
  [pbr does not start](#pbr-does-not-start).
- To remove the firewall rule after stopping `pbr`, delete the
  `ProxyBridge relay ...` rule in Windows Firewall. The rule can be deleted if it
  is not wanted; the engine adds it again on the next `run`.
- Do not delete the runtime folder while `pbr` is running.

## Connections are missing from the log

Check these in order:

1. By default the engine reports only the first connection per process and
   destination. Use `--log-all-connections` (alias `--log-connections`) to log
   every connection at INFO.
2. At DEBUG level (`--log-level debug`), repeated connection events with the
   same process, PID, protocol, destination, and port are logged only once per
   run.
3. Identical consecutive records are folded into `(xN)` in text format (or get
   `"count"` in JSON); look for the suffix. Wait 300 ms or stop `pbr` to flush
   the pending record.
4. Verify the exact executable name in the log. Child processes have their own
   names and need their own `process` entries.
5. Make sure the traffic is not bypassed: `pbr.exe` itself, proxy endpoints, and
   DHCP are always bypassed; LAN/loopback traffic is direct when
   `allow_lan: true`.
6. Check the rule order in the `check`/`run` rule list; an earlier rule may match
   the connection first.

## A local proxy client only works in "selected apps" mode

If the proxy client runs on the same computer and `default_action: proxy` sends
everything through it, the client's own outbound connections can be intercepted
and sent back into the same proxy, causing a loop and warnings such as:

```text
WARNING ... Failed to connect to proxy ... (10048)
WARNING ... Failed to connect to proxy ... (10055)
```

Error 10048 means "address already in use"; 10055 means "no buffer space
available". Fix:

1. Do not route all traffic through a local proxy client.
2. Use `default_action: direct` and proxy only the needed applications, as in
   [Template 1](configuration.md#template-1-selected-applications-via-proxy-only).
3. Alternatively, add `direct` rules for the proxy client process and its
   destinations above the broad proxy rules.
4. Restart `pbr` after changing the configuration (no hot reload).

## Internet stopped working after starting `pbr`

1. Stop `pbr` with Ctrl+C and make sure the `pbr.exe` process has exited.
2. If `default_action: proxy` is set and the proxy is down, traffic assigned to
   the proxy is blocked by design (`on_unavailable: block`). Verify the proxy
   with `pbr.exe check -c pbr.yaml`.
3. Make sure `ProxyBridgeSvc` or the GUI ProxyBridge is not running.
4. Re-run with `--log-level debug` to see raw engine messages, for example
   `Packet capture keeps failing - traffic is not being redirected. Restart pbr.exe (details: --log-level debug).`
5. Check whether antivirus is blocking `WinDivert64.sys` in the runtime folder.
6. Review the compiled rule list printed at startup and in `check`; a broad
   `block` rule or a misordered rule can block more than intended.
7. If the network is still broken after `pbr.exe` has exited, check Windows
   Firewall, VPN or proxy clients, and the proxy program itself.

## `pbr` does not start

- **Not elevated:** `run` requires administrator rights; open a terminal as
  administrator (Win+X, then Terminal (Admin)). The program prints:

  ```text
  [ERROR] ... [pbr] Administrator rights are required: WinDivert cannot intercept traffic without them.
  [ERROR] ... [pbr] Close this window, open a terminal as administrator (Win+X, then Terminal (Admin)), and run pbr.exe again.
  ```

  and exits with code 2. `check` does not need elevation.

- **Already running:** if `pbr` reports
  `pbr is already running (another instance was found). Stop it (Ctrl+C in its window) and try again`
  (exit code 2), stop the other instance with Ctrl+C first. Only one `pbr`
  instance is allowed per machine.

- **WinDivert cannot be opened:** check for `ProxyBridgeSvc` and GUI
  ProxyBridge, antivirus exclusions, and read the `Reason:` line in the error
  message. The message has this shape:

  ```text
  failed to start the ProxyBridge engine
  Reason: <explanation>
  Engine details: Failed to open WinDivert (<code>) ...
  If the ProxyBridgeSvc service is installed, stop it (as administrator: sc stop ProxyBridgeSvc): two WinDivert interceptors may interfere with each other.
  ```

  The `Reason:` line depends on the WinDivert failure code:

  | Code | Reason and fix |
  |---|---|
  | 2 | `WinDivert64.sys` was not found (removed or quarantined by antivirus). Add `%ProgramData%\pbr\runtime` to antivirus exclusions and try again. |
  | 5 | Access denied. Run as administrator; if already elevated, check antivirus or security policy blocking the driver. |
  | 577 | Digital signature check for `WinDivert64.sys` failed. Delete `%ProgramData%\pbr\runtime` and run `pbr.exe` again. |
  | 1058 | The WinDivert driver service is disabled (often left over from another program or the ProxyBridge service). Run `sc delete WinDivert`, then retry or restart the computer. |
  | 1275 | The driver is blocked by Windows security policy or antivirus (vulnerable driver protection). Allow `WinDivert64.sys` in memory integrity / antivirus settings. |

  For any other code, the message says `WinDivert failed to open (error code N)`.

- **Engine files cannot be extracted or loaded:** the error starts with
  `failed to prepare embedded engine files:` or
  `failed to load the ProxyBridge engine:`. Free disk space, check permissions
  on `%ProgramData%`, `%LOCALAPPDATA%`, and `%TEMP%`, and make sure security
  software does not quarantine the extracted files.
- **A proxy address cannot be resolved at startup:** the error begins with
  `failed to add proxy "..." (...): ... Check the address and DNS availability`.
  Fix the host name or use an IPv4 address in `url`.
- **Log file cannot be opened:** `run` exits with code 1 and an error such as
  `failed to open log file "...": ...` or
  `failed to create directory for log file "...": ...`. Choose a writable path
  that is not a directory.

## Configuration errors

Configuration errors are printed to stderr and exit with code 1:

```text
Configuration error in file C:\apps\pbr\pbr.yaml:
  - ...
```

- **Unknown field** (`field ... not found`): a typo or an unsupported field.
  Examples: `field process_regex not found in type config.Rule`;
  `field log not found in type config.EngineConfig` (the old logging section
  inside `engine`). Logging is configured with top-level `log_level` and
  `log_file`; the old logging section inside `engine` is no longer part of the
  schema and fails validation. Fix the field name or move logging keys to the
  top level.
- **Duplicate YAML key** (`mapping key "rules" already defined`): two `rules:`
  sections (or another repeated key). YAML does not allow duplicate keys; merge
  them into one section.
- **Invalid `log_level`** (`log_level: invalid value "..." (allowed: debug, info, warning, error)`):
  use `debug`, `info`, `warning`, or `error` (case-insensitive). Use the full
  name `warning`; abbreviated forms are rejected.
- **`on_unavailable: direct`**:
  `engine.on_unavailable: value "direct" is not supported by the engine: when the proxy is unavailable, connections are not established (behavior "block"). Keep block`.
  Remove `direct`, keep `block` or delete the line.
- **HTTP proxy and UDP**:
  - `rule #N "...": HTTP proxy "..." does not support UDP; use protocols: [tcp] or a SOCKS5 proxy`
    — add `protocols: [tcp]` or use SOCKS5.
  - `engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy "..." does not support UDP (traffic would silently go direct). Set udp: direct, udp: block, or use a SOCKS5 proxy`
    — set `udp: block` or `udp: direct`.
  - `engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy "..." cannot carry UDP DNS. Use dns: direct or a SOCKS5 proxy`
    — set `dns: direct` or use SOCKS5.
- **`dns: proxy` / `udp: proxy` require SOCKS5:** for an HTTP proxy see the
  previous item; for a TCP-only SOCKS5 proxy the configuration is valid but
  `check` fails with exit code 3 and
  `UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)`.
  Set `dns: direct` and `udp: block` or `udp: direct`.
- **Proxy not found** (`engine.proxy: proxy "..." not found in the proxies section`,
  `rule #N "...": proxy "..." not found in the proxies section`): the name does
  not exist in `proxies`. Fix the spelling.
- **No proxy specified** (`rule #N "...": no proxy specified (engine.proxy is not set and there are multiple proxies: ...)`):
  add `proxy: name` to the rule or set `engine.proxy`.
- **Empty `proxies` with a proxy action**
  (`...: a proxy is required, but the proxies section is empty`): add a proxy or
  change the action to `direct`/`block`.
- **Rule action problems:** `action is not set (proxy, direct or block)`;
  `invalid action "..." (proxy, direct or block)`;
  `the proxy field is only valid with action: proxy`.
- **List values:** `value "..." must not contain "," or ";"` — use separate list
  items; `ports: invalid value "..." - expected a number 1-65535, a range like 8000-9000, or *`;
  `protocols: invalid value "..." (allowed: tcp, udp, both)`.
- **Proxy URL problems:** `url is not set`; `unsupported scheme "..." (allowed: socks5, socks5h, http)`;
  `the https scheme is not supported: the engine only supports plain HTTP CONNECT without TLS; use http, socks5 or socks5h`;
  `IPv6 proxy address is not supported by the engine (only IPv4 or a hostname)`;
  `url must not contain a path ("...")`; `url must not contain a query or fragment`;
  `invalid port "..."`; `timeout must be between 1s and 120s, got ...`;
  `proxies: the engine supports at most 32 proxies, got N`.
- **Domain rules do not match:** check, in order:
  1. `dns: direct` is set (with `dns: proxy` domains are not detected; a warning
     is printed).
  2. The application does not use DoH/DoT and the name is not hard-coded in
     `hosts`; otherwise use `ips`.
  3. The domain is spelled correctly; for subdomains use `*.example.com`.
  4. The rule is above any broader rule that catches the traffic first.
  5. `enabled` is not `false`.
  6. The application resolved the domain again after `pbr` started
     (`ipconfig /flushdns`, restart the application).
- **`no configuration file specified`:** `pbr.yaml` was not found next to
  `pbr.exe` or in the current directory, and `-c` was not given. Run with
  `-c pbr.yaml`, or put `pbr.yaml` next to the executable. For `check` the
  message is `Error: no configuration file specified. Use: pbr.exe check -c pbr.yaml`.
- **Logging flags with `check`:** `Error: logging options (--log-*) apply only to run`.
- **`--target` with `run`:** `Error: --target applies only to the check command`.
- **Bad `--target`:** `Error: invalid target address "example.com": expected host:port, for example example.com:443`
  or `Error: invalid port in --target "example.com:70000" (expected 1-65535)`.
- **Unknown option or missing value:** `Error: unknown option "--foo"` or
  `Error: option -c requires a value`, followed by `Hint: pbr.exe help`.

For each error: fix the reported problem, run `pbr.exe check -c pbr.yaml` again,
and repeat until it prints `Configuration: valid.` and exits with code 0. See
[Configuration](configuration.md) for every field and ready-made templates.

## `check` does not need administrator rights and does not intercept

`check` validates the YAML, prints the compiled engine rules, and probes every
proxy using pure Go networking. It does not load WinDivert, does not change
network traffic, and does not require administrator rights. If you need verbose
engine logs, use `pbr.exe run -c pbr.yaml --log-level debug`; `check` rejects
`--log-*` flags.

## Related pages

- [Quick Start](quick-start.md)
- [Proxies](proxies.md)
- [Rules](rules.md)
- [Configuration](configuration.md)
- [Logging](logging.md)
- [How it works](how-it-works.md)
