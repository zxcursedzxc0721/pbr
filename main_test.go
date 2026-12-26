package main

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"pbr/internal/config"
	"pbr/internal/engine"
	"pbr/internal/logx"
)

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"-c", "pbr.yaml"})
	if err != nil || !o.configSet || o.configPath != "pbr.yaml" || o.command != "" {
		t.Fatalf("basic: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"run", "-c", "pbr.yaml", "--log-level=DEBUG", "--log-format", "json", "--log-all-connections", "--no-color"})
	if err != nil {
		t.Fatal(err)
	}
	if o.command != "run" || o.configPath != "pbr.yaml" || o.logLevel != "debug" || !o.logLevelSet ||
		o.logFormat != "json" || !o.logAllConnections || !o.noColor {
		t.Fatalf("run flags: %+v", o)
	}
	o, err = parseArgs([]string{"run", "-c", "a.yaml", "--log-level", "warning"})
	if err != nil || o.logLevel != "warning" || !o.logLevelSet {
		t.Fatalf("warning level: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"check", "my.yaml", "--target", "1.1.1.1:443"})
	if err != nil || o.command != "check" || o.configPath != "my.yaml" || o.target != "1.1.1.1:443" || !o.targetSet {
		t.Fatalf("check: %+v, err=%v", o, err)
	}
	// Command may come after the config flag; positional path may follow the command.
	o, err = parseArgs([]string{"-c", "a.yaml", "run"})
	if err != nil || o.command != "run" || o.configPath != "a.yaml" {
		t.Fatalf("order: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"run", "a.yaml"})
	if err != nil || o.command != "run" || o.configPath != "a.yaml" {
		t.Fatalf("positional after command: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"version"})
	if err != nil || o.command != "version" {
		t.Fatalf("version: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"--version"})
	if err != nil || !o.version {
		t.Fatalf("--version: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"--help"})
	if err != nil || !o.help {
		t.Fatalf("--help: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"run", "-c", "a.yaml", "--log-file="})
	if err != nil || !o.logFileSet || o.logFile != "" {
		t.Fatalf("empty log file override: %+v, err=%v", o, err)
	}
	o, err = parseArgs([]string{"--", "-weird-name.yaml"})
	if err != nil || o.configPath != "-weird-name.yaml" {
		t.Fatalf("double dash: %+v, err=%v", o, err)
	}

	bad := [][]string{
		{"--unknown"},
		{"-c"},
		{"--log-level", "trace"},
		{"--log-level", "warn"},
		{"--log-format", "xml"},
		{"-c", "a.yaml", "extra.yaml"},
		{"-c", "a.yaml", "--no-color=1"},
		{"--log-all-connections=yes"},
		{"--target"},
	}
	for _, args := range bad {
		if _, err := parseArgs(args); err == nil {
			t.Fatalf("parseArgs(%v) should fail", args)
		}
	}
	// Flag/command applicability (e.g. --target with run) is validated in runCLI.
}

func TestRunCLIRejectsMismatchedFlags(t *testing.T) {
	// runCLI with invalid flag combos returns config error before touching files.
	if code := runCLI([]string{"check", "--log-level", "debug"}); code != exitConfig {
		t.Fatalf("check + --log-level code = %d, want %d", code, exitConfig)
	}
	if code := runCLI([]string{"--target", "example.com:443"}); code != exitConfig {
		t.Fatalf("run + --target code = %d, want %d", code, exitConfig)
	}
	if code := runCLI([]string{"--log-level", "nope"}); code != exitConfig {
		t.Fatalf("bad log level code = %d", code)
	}
	if code := runCLI([]string{"version"}); code != exitOK {
		t.Fatalf("version code = %d", code)
	}
}

func TestTranslateProxyInfo(t *testing.T) {
	cases := map[string]string{
		"Direct":                              "direct",
		"Blocked":                             "blocked",
		"Proxy SOCKS5://127.0.0.1:1080":       "proxy SOCKS5://127.0.0.1:1080",
		"Proxy HTTP://proxy.local:3128":       "proxy HTTP://proxy.local:3128",
		"Proxy main":                          "proxy main",
		"Direct (UDP)":                        "direct (UDP)",
		"Blocked (UDP)":                       "blocked (UDP)",
		"Proxy SOCKS5://127.0.0.1:1080 (UDP)": "proxy SOCKS5://127.0.0.1:1080 (UDP)",
		"Proxy (UDP)":                         "proxy (UDP)",
		"Proxy CHAIN a:1 > b:2":               "proxy CHAIN a:1 > b:2",
		"Something else":                      "Something else",
		"":                                    "unknown",
	}
	for in, want := range cases {
		if got := translateProxyInfo(in); got != want {
			t.Fatalf("translateProxyInfo(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatDest(t *testing.T) {
	cases := []struct {
		dest string
		port uint16
		want string
	}{
		{"example.com (93.184.216.34)", 443, "example.com (93.184.216.34):443"},
		{"1.1.1.1", 53, "1.1.1.1:53"},
		{"2001:db8::1", 443, "[2001:db8::1]:443"},
		{"", 80, "?:80"},
	}
	for _, tc := range cases {
		if got := formatDest(tc.dest, tc.port); got != tc.want {
			t.Fatalf("formatDest(%q, %d) = %q, want %q", tc.dest, tc.port, got, tc.want)
		}
	}
}

func testLogger(t *testing.T, buf *bytes.Buffer, level logx.Level) *logx.Logger {
	t.Helper()
	lg, err := logx.New(logx.Options{Level: level, Out: buf, Now: func() time.Time {
		return time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	}})
	if err != nil {
		t.Fatal(err)
	}
	return lg
}

func TestLogTranslator(t *testing.T) {
	var buf bytes.Buffer
	lg := testLogger(t, &buf, logx.Info)
	tr := &logTranslator{lg: lg, udpNeeded: true}

	// Startup noise must stay silent at info level.
	tr.handle("Added rule ID: 3")
	tr.handle("ProxyBridge started")
	tr.handle("Rule: * -> proxy")
	tr.handle("Failed to open WinDivert (5): Access denied")
	tr.handle("Some unknown engine line")
	lg.Flush()
	if buf.Len() != 0 {
		t.Fatalf("noise leaked at info level: %q", buf.String())
	}

	tr.handle("Windows Firewall: added an inbound allow rule for C:\\pbr\\pbr.exe")
	tr.handle("SOCKS5: Authentication failed")
	tr.handle("SOCKS5: Authentication failed") // folded into (x2)
	tr.handle("SOCKS5: Server requires authentication but no credentials provided")
	tr.handle("HTTP: CONNECT failed with status 407")
	tr.handle("[RELAY] No usable proxy (id=2) - dropping connection")
	tr.handle("Packet capture keeps failing (5) - traffic is not being redirected. Restart ProxyBridge.")
	tr.handle("[UDP] UDP ASSOCIATE with 127.0.0.1:1080 failed, retrying")
	lg.Flush()
	out := buf.String()
	for _, want := range []string{
		"[INFO] [2026-12-26 12:00:00] [engine] Windows Firewall: added an inbound allow rule for pbr.exe.",
		"[WARNING] [2026-12-26 12:00:00] [engine] SOCKS5 proxy rejected the username or password. Check the proxy URL in the configuration. (x2)",
		"SOCKS5 proxy requires a username and password",
		"[WARNING] [2026-12-26 12:00:00] [engine] HTTP proxy rejected CONNECT",
		"[ERROR] [2026-12-26 12:00:00] [engine] No usable proxy for connection",
		"[ERROR] [2026-12-26 12:00:00] [engine] Packet capture keeps failing",
		"[WARNING] [2026-12-26 12:00:00] [engine] SOCKS5 proxy does not support UDP ASSOCIATE",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
	if n := strings.Count(out, "SOCKS5 proxy rejected the username or password"); n != 1 {
		t.Fatalf("auth failure not folded: count=%d\n%s", n, out)
	}
	if strings.Contains(out, "Access denied") || strings.Contains(out, "unknown engine line") {
		t.Fatalf("raw engine text leaked at info: %q", out)
	}

	// At debug level, noise and unknown lines are visible with the engine source.
	var dbg bytes.Buffer
	lg2 := testLogger(t, &dbg, logx.Debug)
	tr2 := &logTranslator{lg: lg2, udpNeeded: true}
	tr2.handle("Added rule ID: 3")
	tr2.handle("Some unknown engine line")
	lg2.Flush()
	dbgOut := dbg.String()
	if !strings.Contains(dbgOut, "[DEBUG] [2026-12-26 12:00:00] [engine] Added rule ID: 3") ||
		!strings.Contains(dbgOut, "[DEBUG] [2026-12-26 12:00:00] [engine] Some unknown engine line") {
		t.Fatalf("debug output = %q", dbgOut)
	}

	// When UDP is not routed through a proxy, UDP ASSOCIATE failure is not a warning.
	var quiet bytes.Buffer
	lg3 := testLogger(t, &quiet, logx.Info)
	tr3 := &logTranslator{lg: lg3, udpNeeded: false}
	tr3.handle("[UDP] UDP ASSOCIATE with 127.0.0.1:1080 failed, retrying")
	lg3.Flush()
	if quiet.Len() != 0 {
		t.Fatalf("UDP warning leaked when UDP is blocked/direct: %q", quiet.String())
	}
}

func TestLogTranslatorConsecutiveWarningsFold(t *testing.T) {
	var buf bytes.Buffer
	lg := testLogger(t, &buf, logx.Info)
	tr := &logTranslator{lg: lg, udpNeeded: true}
	tr.handle("SOCKS5: Server requires authentication but no credentials provided")
	tr.handle("SOCKS5: Server requires authentication but no credentials provided")
	tr.handle("SOCKS5: Server requires authentication but no credentials provided")
	lg.Flush()
	out := buf.String()
	if !strings.Contains(out, "SOCKS5 proxy requires a username and password, but none are configured. (x3)") {
		t.Fatalf("expected (x3) fold:\n%s", out)
	}
	if n := strings.Count(out, "[engine]"); n != 1 {
		t.Fatalf("expected one folded line, got %d:\n%s", n, out)
	}
}

func TestEventLoopConnectionLogging(t *testing.T) {
	var buf bytes.Buffer
	lg := testLogger(t, &buf, logx.Info)
	loop := newEventLoop(lg, true)
	loop.emitConn(engine.ConnEvent{Process: "chrome.exe", PID: 42, Dest: "example.com (1.2.3.4)", Port: 443, ProxyInfo: "Proxy SOCKS5://127.0.0.1:1080"})
	loop.emitConn(engine.ConnEvent{Process: "", PID: 7, Dest: "2001:db8::1", Port: 53, ProxyInfo: "Direct (UDP)"})
	loop.emitLog("SOCKS5: Authentication failed")
	loop.stop()
	lg.Flush()
	out := buf.String()
	want1 := "[INFO] [2026-12-26 12:00:00] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080"
	want2 := "[INFO] [2026-12-26 12:00:00] [conn] unknown process (7) UDP [2001:db8::1]:53 -> direct (UDP)"
	for _, w := range []string{want1, want2, "[WARNING] [2026-12-26 12:00:00] [engine] SOCKS5 proxy rejected the username or password"} {
		if !strings.Contains(out, w) {
			t.Fatalf("output missing %q:\n%s", w, out)
		}
	}
	// After stop, late events are ignored without panicking or blocking.
	loop.emitConn(engine.ConnEvent{Process: "late.exe", PID: 1, Dest: "1.1.1.1", Port: 80, ProxyInfo: "Direct"})
	lg.Flush()
	if strings.Contains(buf.String(), "late.exe") {
		t.Fatalf("late event was logged after stop:\n%s", buf.String())
	}
	// stop is idempotent.
	loop.stop()
}

func TestEventLoopDebugDedupConnections(t *testing.T) {
	var buf bytes.Buffer
	lg := testLogger(t, &buf, logx.Debug)
	loop := newEventLoop(lg, true)
	ev := engine.ConnEvent{Process: "chrome.exe", PID: 42, Dest: "example.com (1.2.3.4)", Port: 443, ProxyInfo: "Proxy main"}
	// Same client, same destination/proto/port: logged once at debug level.
	loop.emitConn(ev)
	loop.emitConn(ev)
	loop.emitConn(ev)
	// Different port, different PID: both logged.
	loop.emitConn(engine.ConnEvent{Process: "chrome.exe", PID: 42, Dest: "example.com (1.2.3.4)", Port: 80, ProxyInfo: "Direct"})
	loop.emitConn(engine.ConnEvent{Process: "chrome.exe", PID: 43, Dest: "example.com (1.2.3.4)", Port: 443, ProxyInfo: "Proxy main"})
	loop.stop()
	lg.Flush()
	out := buf.String()
	if n := strings.Count(out, "[conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy main"); n != 1 {
		t.Fatalf("same-client debug connection logged %d times:\n%s", n, out)
	}
	if strings.Contains(out, "proxy main (x") {
		t.Fatalf("debug dedup should drop duplicates, not fold them:\n%s", out)
	}
	if n := strings.Count(out, "[conn] chrome.exe (43) TCP example.com (1.2.3.4):443"); n != 1 {
		t.Fatalf("different pid line count = %d:\n%s", n, out)
	}
	if n := strings.Count(out, "[conn] chrome.exe (42) TCP example.com (1.2.3.4):80 -> direct"); n != 1 {
		t.Fatalf("different destination line count = %d:\n%s", n, out)
	}
}

func TestEventLoopInfoConnectionFolding(t *testing.T) {
	var buf bytes.Buffer
	lg := testLogger(t, &buf, logx.Info)
	loop := newEventLoop(lg, true)
	ev := engine.ConnEvent{Process: "chrome.exe", PID: 42, Dest: "example.com (1.2.3.4)", Port: 443, ProxyInfo: "Proxy main"}
	loop.emitConn(ev)
	loop.emitConn(ev)
	loop.emitConn(engine.ConnEvent{Process: "chrome.exe", PID: 43, Dest: "example.com (1.2.3.4)", Port: 443, ProxyInfo: "Proxy main"})
	loop.stop()
	lg.Flush()
	out := buf.String()
	if !strings.Contains(out, "[conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy main (x2)") {
		t.Fatalf("info connection fold missing:\n%s", out)
	}
	if !strings.Contains(out, "[conn] chrome.exe (43) TCP example.com (1.2.3.4):443 -> proxy main") {
		t.Fatalf("second connection missing:\n%s", out)
	}
}

func TestSummaryHelpers(t *testing.T) {
	if err := validateTarget("example.com:443"); err != nil {
		t.Fatalf("valid target rejected: %v", err)
	}
	for _, bad := range []string{"example.com", "example.com:0", "example.com:99999", ":443", "example.com:abc"} {
		if err := validateTarget(bad); err == nil {
			t.Fatalf("validateTarget(%q) should fail", bad)
		}
	}

	plan, err := config.Parse([]byte(`
proxies:
  warp:
    url: socks5h://127.0.0.1:1080
rules:
  - name: "Test rule"
    process: [app.exe]
    action: direct
`))
	if err != nil {
		t.Fatal(err)
	}
	ps := policySummary(plan)
	for _, want := range []string{
		`default: via proxy "warp"`,
		"DNS: direct",
		`UDP: via SOCKS5 proxy "warp"`,
		`IPv6: via proxy "warp"`,
		"LAN and localhost: direct",
		"proxy unavailable: block",
	} {
		if !strings.Contains(ps, want) {
			t.Fatalf("policySummary = %q, missing %q", ps, want)
		}
	}
	lines := strings.Join(planLines(plan), "\n")
	for _, want := range []string{
		"Proxies (1):",
		"[1] socks5h://127.0.0.1:1080",
		"Engine rules (6,",
		`rule #1 "Test rule"`,
		`via proxy "warp"`,
	} {
		if !strings.Contains(lines, want) {
			t.Fatalf("planLines missing %q:\n%s", want, lines)
		}
	}
	if len(engineProxies(plan)) != 1 || len(engineRules(plan)) != len(plan.Rules) {
		t.Fatalf("spec conversion mismatch")
	}
	es := engineRules(plan)
	for i, r := range es {
		pr := plan.Rules[i]
		if es[i].Origin != pr.Origin || es[i].Process != pr.ProcessName || es[i].Hosts != pr.TargetHosts ||
			es[i].Ports != pr.TargetPorts || es[i].Domains != pr.TargetDomains || es[i].Protocol != pr.Protocol ||
			es[i].Action != pr.Action || es[i].Proxy != pr.Proxy {
			t.Fatalf("rule spec %d mismatch: %+v vs %+v", i, r, pr)
		}
	}
}

func TestPlanLinesDirectNoProxies(t *testing.T) {
	plan, err := config.Parse([]byte("engine:\n  default_action: direct\n  udp: direct\n  ipv6: direct\n"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Join(planLines(plan), "\n")
	if !strings.Contains(lines, "Proxies: none") || !strings.Contains(lines, "default: direct") {
		t.Fatalf("lines:\n%s", lines)
	}
}

func TestExampleConfigLoads(t *testing.T) {
	plan, err := config.Load("config.example.yaml")
	if err != nil {
		t.Fatalf("config.example.yaml: %v", err)
	}
	if plan.Config.LogLevel != "info" || plan.Config.LogFile != "" {
		t.Fatalf("example log settings: %q / %q", plan.Config.LogLevel, plan.Config.LogFile)
	}
	lines := strings.Join(planLines(plan), "\n")
	if !strings.Contains(lines, `rule #1 "Telegram direct"`) {
		t.Fatalf("example rules missing:\n%s", lines)
	}
}
