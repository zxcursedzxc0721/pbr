//go:build windows

// Package engine loads the embedded ProxyBridgeCore.dll (WinDivert-based
// ProxyBridge engine), feeds it proxies and rules through its C API and
// exposes its log and connection callbacks as Go functions.
package engine

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"pbr/assets"
)

// ProxySpec is a proxy configuration for ProxyBridge_AddProxyConfig.
type ProxySpec struct {
	Name      string
	Host      string
	Port      int
	Username  string
	Password  string
	Type      uint32 // 0 = HTTP, 1 = SOCKS5
	RemoteDNS bool
}

// RuleSpec is a rule for ProxyBridge_AddRule.
type RuleSpec struct {
	Origin            string
	Process           string
	Hosts             string
	Ports             string
	Domains           string
	Protocol          uint32
	Action            uint32
	Proxy             string // proxy name when Action == proxy action (0)
	LocalhostViaProxy bool
}

// ConnEvent is one connection logged by the engine.
type ConnEvent struct {
	Process   string
	PID       uint32
	Dest      string
	Port      uint16
	ProxyInfo string
}

// Options configures Start.
type Options struct {
	Proxies            []ProxySpec
	Rules              []RuleSpec
	LogEveryConnection bool
	OnLog              func(line string)
	OnConn             func(ConnEvent)
}

// Engine is a running ProxyBridge engine instance.
type Engine struct {
	mu       sync.Mutex
	logs     []string
	onLog    func(string)
	onConn   func(ConnEvent)
	proxyIDs map[string]uint32
	procs    procs
	stopped  bool
}

// ---------------------------------------------------------------------------
// Active engine + C callbacks

var (
	activeMu sync.RWMutex
	active   *Engine

	logCallbackPtr  = syscall.NewCallback(logTrampoline)
	connCallbackPtr = syscall.NewCallback(connTrampoline)
)

func current() *Engine {
	activeMu.RLock()
	e := active
	activeMu.RUnlock()
	return e
}

func setActive(e *Engine) {
	activeMu.Lock()
	active = e
	activeMu.Unlock()
}

func cstr(p uintptr) string {
	if p == 0 {
		return ""
	}
	const maxLen = 8192
	base := unsafe.Pointer(p) // callback argument supplied by the C engine
	var b []byte
	for i := uintptr(0); i < maxLen; i++ {
		c := *(*byte)(unsafe.Add(base, i))
		if c == 0 {
			break
		}
		b = append(b, c)
	}
	return string(b)
}

func logTrampoline(msg uintptr) uintptr {
	line := cstr(msg)
	if e := current(); e != nil {
		e.recordLog(line)
	}
	return 0
}

func connTrampoline(procName, pid, destIP, destPort, proxyInfo uintptr) uintptr {
	e := current()
	if e == nil {
		return 0
	}
	e.mu.Lock()
	cb := e.onConn
	e.mu.Unlock()
	if cb != nil {
		cb(ConnEvent{
			Process:   cstr(procName),
			PID:       uint32(pid),
			Dest:      cstr(destIP),
			Port:      uint16(destPort),
			ProxyInfo: cstr(proxyInfo),
		})
	}
	return 0
}

func (e *Engine) recordLog(line string) {
	e.mu.Lock()
	e.logs = append(e.logs, line)
	if len(e.logs) > 200 {
		e.logs = append(e.logs[:0], e.logs[len(e.logs)-100:]...)
	}
	cb := e.onLog
	e.mu.Unlock()
	if cb != nil {
		cb(line)
	}
}

// LastLog returns the most recent raw engine log line.
func (e *Engine) LastLog() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.logs) == 0 {
		return ""
	}
	return e.logs[len(e.logs)-1]
}

// lastWinDivertFailure returns the newest "Failed to open WinDivert" line.
func (e *Engine) lastWinDivertFailure() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := len(e.logs) - 1; i >= 0; i-- {
		if strings.HasPrefix(e.logs[i], "Failed to open WinDivert") {
			return e.logs[i]
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// Asset extraction and DLL loading

type assetFile struct {
	name string
	data []byte
}

var embeddedFiles = []assetFile{
	{"ProxyBridgeCore.dll", assets.CoreDLL},
	{"WinDivert.dll", assets.WinDivertDLL},
	{"WinDivert64.sys", assets.WinDivertSys},
}

func assetTag() string {
	h := sha256.New()
	for _, f := range embeddedFiles {
		h.Write(f.data)
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

func runtimeBases() []string {
	var bases []string
	if pd := os.Getenv("ProgramData"); pd != "" {
		bases = append(bases, filepath.Join(pd, "pbr", "runtime"))
	}
	if ld := os.Getenv("LOCALAPPDATA"); ld != "" {
		bases = append(bases, filepath.Join(ld, "pbr", "runtime"))
	}
	bases = append(bases, filepath.Join(os.TempDir(), "pbr", "runtime"))
	return bases
}

// ensureDir makes sure dir contains the embedded files with exact contents.
func ensureDir(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, f := range embeddedFiles {
		path := filepath.Join(dir, f.name)
		if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, f.data) {
			continue
		}
		tmp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
		if err := os.WriteFile(tmp, f.data, 0o644); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(tmp)
			// Someone may have replaced it concurrently with the right bytes.
			if existing, err2 := os.ReadFile(path); err2 == nil && bytes.Equal(existing, f.data) {
				continue
			}
			return err
		}
	}
	return nil
}

// extractAssets writes the embedded DLLs/driver to a content-addressed folder
// and returns its path. If the shared folder cannot be written (permissions,
// locked files), per-process or per-user fallbacks are tried.
func extractAssets() (string, error) {
	tag := assetTag()
	var errs []string
	for _, base := range runtimeBases() {
		candidates := []string{filepath.Join(base, tag)}
		for _, dir := range candidates {
			if err := ensureDir(dir); err == nil {
				return dir, nil
			} else {
				errs = append(errs, fmt.Sprintf("%s: %v", dir, err))
			}
		}
		// Locked/in-use shared folder: fall back to a unique directory.
		alt := filepath.Join(base, fmt.Sprintf("%s-%d", tag, os.Getpid()))
		if err := ensureDir(alt); err == nil {
			return alt, nil
		} else {
			errs = append(errs, fmt.Sprintf("%s: %v", alt, err))
		}
	}
	return "", errors.New(strings.Join(errs, "; "))
}

func loadCore(dir string) (uintptr, error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	setDllDirectory := kernel32.NewProc("SetDllDirectoryW")
	loadLibraryEx := kernel32.NewProc("LoadLibraryExW")

	dirPtr, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	_, _, _ = setDllDirectory.Call(uintptr(unsafe.Pointer(dirPtr)))
	runtime.KeepAlive(dirPtr)

	corePath := filepath.Join(dir, "ProxyBridgeCore.dll")
	pathPtr, err := syscall.UTF16PtrFromString(corePath)
	if err != nil {
		return 0, err
	}
	const loadWithAlteredSearchPath = 0x00000008
	h, _, callErr := loadLibraryEx.Call(uintptr(unsafe.Pointer(pathPtr)), 0, loadWithAlteredSearchPath)
	runtime.KeepAlive(pathPtr)
	if h == 0 {
		return 0, fmt.Errorf("failed to load %s: %v", corePath, callErr)
	}
	return h, nil
}

type procs struct {
	addProxyConfig        uintptr
	addRule               uintptr
	setLogCallback        uintptr
	setConnectionCallback uintptr
	setLogEveryConnection uintptr
	start                 uintptr
	stop                  uintptr
}

func bindProcs(module uintptr) (procs, error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	getProcAddress := kernel32.NewProc("GetProcAddress")
	var p procs
	type export struct {
		name string
		dst  *uintptr
	}
	need := []export{
		{"ProxyBridge_AddProxyConfig", &p.addProxyConfig},
		{"ProxyBridge_AddRule", &p.addRule},
		{"ProxyBridge_SetLogCallback", &p.setLogCallback},
		{"ProxyBridge_SetConnectionCallback", &p.setConnectionCallback},
		{"ProxyBridge_SetLogEveryConnection", &p.setLogEveryConnection},
		{"ProxyBridge_Start", &p.start},
		{"ProxyBridge_Stop", &p.stop},
	}
	for _, n := range need {
		namePtr, err := syscall.BytePtrFromString(n.name)
		if err != nil {
			return p, err
		}
		addr, _, _ := getProcAddress.Call(module, uintptr(unsafe.Pointer(namePtr)))
		runtime.KeepAlive(namePtr)
		if addr == 0 {
			return p, fmt.Errorf("function %s is missing in ProxyBridgeCore.dll (incompatible engine version)", n.name)
		}
		*n.dst = addr
	}
	return p, nil
}

func boolUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

// byteArg returns a C string pointer argument (0 for the empty string).
func byteArg(s string) (uintptr, *byte, error) {
	if s == "" {
		return 0, nil, nil
	}
	p, err := syscall.BytePtrFromString(s)
	if err != nil {
		return 0, nil, err
	}
	return uintptr(unsafe.Pointer(p)), p, nil
}

// ---------------------------------------------------------------------------
// Start / Stop

// Start loads the engine, registers proxies and rules and starts packet
// interception. On failure it returns an error with an explanation.
func Start(opts Options) (*Engine, error) {
	e := &Engine{
		onLog:    opts.OnLog,
		onConn:   opts.OnConn,
		proxyIDs: make(map[string]uint32),
	}

	dir, err := extractAssets()
	if err != nil {
		return nil, fmt.Errorf("failed to prepare embedded engine files: %v", err)
	}
	module, err := loadCore(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to load the ProxyBridge engine: %v", err)
	}
	p, err := bindProcs(module)
	if err != nil {
		return nil, fmt.Errorf("failed to load the ProxyBridge engine: %v", err)
	}
	e.procs = p
	setActive(e)

	// Callbacks must be installed before adding configs so that early engine
	// messages (e.g. hostname resolution failure) reach our log buffer.
	_, _, _ = syscall.SyscallN(p.setLogCallback, logCallbackPtr)
	_, _, _ = syscall.SyscallN(p.setConnectionCallback, connCallbackPtr)
	_, _, _ = syscall.SyscallN(p.setLogEveryConnection, boolUintptr(opts.LogEveryConnection))

	for _, ps := range opts.Proxies {
		ipArg, ipPtr, err := byteArg(ps.Host)
		if err != nil {
			return nil, fmt.Errorf("proxy %q: invalid address: %v", ps.Name, err)
		}
		userArg, userPtr, err := byteArg(ps.Username)
		if err != nil {
			return nil, fmt.Errorf("proxy %q: invalid username: %v", ps.Name, err)
		}
		passArg, passPtr, err := byteArg(ps.Password)
		if err != nil {
			return nil, fmt.Errorf("proxy %q: invalid password: %v", ps.Name, err)
		}
		id, _, _ := syscall.SyscallN(p.addProxyConfig,
			uintptr(ps.Type),
			ipArg,
			uintptr(uint16(ps.Port)),
			userArg,
			passArg,
			boolUintptr(ps.RemoteDNS),
		)
		runtime.KeepAlive(ipPtr)
		runtime.KeepAlive(userPtr)
		runtime.KeepAlive(passPtr)
		if id == 0 {
			detail := e.LastLog()
			if detail == "" {
				detail = "the engine rejected the proxy settings"
			}
			return nil, fmt.Errorf("failed to add proxy %q (%s:%d): %s. Check the address and DNS availability", ps.Name, ps.Host, ps.Port, translateAddProxyError(detail))
		}
		e.proxyIDs[ps.Name] = uint32(id)
	}

	for _, rs := range opts.Rules {
		procArg, procPtr, err := byteArg(rs.Process)
		if err != nil {
			return nil, fmt.Errorf("rule [%s]: invalid process name: %v", rs.Origin, err)
		}
		hostsArg, hostsPtr, err := byteArg(rs.Hosts)
		if err != nil {
			return nil, fmt.Errorf("rule [%s]: invalid addresses: %v", rs.Origin, err)
		}
		portsArg, portsPtr, err := byteArg(rs.Ports)
		if err != nil {
			return nil, fmt.Errorf("rule [%s]: invalid ports: %v", rs.Origin, err)
		}
		domainsArg, domainsPtr, err := byteArg(rs.Domains)
		if err != nil {
			return nil, fmt.Errorf("rule [%s]: invalid domains: %v", rs.Origin, err)
		}
		var proxyID uint32
		if rs.Action == 0 { // proxy action
			id, ok := e.proxyIDs[rs.Proxy]
			if !ok {
				return nil, fmt.Errorf("rule [%s]: proxy %q was not added", rs.Origin, rs.Proxy)
			}
			proxyID = id
		}
		ruleID, _, _ := syscall.SyscallN(p.addRule,
			procArg,
			hostsArg,
			portsArg,
			domainsArg,
			uintptr(rs.Protocol),
			uintptr(rs.Action),
			uintptr(proxyID),
			boolUintptr(rs.LocalhostViaProxy),
		)
		runtime.KeepAlive(procPtr)
		runtime.KeepAlive(hostsPtr)
		runtime.KeepAlive(portsPtr)
		runtime.KeepAlive(domainsPtr)
		if ruleID == 0 {
			return nil, fmt.Errorf("the engine rejected rule [%s]", rs.Origin)
		}
	}

	ok, _, _ := syscall.SyscallN(p.start)
	if ok == 0 {
		// Start may leave helper threads running when WinDivertOpen fails.
		// Stop joins them; errors are irrelevant here.
		_, _, _ = syscall.SyscallN(p.stop)
		wdLine := e.lastWinDivertFailure()
		if wdLine != "" {
			return nil, errors.New(ExplainStartFailure(wdLine))
		}
		return nil, errors.New("failed to start the ProxyBridge engine. Run pbr.exe as administrator; check that antivirus does not block WinDivert and that the ProxyBridgeSvc service is not running")
	}
	return e, nil
}

// Stop stops interception and waits for engine threads. Safe to call once;
// repeated calls are no-ops.
func (e *Engine) Stop() {
	if e == nil {
		return
	}
	e.mu.Lock()
	if e.stopped {
		e.mu.Unlock()
		return
	}
	e.stopped = true
	e.mu.Unlock()
	_, _, _ = syscall.SyscallN(e.procs.stop)
}

// translateAddProxyError turns a raw engine line into a short hint.
func translateAddProxyError(detail string) string {
	if strings.Contains(detail, "Failed to resolve hostname") {
		return "failed to resolve the proxy hostname to an IPv4 address (" + detail + ")"
	}
	if strings.Contains(detail, "No IPv4 address found") {
		return "the proxy has no IPv4 address"
	}
	return detail
}

// ExplainStartFailure converts the engine's "Failed to open WinDivert (...)"
// line into an explanation with troubleshooting hints.
func ExplainStartFailure(raw string) string {
	code := -1
	if i := strings.Index(raw, "Failed to open WinDivert ("); i >= 0 {
		rest := raw[i+len("Failed to open WinDivert ("):]
		if j := strings.IndexByte(rest, ')'); j > 0 {
			if n, err := strconv.Atoi(rest[:j]); err == nil {
				code = n
			}
		}
	}
	var reason string
	switch code {
	case 2:
		reason = "WinDivert64.sys was not found (it may have been removed or quarantined by antivirus). Add the %ProgramData%\\pbr\\runtime folder to your antivirus exclusions and try again."
	case 5:
		reason = "access denied. Run pbr.exe as administrator (Win+X, then Terminal (Admin)). If you are already running as administrator, check whether antivirus or a security policy blocks the driver."
	case 577:
		reason = "the digital signature check for WinDivert64.sys failed. Delete the %ProgramData%\\pbr\\runtime folder and run pbr.exe again."
	case 1058:
		reason = "the WinDivert driver service is disabled (often left over from another program or the ProxyBridge service). Delete the WinDivert service (sc delete WinDivert) or restart the computer and run pbr.exe again."
	case 1275:
		reason = "the WinDivert driver is blocked by Windows security policy or antivirus (vulnerable driver protection). Allow WinDivert64.sys in memory integrity / antivirus settings."
	default:
		reason = fmt.Sprintf("WinDivert failed to open (error code %d). Run pbr.exe as administrator, check antivirus exclusions for the %%ProgramData%%\\pbr\\runtime folder, and stop other programs that use WinDivert (for example the ProxyBridgeSvc service).", code)
	}
	return "failed to start the ProxyBridge engine\n" +
		"Reason: " + reason + "\n" +
		"Engine details: " + raw + "\n" +
		"If the ProxyBridgeSvc service is installed, stop it (as administrator: sc stop ProxyBridgeSvc): two WinDivert interceptors may interfere with each other."
}
