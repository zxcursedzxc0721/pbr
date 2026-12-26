package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"pbr/internal/engine"
	"pbr/internal/logx"
)

// ---------------------------------------------------------------------------
// Asynchronous event pipeline (engine callbacks -> buffered channel -> logger).
// Engine callbacks run on engine threads and must never block or panic.

type event struct {
	conn *engine.ConnEvent
	line string
}

type eventLoop struct {
	lg      *logx.Logger
	ch      chan event
	done    chan struct{}
	wg      sync.WaitGroup
	closed  atomic.Bool
	dropped atomic.Int64
	tr      *logTranslator

	// debugDedup is enabled when the logger runs at debug level. Repeated
	// connection events from the same client to the same destination are
	// then logged only once.
	debugDedup bool
	seen       map[string]struct{}
}

func newEventLoop(lg *logx.Logger, udpNeeded bool) *eventLoop {
	l := &eventLoop{
		lg:         lg,
		ch:         make(chan event, 4096),
		done:       make(chan struct{}),
		tr:         &logTranslator{lg: lg, udpNeeded: udpNeeded},
		debugDedup: lg.Enabled(logx.Debug),
		seen:       make(map[string]struct{}),
	}
	l.wg.Add(1)
	go l.run()
	return l
}

func (l *eventLoop) emit(ev event) {
	if l.closed.Load() {
		return
	}
	select {
	case l.ch <- ev:
	default:
		l.dropped.Add(1)
	}
}

func (l *eventLoop) emitLog(line string) {
	l.emit(event{line: line})
}

func (l *eventLoop) emitConn(ev engine.ConnEvent) {
	l.emit(event{conn: &ev})
}

func (l *eventLoop) run() {
	defer l.wg.Done()
	for {
		select {
		case ev := <-l.ch:
			l.handle(ev)
		case <-l.done:
			// Drain what is already queued, then exit.
			for {
				select {
				case ev := <-l.ch:
					l.handle(ev)
				default:
					return
				}
			}
		}
	}
}

func (l *eventLoop) handle(ev event) {
	if ev.conn != nil {
		l.handleConn(*ev.conn)
		return
	}
	l.tr.handle(ev.line)
}

func (l *eventLoop) stop() {
	if l.closed.Swap(true) {
		return
	}
	close(l.done)
	l.wg.Wait()
}

// handleConn renders one routed connection.
func (l *eventLoop) handleConn(ev engine.ConnEvent) {
	proc := strings.TrimSpace(ev.Process)
	if proc == "" {
		proc = "unknown process"
	}
	proto := "TCP"
	if strings.HasSuffix(strings.TrimSpace(ev.ProxyInfo), "(UDP)") {
		proto = "UDP"
	}
	if l.debugDedup {
		key := fmt.Sprintf("%s\x00%d\x00%s\x00%s\x00%d", proc, ev.PID, proto, ev.Dest, ev.Port)
		if _, ok := l.seen[key]; ok {
			return
		}
		l.seen[key] = struct{}{}
	}
	route := translateProxyInfo(ev.ProxyInfo)
	dest := formatDest(ev.Dest, ev.Port)
	msg := fmt.Sprintf("%s (%d) %s %s -> %s", proc, ev.PID, proto, dest, route)
	l.lg.Connection(msg,
		logx.Field{Key: "process", Value: proc},
		logx.Field{Key: "pid", Value: ev.PID},
		logx.Field{Key: "proto", Value: proto},
		logx.Field{Key: "destination", Value: ev.Dest},
		logx.Field{Key: "port", Value: ev.Port},
		logx.Field{Key: "route", Value: route},
		logx.Field{Key: "route_raw", Value: ev.ProxyInfo},
	)
}

// translateProxyInfo converts the engine's proxy_info into a short English
// route label.
func translateProxyInfo(info string) string {
	s := strings.TrimSpace(info)
	udp := false
	if strings.HasSuffix(s, "(UDP)") {
		udp = true
		s = strings.TrimSpace(strings.TrimSuffix(s, "(UDP)"))
	}
	var out string
	switch {
	case s == "":
		out = "unknown"
	case s == "Direct":
		out = "direct"
	case s == "Blocked":
		out = "blocked"
	case s == "Proxy":
		out = "proxy"
	case strings.HasPrefix(s, "Proxy "):
		out = "proxy " + strings.TrimPrefix(s, "Proxy ")
	default:
		out = s
	}
	if udp {
		out += " (UDP)"
	}
	return out
}

// formatDest appends the port to the destination reported by the engine.
// The engine passes "domain (ip)" when it knows the hostname, or a bare IP.
func formatDest(dest string, port uint16) string {
	d := strings.TrimSpace(dest)
	if d == "" {
		d = "?"
	}
	p := strconv.Itoa(int(port))
	if ip := net.ParseIP(d); ip != nil && ip.To4() == nil {
		return "[" + d + "]:" + p
	}
	// Bare IPv6 literal (or engine format without brackets).
	if strings.Count(d, ":") >= 2 && !strings.Contains(d, "(") && !strings.HasPrefix(d, "[") {
		return "[" + d + "]:" + p
	}
	return d + ":" + p
}

// ---------------------------------------------------------------------------
// Engine log translation

type logTranslator struct {
	lg        *logx.Logger
	udpNeeded bool // true if some rule/policy actually sends UDP through SOCKS5
}

var engineNoisePrefixes = []string{
	"Added proxy config ID",
	"Added proxy chain ID",
	"Edited proxy",
	"Deleted proxy",
	"Added rule ID",
	"Updated rule",
	"Moved rule",
	"Enabled rule",
	"Disabled rule",
	"Deleted rule",
	"ProxyBridge started",
	"Local relay:",
	"Local proxy listening",
	"Local proxy IPv6 listening",
	"UDP relay listening",
	"Proxy config ID",
	"Rule:",
	"No rules configured",
	"Warning: No proxy configs",
	"ProxyBridge stopped",
	"Connection logs cleared",
	"ProxyBridge enabled",
	"ProxyBridge paused",
	"Resolved ",
	"SOCKS5: Authentication successful",
	"Stop:",
}

func (t *logTranslator) handle(raw string) {
	line := strings.TrimRight(raw, "\r\n")
	if strings.TrimSpace(line) == "" {
		return
	}
	debugRaw := func() {
		t.lg.LogFrom(logx.SourceEngine, logx.Debug, logx.EventLog, line)
	}
	warn := func(msg string) {
		t.lg.LogFrom(logx.SourceEngine, logx.Warn, logx.EventLog, msg)
	}
	fail := func(msg string) {
		t.lg.LogFrom(logx.SourceEngine, logx.Error, logx.EventLog, msg)
	}

	// Start failure is reported by Start() with a full explanation.
	if strings.HasPrefix(line, "Failed to open WinDivert") {
		debugRaw()
		return
	}
	for _, p := range engineNoisePrefixes {
		if strings.HasPrefix(line, p) {
			debugRaw()
			return
		}
	}

	switch {
	case strings.HasPrefix(line, "Windows Firewall: added"):
		t.lg.LogFrom(logx.SourceEngine, logx.Info, logx.EventLog,
			"Windows Firewall: added an inbound allow rule for pbr.exe.")
	case strings.HasPrefix(line, "Windows Firewall: could not add"):
		warn("Windows Firewall: could not add an inbound allow rule (not critical).")
	case strings.Contains(line, "UDP ASSOCIATE") && strings.Contains(line, "failed"):
		if !t.udpNeeded {
			// UDP is direct/blocked by policy, so a proxy without UDP support
			// is not a problem. The engine tries the check regardless.
			debugRaw()
			return
		}
		warn("SOCKS5 proxy does not support UDP ASSOCIATE: UDP through it will not work. " +
			"Check the proxy or set udp: direct / udp: block (details: --log-level debug).")
	case strings.Contains(line, "SOCKS5: Authentication failed"):
		warn("SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration.")
	case strings.Contains(line, "SOCKS5: Server requires authentication"):
		warn("SOCKS5 proxy requires a username and password, but none are configured.")
	case strings.Contains(line, "SOCKS5: Unsupported auth method"):
		warn("SOCKS5 proxy requires an unsupported authentication method.")
	case strings.HasPrefix(line, "SOCKS5:") || strings.HasPrefix(line, "[SOCKS5]"):
		warn("SOCKS5: proxy handshake error - " + line)
	case strings.Contains(line, "HTTP: CONNECT failed with status"):
		warn("HTTP proxy rejected CONNECT - " + line)
	case strings.HasPrefix(line, "HTTP:"):
		warn("HTTP proxy: tunnel error - " + line)
	case strings.Contains(line, "[RELAY] No usable proxy"):
		fail("No usable proxy for connection - " + line)
	case strings.Contains(line, "[RELAY] Failed to connect to proxy"):
		warn("Failed to connect to proxy - " + line)
	case strings.Contains(line, "[RELAY]"):
		warn("Relay error - " + line)
	case strings.Contains(line, "Packet capture keeps failing"):
		fail("Packet capture keeps failing - traffic is not being redirected. " +
			"Restart pbr.exe (details: --log-level debug).")
	case strings.HasPrefix(line, "Listen failed"), strings.HasPrefix(line, "Bind failed"),
		strings.HasPrefix(line, "Socket creation failed"), strings.HasPrefix(line, "WSAStartup failed"),
		strings.HasPrefix(line, "Memory allocation failed"):
		fail("Engine error: " + line)
	default:
		debugRaw()
	}
}
