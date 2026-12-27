<p align="center">
  <img src="docs/banner-en.png" alt="pbr - not a VPN, not a proxy server, just your rules" width="100%">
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

`pbr` is a command-line traffic router for Windows. It sends connections of chosen
applications through your existing SOCKS5 or HTTP proxy, lets them go direct, or
blocks them — according to simple YAML rules.

> **`pbr` is not a VPN and not a proxy server.** It does not provide a proxy of its
> own and does not change your IP address by itself. You need an existing SOCKS5,
> SOCKS5H or HTTP CONNECT proxy; `pbr` decides which Windows traffic uses it, which
> goes direct, and which is blocked.

## What you need

- Windows 10 or 11 x64.
- `pbr.exe` from the [latest release](https://github.com/zxcursedzxc0721/pbr/releases/latest).
- A running SOCKS5 (`socks5://`, `socks5h://`) or HTTP CONNECT (`http://`) proxy.
- A YAML configuration file. Start by copying [`config.example.yaml`](config.example.yaml)
  to `pbr.yaml`.

## What you can do

- Send **only selected applications** through the proxy; everything else goes direct.
- Route **all traffic** through the proxy, with direct exceptions for individual apps,
  domains or IP ranges.
- **Block** an application or a site while the rest keeps working.
- Configure **several proxies** and choose which rule uses which proxy.

## Quick start

1. Download `pbr.exe` from [Releases](https://github.com/zxcursedzxc0721/pbr/releases/latest)
   and put it in any folder, for example `C:\pbr\pbr.exe`.
2. Copy `config.example.yaml` to `pbr.yaml` next to `pbr.exe` and edit it: set your
   proxy URL and the applications or traffic you want to route. Every field is
   explained in the [Configuration Reference](docs/en/configuration.md).
3. Check the configuration and probe the proxy — **without interception and without
   administrator rights**:

   ```powershell
   .\pbr.exe check -c pbr.yaml
   ```

   Exit code `0` means everything is ready; `3` means a proxy check failed;
   `1` means an argument or configuration error.
4. Open a terminal **as administrator** and run:

   ```powershell
   .\pbr.exe run -c pbr.yaml
   ```

   Startup prints the compiled rules, then connection records. Stop with **Ctrl+C**.

If the file is named `pbr.yaml` and is next to `pbr.exe` or in the current directory,
`-c` can be omitted: use `.\pbr.exe` or `.\pbr.exe check`.

## Navigation

| Section | What is inside |
|---|---|
| [Quick Start](docs/en/quick-start.md) | All commands and flags, exit codes, first launch and stop |
| [Proxy Setup](docs/en/proxies.md) | SOCKS5, SOCKS5H, HTTP CONNECT, authentication, UDP, timeouts |
| [Routing Rules](docs/en/rules.md) | Matching by process, domain, IP, port and protocol; rule order and examples |
| [Configuration Reference](docs/en/configuration.md) | Every `engine`, `proxies` and `rules` parameter, with complete templates |
| [Logging](docs/en/logging.md) | Levels, text and JSON Lines, folding duplicates, log files, debug mode |
| [Troubleshooting / FAQ](docs/en/troubleshooting.md) | Common errors and fixes: unavailable proxy, domains, UDP, WinDivert, firewall, `ProxyBridgeSvc` conflict |
| [How It Works](docs/en/how-it-works.md) | Request path, embedded engine and WinDivert, runtime extraction, firewall rule |
| [Building from Source](docs/en/building.md) | `build.ps1`, tests, manual cross-compilation and CI release |
| [Contributing](docs/en/contributing.md) | Reporting issues and pull requests |
| [License & Third-Party Notices](docs/en/licenses.md) | Licenses of `pbr` and bundled components |

## Important notes

- **`run` needs administrator rights.** `check` does not require them and never
  intercepts traffic.
- **Do not run `pbr` together with the `ProxyBridgeSvc` service or the GUI ProxyBridge
  application.** Two WinDivert interceptors interfere with each other. Stop the
  service first (as administrator: `sc stop ProxyBridgeSvc`) or disable its automatic
  start (`sc config ProxyBridgeSvc start= demand`).
- **Antivirus may flag WinDivert.** The engine is extracted to
  `%ProgramData%\pbr\runtime\<hash>` (with per-user fallbacks) and includes the
  WinDivert driver. If it is blocked, add that folder to your antivirus exclusions.
  The engine also adds a Windows Firewall inbound allow rule for `pbr.exe`.
- One configuration per run; hot reload is not supported. Stop with Ctrl+C and restart
  after editing `pbr.yaml`.

## License

`pbr` is released under the MIT License. See [LICENSE](LICENSE),
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and
[License & Third-Party Notices](docs/en/licenses.md).
