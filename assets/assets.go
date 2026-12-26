// Package assets contains the unmodified ProxyBridge engine binaries
// (ProxyBridgeCore.dll, WinDivert.dll, WinDivert64.sys) embedded into pbr.exe.
package assets

import _ "embed"

// CoreDLL is ProxyBridgeCore.dll, the MIT-licensed ProxyBridge engine (v4.4.0).
//
//go:embed ProxyBridgeCore.dll
var CoreDLL []byte

// WinDivertDLL is WinDivert.dll (LGPLv3).
//
//go:embed WinDivert.dll
var WinDivertDLL []byte

// WinDivertSys is WinDivert64.sys (LGPLv3), the kernel driver.
//
//go:embed WinDivert64.sys
var WinDivertSys []byte

//go:embed LICENSE-ProxyBridge.txt
var LicenseProxyBridge string

//go:embed LICENSE-WinDivert.txt
var LicenseWinDivert string
