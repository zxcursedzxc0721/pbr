[← Back to README](../../README.md) · English | [Русский](../ru/logging.md)

# Logging

All program output is plain English ASCII, with no emojis or decorative
separators. Logging is configured with two **top-level** keys in `pbr.yaml` and
with flags that work only for the `run` command.

## Configuration keys

```yaml
log_level: info            # debug | info | warning | error (default: info)
log_file: ""               # empty = console only (default)
```

`log_level` and `log_file` are top-level keys, not part of the `engine` section.
The old logging section inside `engine` is no longer part of the schema and
fails validation.

### `log_level`

Allowed values: `debug`, `info`, `warning`, `error` (case-insensitive). Default:
`info`; an empty value also means `info`. Use the full level name `warning`;
abbreviated forms are rejected.

- `debug`: everything, including raw engine lines with source `engine` and
  service messages that are hidden at other levels. At debug level, repeated
  connection events from the same process, PID, protocol, destination, and port
  are logged only once.
- `info` (default): connections, warnings, errors, startup and shutdown.
- `warning`: warnings and errors only.
- `error`: errors only.

`--log-level` overrides `log_level` for a `run` (same values,
case-insensitive).

### `log_file`

Path to a log file. Empty (default) means console only. When set, the file is
**appended** to, parent directories are created automatically, and records are
written without colors in the selected format (`text` or `json`). The same
records that go to the console are mirrored to the file.

`--log-file` overrides `log_file` for a `run`. An empty value (`--log-file=`)
disables file logging even when `log_file` is set in the configuration.

- If the log file cannot be opened (for example, the path is a directory or
  permissions are missing), `run` exits with an error and code 1.

## Text format

```text
[LEVEL] [YYYY-MM-DD HH:MM:SS] [source] message
```

- Levels: `DEBUG`, `INFO`, `WARNING`, `ERROR`.
- Sources: `pbr` (main program: startup, shutdown, rules, errors), `check`
  (output of the `check` command), `engine` (engine messages: translated
  warnings and errors, and raw lines at debug level), and `conn` (connection
  records).
- Time is local time.
- Each record is kept on one line; embedded line breaks are replaced with ` | `.

## Connection records

```text
[INFO] [2026-12-26 12:00:00] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
[INFO] [2026-12-26 12:00:01] [conn] Telegram.exe (4321) UDP 149.154.167.50:443 -> direct (UDP)
[INFO] [2026-12-26 12:00:02] [conn] game.exe (555) TCP 203.0.113.10:443 -> blocked
[INFO] [2026-12-26 12:00:03] [conn] game.exe (555) UDP 203.0.113.10:9000 -> blocked (UDP)
[INFO] [2026-12-26 12:00:04] [conn] app.exe (777) UDP [2001:db8::1]:53 -> blocked (UDP)
```

The record is `<process> (<pid>) <TCP|UDP> <destination>:<port> -> <route>`.

- Routes are `direct`, `blocked`, or `proxy <proxy>` (for example
  `proxy SOCKS5://127.0.0.1:1080`).
- UDP routes end with ` (UDP)`: `direct (UDP)`, `blocked (UDP)`,
  `proxy SOCKS5://127.0.0.1:1080 (UDP)`.
- The protocol (`TCP` or `UDP`) is derived from the engine's route information,
  so a UDP route and its ` (UDP)` suffix always agree.
- IPv6 destinations are shown in brackets (`[2001:db8::1]:443`).
- An unknown process name is shown as `unknown process`.
- When the engine knows the hostname, the destination is shown as
  `domain (ip)`, for example `example.com (1.2.3.4):443`; otherwise it is a bare
  IP address.

## Example session

```text
[INFO] [2026-12-26 12:00:00] [pbr] pbr 1.0.0 starting
[INFO] [2026-12-26 12:00:00] [pbr] Configuration: C:\apps\pbr\pbr.yaml
[INFO] [2026-12-26 12:00:00] [engine] Windows Firewall: added an inbound allow rule for pbr.exe.
[INFO] [2026-12-26 12:00:00] [pbr] pbr is running: traffic is redirected according to the rules. Press Ctrl+C to stop.
[INFO] [2026-12-26 12:00:01] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
[WARNING] [2026-12-26 12:00:02] [engine] SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration. (x3)
[INFO] [2026-12-26 12:00:05] [pbr] Stopping...
[INFO] [2026-12-26 12:00:06] [pbr] pbr stopped.
```

At startup, `run` also prints the same plan lines as `check`: the proxy list
(with passwords masked), the policy summary, the compiled engine rules in
evaluation order, disabled rule count (if any), and warnings (if any).

## Folding

Consecutive identical records (same level, source, event, message, and fields)
are folded into one output record:

- In text format the line gets a ` (xN)` suffix, for example `... (x3)`.
- In JSON format the object gets `"count": N`. A single record has no `count`
  field and no suffix.

A folded group is written when:

- a different record arrives;
- its 300 ms flush timer fires;
- the logger is closed on exit.

Folding is not dropping: it only compresses consecutive identical records.

## Connection volume and debug mode

- By default the engine reports only the first connection per process and
  destination. `--log-all-connections` (alias `--log-connections`) enables the
  engine's every-connection mode at INFO level, so each new connection produces a
  record (and consecutive identical records fold into `(xN)`).
- At DEBUG level, `pbr` logs raw engine lines from source `engine` (including
  startup noise that is hidden at other levels) and deduplicates repeated
  connection events from the same process, PID, protocol, destination, and port:
  each such tuple is logged once per run. This is deduplication, not folding into
  `(xN)`.
- Engine messages are translated to plain English records (warnings, errors, and
  the firewall notice) at INFO level; raw engine text is visible at DEBUG.
  Examples of translated warnings:
  - `SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration.`
  - `SOCKS5 proxy requires a username and password, but none are configured.`
  - `HTTP proxy requires authentication (407): check the username and password`
  - `SOCKS5 proxy does not support UDP ASSOCIATE: UDP through it will not work. Check the proxy or set udp: direct / udp: block (details: --log-level debug).`

## JSON Lines

`--log-format json` (only for `run`) writes one JSON object per line, both to
the console and to the log file. Colors are never used for JSON.

Common fields:

- `time` — local time with milliseconds and UTC offset, for example
  `2026-12-26T12:00:00.000+03:00`;
- `level` — uppercase `DEBUG`, `INFO`, `WARNING`, `ERROR`;
- `source` — `pbr`, `engine`, `conn` (`check` does not produce JSON);
- `event` — `log` for ordinary records or `connection` for connection records;
- `msg` — message text.

Connection records add `process`, `pid`, `proto` (`TCP` or `UDP`),
`destination`, `port`, `route` (short route label), and `route_raw` (the raw
engine route string).

Folded records add `count` (only when greater than 1).

Example:

```json
{"destination":"example.com (1.2.3.4)","event":"connection","level":"INFO","msg":"chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080","pid":42,"port":443,"process":"chrome.exe","proto":"TCP","route":"proxy SOCKS5://127.0.0.1:1080","route_raw":"Proxy SOCKS5://127.0.0.1:1080","source":"conn","time":"2026-12-26T12:00:00.000+03:00"}
{"count":3,"event":"log","level":"WARNING","msg":"SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration.","source":"engine","time":"2026-12-26T12:00:02.000+03:00"}
```

## Colors and log files

- Colors are applied only to the level tag, only on an interactive console
  during `run`, and only in text format.
- Colors are disabled by `--no-color`, by a non-empty `NO_COLOR` environment
  variable, when output is redirected or piped, for JSON, and for `check` (whose
  output is always plain).
- `log_file` / `--log-file` mirror records to a file in the selected format
  (text or JSON) without colors. Parent directories are created and the file is
  appended to; existing content is not erased.
- An empty `--log-file` value (`--log-file=`) disables file logging for that run
  even when `log_file` is set in the configuration.

## `run` versus `check`

- `check` output always uses source `check` and plain text. It does not apply
  `log_level`, `log_file`, or `--log-format` to its output; the configured
  `log_level` value is still validated as part of the configuration.
- `check` rejects logging flags with
  `Error: logging options (--log-*) apply only to run` and exit code 1.
- `--no-color` is accepted for `check` for compatibility, but `check` output is
  always plain.
- `check` prints records at INFO level only; there is no verbose or JSON mode for
  `check`. For a detailed engine log, use
  `pbr.exe run -c pbr.yaml --log-level debug`.

Flags summary:

| Flag | Used by | Effect |
|---|---|---|
| `--log-level <level>` | run | Overrides `log_level`. |
| `--log-file <path>` | run | Overrides `log_file`; empty value disables the file. |
| `--log-format <text\|json>` | run | Text (default) or JSON Lines. |
| `--log-all-connections` | run | Every connection at INFO (alias: `--log-connections`). |
| `--no-color` | run, check | Disables colors (accepted for `check`). |

If connections seem to be missing from the log, see
[Troubleshooting](troubleshooting.md#connections-are-missing-from-the-log).
