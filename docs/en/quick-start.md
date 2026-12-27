[← Back to README](../../README.md) · English | [Русский](../ru/quick-start.md)

# Quick Start

`pbr` is a small command-line wrapper around the **ProxyBridge 4.4.0** engine for
Windows. One `pbr.exe` and one YAML file: it redirects Windows traffic through
your SOCKS5 or HTTP proxies, or lets it go direct or blocks it according to
ordered rules, without a GUI, a Windows service, or an installer.

`pbr` is **not** a VPN and **not** a proxy server. It does not encrypt, decrypt,
or inspect TLS, and it does not provide a proxy of its own: it routes connections
through proxies you already have. It is an independent project, is **not** an
official InterceptSuite product, and is not affiliated with or endorsed by
InterceptSuite.

## What you need

- **`pbr.exe`** for Windows 10 or 11 x64. Download it from
  [GitHub Releases](https://github.com/zxcursedzxc0721/pbr/releases/latest), or
  [build it from source](building.md).
- **An existing proxy** that is already running and reachable: SOCKS5
  (`socks5://`, `socks5h://`) or HTTP CONNECT (`http://`). The example
  configuration expects a local SOCKS5 proxy at `127.0.0.1:1080`.
- **`pbr.yaml`** — start by copying
  [`config.example.yaml`](../../config.example.yaml) and editing it for your
  setup.
- **Administrator rights for `run`.** `run` needs an elevated terminal because
  WinDivert intercepts traffic at the kernel level. `check` does not need
  administrator rights.

## Quick start

1. **Download `pbr.exe`** from
   [GitHub Releases](https://github.com/zxcursedzxc0721/pbr/releases/latest) and
   put it in a folder of your choice. Make sure your proxy is running.

2. **Create `pbr.yaml`.** Copy
   [`config.example.yaml`](../../config.example.yaml) to `pbr.yaml` next to
   `pbr.exe` (or pass its path with `-c`) and edit the proxy URL, rules, and
   policies for your setup. See [Configuration](configuration.md),
   [Proxies](proxies.md), and [Rules](rules.md).

3. **Validate the configuration and probe the proxy without interception**
   (no administrator rights needed):

   ```powershell
   .\pbr.exe check -c pbr.yaml
   ```

   Exit code `0` means everything is ready; `3` means a proxy failed the check
   (details are printed); `1` means an argument or configuration error. `check`
   does not load WinDivert and does not change network traffic.

4. **Open a terminal as administrator** (Win+X, then Terminal (Admin)) and run:

   ```powershell
   .\pbr.exe run -c pbr.yaml
   ```

   Startup prints the compiled rules, then connection records such as:

   ```text
   [INFO] [2026-12-26 12:00:00] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
   ```

5. **Stop with Ctrl+C.** `pbr` waits for the engine to stop and releases
   WinDivert. Configuration changes are picked up only after a restart; there is
   no hot reload.

## Default configuration lookup

If the configuration file is named `pbr.yaml` and is located next to `pbr.exe`
or in the current directory, `-c` can be omitted:

```powershell
.\pbr.exe
.\pbr.exe check
```

The lookup order is `pbr.yaml` next to `pbr.exe` first, then `pbr.yaml` in the
current working directory. The configuration path can also be passed as a
positional argument: `pbr.exe pbr.yaml` or `pbr.exe check pbr.yaml`.

## Do not run alongside ProxyBridge

Do not run `pbr` together with the installed `ProxyBridgeSvc` service or the GUI
ProxyBridge application. Two WinDivert interceptors interfere with each other.
Stop the service first (as administrator) or disable its automatic start:

```powershell
sc stop ProxyBridgeSvc
sc config ProxyBridgeSvc start= demand
```

Also remember that only one `pbr` instance can run per machine; a second
instance exits with code `2`.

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
argument error (`Error: logging options (--log-*) apply only to run`). `--target`
applies only to `check` and is rejected for `run` (`Error: --target applies only
to the check command`).

`pbr.exe version` prints:

```text
pbr 1.0.0 (engine ProxyBridgeCore 4.4.0, embedded)
```

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | Argument or configuration error. |
| 2 | Missing administrator rights, driver/engine error, startup failure, or `pbr` is already running. |
| 3 | `check` failed (a proxy is unreachable or does not support required UDP). |

`check` prints the compiled engine rules and probes every configured proxy. If
`proxies` is empty, it prints
`Proxy check: no proxies configured, nothing to check.` and `Check passed.` and
exits with code 0.

## Next steps

- [Proxies](proxies.md) — URL schemes, credentials, timeouts, and UDP support.
- [Rules](rules.md) — how traffic is matched and routed.
- [Configuration](configuration.md) — every field, ready-made full templates,
  and configuration errors.
- [Logging](logging.md) — levels, record format, folding, and JSON Lines.
- [Troubleshooting](troubleshooting.md) — what to do when something fails.
- [How it works](how-it-works.md) — architecture and runtime extraction.
- [Building](building.md) — build from source.
- [Contributing](contributing.md) and [Licenses](licenses.md).
