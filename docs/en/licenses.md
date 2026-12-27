[← Back to README](../../README.md) · English | [Русский](../ru/licenses.md)

# Licenses

## pbr

`pbr` source code is licensed under the **MIT License**. The full text is in
[LICENSE](../../LICENSE).

## Third-party components

`pbr.exe` embeds and redistributes the following unmodified third-party
binaries and statically links one Go module:

| Component | Files / module | License | Full text |
|---|---|---|---|
| ProxyBridge engine 4.4.0 | `ProxyBridgeCore.dll` | MIT, Copyright (c) 2025 Anof-cyber/InterceptSuite | [assets/LICENSE-ProxyBridge.txt](../../assets/LICENSE-ProxyBridge.txt) |
| WinDivert | `WinDivert.dll`, `WinDivert64.sys` | LGPLv3 / GPLv3 / GPLv2; `pbr` uses and redistributes them under **LGPLv3** | [assets/LICENSE-WinDivert.txt](../../assets/LICENSE-WinDivert.txt) |
| `gopkg.in/yaml.v3` | Go module (statically linked) | MIT / Apache-2.0 | [assets/LICENSE-yaml.v3.txt](../../assets/LICENSE-yaml.v3.txt) |
| Go standard library and runtime | compiled into `pbr.exe` | BSD 3-Clause | See the Go distribution |

Notes:

- `ProxyBridgeCore.dll` v4.4.0 is redistributed unmodified. Project:
  <https://github.com/InterceptSuite/ProxyBridge>.
- WinDivert files are redistributed unmodified, as shipped with ProxyBridge
  4.4.0, as dynamic libraries loaded at runtime; they are not statically linked
  into `pbr`. Project: <https://github.com/basil00/WinDivert>.
- `gopkg.in/yaml.v3` (v3.0.1) is dual-licensed: MIT for files ported from
  libyaml (Copyright (c) 2006-2011 Kirill Simonov) and Apache License 2.0 for
  the remaining files (Copyright (c) 2011-2019 Canonical Ltd).

## Independence

`pbr` is an independent project. It is **not** an official InterceptSuite
product and is not affiliated with or endorsed by InterceptSuite.

## See also

- [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) — third-party notices
  and license texts index.
- [LICENSE](../../LICENSE)
- [assets/LICENSE-ProxyBridge.txt](../../assets/LICENSE-ProxyBridge.txt)
- [assets/LICENSE-WinDivert.txt](../../assets/LICENSE-WinDivert.txt)
- [assets/LICENSE-yaml.v3.txt](../../assets/LICENSE-yaml.v3.txt)
- [How it works](how-it-works.md) — how the embedded components are used.
