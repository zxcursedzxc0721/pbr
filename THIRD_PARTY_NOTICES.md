# Third-party notices

`pbr.exe` embeds the following unmodified third-party binaries. They are
extracted at runtime to `%ProgramData%\pbr\runtime\<hash>` (or a per-user
fallback directory) and loaded from there.

## ProxyBridge (engine)

- Files: `ProxyBridgeCore.dll` (version 4.4.0)
- Project: https://github.com/InterceptSuite/ProxyBridge
- Copyright: Copyright (c) 2025 Anof-cyber/InterceptSuite
- License: MIT
- Full license text: [`assets/LICENSE-ProxyBridge.txt`](assets/LICENSE-ProxyBridge.txt)

`ProxyBridgeCore.dll` is redistributed unmodified. The pbr source code is a
separate command-line wrapper that calls the public C API exported by the DLL
(`ProxyBridge_AddProxyConfig`, `ProxyBridge_AddRule`, `ProxyBridge_Start`,
`ProxyBridge_Stop`, logging callbacks, etc.). pbr is not an official
InterceptSuite product and is not endorsed by it.

## WinDivert

- Files: `WinDivert.dll`, `WinDivert64.sys`
- Project: https://github.com/basil00/WinDivert
- License: dual-licensed under LGPLv3 or GPLv2 at your choice; pbr uses and
  redistributes these files under the **GNU Lesser General Public License
  version 3** (LGPLv3).
- Full license texts (LGPLv3, GPLv3, GPLv2): [`assets/LICENSE-WinDivert.txt`](assets/LICENSE-WinDivert.txt)

The WinDivert files are redistributed unmodified (as shipped with
ProxyBridge 4.4.0) as dynamic libraries loaded at runtime; they are not
statically linked into pbr. pbr itself does not modify WinDivert.

## Go dependencies

The pbr executable statically links the following Go module:

- `gopkg.in/yaml.v3` (v3.0.1) — dual-licensed: MIT (files ported from libyaml,
  Copyright (c) 2006-2011 Kirill Simonov) and Apache License 2.0 (remaining
  files, Copyright (c) 2011-2019 Canonical Ltd). Full text:
  [`assets/LICENSE-yaml.v3.txt`](assets/LICENSE-yaml.v3.txt).

(Go's standard library and runtime are distributed under the BSD 3-Clause
License.)

## License texts

- pbr: [`LICENSE`](LICENSE)
- ProxyBridge (MIT): [`assets/LICENSE-ProxyBridge.txt`](assets/LICENSE-ProxyBridge.txt)
- WinDivert (LGPLv3/GPLv3/GPLv2): [`assets/LICENSE-WinDivert.txt`](assets/LICENSE-WinDivert.txt)
- gopkg.in/yaml.v3 (MIT/Apache-2.0): [`assets/LICENSE-yaml.v3.txt`](assets/LICENSE-yaml.v3.txt)
