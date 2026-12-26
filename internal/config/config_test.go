package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, y string) *Plan {
	t.Helper()
	p, err := Parse([]byte(y))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return p
}

func wantErr(t *testing.T, y, substr string) {
	t.Helper()
	_, err := Parse([]byte(y))
	if err == nil {
		t.Fatalf("expected an error containing %q, but the config was accepted", substr)
	}
	if !strings.Contains(err.Error(), substr) {
		t.Fatalf("error %q does not contain %q", err.Error(), substr)
	}
}

func TestMinimalSocks5Plan(t *testing.T) {
	p := mustParse(t, `
proxies:
  warp:
    url: socks5h://user:p%40ss@127.0.0.1:1080
`)
	if len(p.Proxies) != 1 {
		t.Fatalf("proxies = %d, want 1", len(p.Proxies))
	}
	pr := p.Proxies[0]
	if pr.Name != "warp" || pr.Scheme != "socks5h" || !pr.RemoteDNS || !pr.HasAuth {
		t.Fatalf("unexpected proxy: %+v", pr)
	}
	if pr.Username != "user" || pr.Password != "p@ss" {
		t.Fatalf("credentials not decoded: %+v", pr)
	}
	if pr.EngineType() != TypeSOCKS5 {
		t.Fatalf("EngineType = %d, want SOCKS5", pr.EngineType())
	}
	if pr.Port != 1080 || pr.Timeout != 10*time.Second {
		t.Fatalf("port/timeout = %d/%s", pr.Port, pr.Timeout)
	}
	if strings.Contains(pr.Label, "p@ss") {
		t.Fatalf("label leaks password: %q", pr.Label)
	}
	if !strings.Contains(pr.Label, "user:***@127.0.0.1:1080") {
		t.Fatalf("label = %q", pr.Label)
	}
	desc := pr.Describe()
	for _, want := range []string{"SOCKS5, DNS via proxy", "username/password", "timeout 10s"} {
		if !strings.Contains(desc, want) {
			t.Fatalf("Describe() = %q, missing %q", desc, want)
		}
	}

	if len(p.Rules) != 5 {
		t.Fatalf("rules = %d, want 5 (LAN, DNS, UDP, IPv6, default)", len(p.Rules))
	}
	lan, dns, udp, ipv6, def := p.Rules[0], p.Rules[1], p.Rules[2], p.Rules[3], p.Rules[4]
	if lan.ProcessName != "*" || lan.TargetHosts != LANHosts || lan.Action != ActionDirect || lan.Protocol != ProtoBoth {
		t.Fatalf("unexpected LAN rule: %+v", lan)
	}
	if dns.TargetPorts != "53" || dns.TargetHosts != AllHosts || dns.Action != ActionDirect || dns.Protocol != ProtoBoth {
		t.Fatalf("unexpected DNS rule: %+v", dns)
	}
	if udp.Protocol != ProtoUDP || udp.Action != ActionProxy || udp.Proxy != "warp" || udp.TargetHosts != AllHosts {
		t.Fatalf("unexpected UDP rule: %+v", udp)
	}
	if ipv6.Protocol != ProtoBoth || ipv6.Action != ActionProxy || ipv6.Proxy != "warp" || ipv6.TargetHosts != "::/0" {
		t.Fatalf("unexpected IPv6 rule: %+v", ipv6)
	}
	if def.ProcessName != "*" || def.TargetHosts != "*" || def.TargetPorts != "*" || def.TargetDomains != "*" ||
		def.Action != ActionProxy || def.Proxy != "warp" || def.Protocol != ProtoBoth {
		t.Fatalf("unexpected default rule: %+v", def)
	}
	if p.DefaultProxy != "warp" || p.UDPProxy != "warp" || p.IPv6Proxy != "warp" || p.DNSProxy != "" {
		t.Fatalf("unexpected resolved proxies: %+v", p)
	}
	if !p.UDPRequired["warp"] {
		t.Fatalf("UDPRequired = %v, want warp", p.UDPRequired)
	}
	if len(p.Warnings) != 0 {
		t.Fatalf("warnings = %v", p.Warnings)
	}
}

func TestLogConfigKeys(t *testing.T) {
	base := `
engine:
  udp: direct
proxies:
  main:
    url: socks5h://127.0.0.1:1080
`
	p := mustParse(t, base)
	if p.Config.LogLevel != "info" || p.Config.LogFile != "" {
		t.Fatalf("defaults: log_level=%q log_file=%q", p.Config.LogLevel, p.Config.LogFile)
	}

	p = mustParse(t, "log_level: WARNING\nlog_file: logs/pbr.log\n"+base)
	if p.Config.LogLevel != "warning" || p.Config.LogFile != "logs/pbr.log" {
		t.Fatalf("explicit: log_level=%q log_file=%q", p.Config.LogLevel, p.Config.LogFile)
	}
	for _, lv := range []string{"debug", "INFO", "warning", "Error"} {
		p := mustParse(t, "log_level: "+lv+"\n"+base)
		if want := strings.ToLower(lv); p.Config.LogLevel != want {
			t.Fatalf("log_level %q normalized to %q, want %q", lv, p.Config.LogLevel, want)
		}
	}

	wantErr(t, "log_level: warn\n"+base, "log_level")
	wantErr(t, "log_level: trace\n"+base, "log_level")
	wantErr(t, "log_level: warn\n"+base, "debug, info, warning, error")
	// The old engine.log section is no longer part of the schema.
	wantErr(t, "engine:\n  log:\n    level: info\nproxies:\n  main:\n    url: socks5://127.0.0.1:1080\n", "log")
	wantErr(t, "engine:\n  log:\n    file: pbr.log\nproxies:\n  main:\n    url: socks5://127.0.0.1:1080\n", "log")
	wantErr(t, "bogus_top_level: 1\n"+base, "bogus_top_level")
}

func TestExampleConfigFile(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "config.example.yaml"))
	if err != nil {
		t.Fatalf("read config.example.yaml: %v", err)
	}
	p, err := Parse(data)
	if err != nil {
		t.Fatalf("config.example.yaml does not parse: %v", err)
	}
	if p.Config.LogLevel != "info" || p.Config.LogFile != "" {
		t.Fatalf("example log config: %q / %q", p.Config.LogLevel, p.Config.LogFile)
	}
	if len(p.Proxies) == 0 || p.Proxies[0].Name != "main" {
		t.Fatalf("example proxies: %+v", p.Proxies)
	}
	if p.Proxies[0].Addr() != "127.0.0.1:1080" {
		t.Fatalf("example proxy addr: %q", p.Proxies[0].Addr())
	}
}

func TestHTTPProxyUDPConflict(t *testing.T) {
	base := `
proxies:
  web:
    url: http://127.0.0.1:8080
`
	wantErr(t, base, "engine.udp: proxy requires a SOCKS5")
	if p := mustParse(t, base+"engine:\n  udp: direct\n"); p.Rules[2].Action != ActionDirect || p.UDPRequired["web"] {
		t.Fatalf("unexpected plan with udp: direct: %+v, req=%v", p.Rules[2], p.UDPRequired)
	}
	if p := mustParse(t, base+"engine:\n  udp: block\n"); p.Rules[2].Action != ActionBlock {
		t.Fatalf("udp block rule = %+v", p.Rules[2])
	}
	p := mustParse(t, base+"engine:\n  udp: direct\n")
	if p.Proxies[0].EngineType() != TypeHTTP || !p.Proxies[0].RemoteDNS || p.Proxies[0].Port != 8080 {
		t.Fatalf("unexpected http proxy: %+v", p.Proxies[0])
	}
	if p.Rules[4].Action != ActionProxy || p.Rules[4].Proxy != "web" {
		t.Fatalf("default rule: %+v", p.Rules[4])
	}
}

func TestRuleCompilationOrderAndMapping(t *testing.T) {
	p := mustParse(t, `
engine:
  proxy: warp
  udp: direct
  ipv6: direct
  dns: direct
proxies:
  warp:
    url: socks5://127.0.0.1:1080
  web:
    url: http://10.0.0.5:3128
rules:
  - name: "Apps direct"
    process: [Telegram.exe, "C:\\Tools\\app.exe"]
    ips: [10.0.0.0/8, 192.168.1.5]
    ports: [80, 8000-9000]
    protocols: [tcp]
    action: direct
  - name: "HTTP browser"
    process: chrome.exe
    domains: ["*.example.com", "example.org"]
    action: proxy
    proxy: web
    protocols: [tcp]
  - name: "Skipped"
    enabled: false
    action: nonsense
  - name: "UDP via warp"
    process: game.exe
    protocols: udp
    action: proxy
    proxy: warp
`)
	if p.UserEnabled != 3 || p.UserDisabled != 1 {
		t.Fatalf("enabled/disabled = %d/%d", p.UserEnabled, p.UserDisabled)
	}
	// LAN(1) + user(3) + DNS(1) + UDP policy(1) + IPv6(1) + default(1) = 8.
	if len(p.Rules) != 8 {
		t.Fatalf("rules = %d, want 8", len(p.Rules))
	}
	if len(p.Proxies) != 2 || p.Proxies[0].Name != "warp" || p.Proxies[1].Name != "web" {
		t.Fatalf("proxy order not preserved: %+v", p.Proxies)
	}

	r := p.Rules[1]
	if r.ProcessName != `Telegram.exe;C:\Tools\app.exe` {
		t.Fatalf("process = %q", r.ProcessName)
	}
	if r.TargetHosts != "10.0.0.0/8;192.168.1.5" || r.TargetPorts != "80;8000-9000" || r.TargetDomains != "*" {
		t.Fatalf("filters = %q %q %q", r.TargetHosts, r.TargetPorts, r.TargetDomains)
	}
	if r.Protocol != ProtoTCP || r.Action != ActionDirect || !r.IsUserRule || r.Origin != `rule #1 "Apps direct"` {
		t.Fatalf("unexpected rule: %+v", r)
	}

	r = p.Rules[2]
	if r.ProcessName != "chrome.exe" || r.TargetDomains != "*.example.com;example.org" || r.TargetHosts != "*" ||
		r.Protocol != ProtoTCP || r.Action != ActionProxy || r.Proxy != "web" {
		t.Fatalf("unexpected browser rule: %+v", r)
	}

	// The disabled rule must be absent; rule #4 follows rule #2 directly.
	r = p.Rules[3]
	if r.ProcessName != "game.exe" || r.Protocol != ProtoUDP || r.Action != ActionProxy || r.Proxy != "warp" ||
		r.Origin != `rule #4 "UDP via warp"` {
		t.Fatalf("unexpected rule: %+v", r)
	}
	if !p.UDPRequired["warp"] || p.UDPRequired["web"] {
		t.Fatalf("UDPRequired = %v", p.UDPRequired)
	}
	if p.UDPProxy != "" || p.UDPRequired["warp"] == false {
		t.Fatalf("resolved proxies wrong: %+v", p)
	}
	if p.Rules[5].Action != ActionDirect || p.Rules[5].Protocol != ProtoUDP {
		t.Fatalf("udp policy rule = %+v", p.Rules[5])
	}
	if p.Rules[6].Action != ActionDirect || p.Rules[6].TargetHosts != "::/0" {
		t.Fatalf("ipv6 policy rule = %+v", p.Rules[6])
	}
	if p.DefaultProxy != "warp" || p.Rules[7].Proxy != "warp" {
		t.Fatalf("default proxy = %q, rule %+v", p.DefaultProxy, p.Rules[7])
	}
	if p.Rules[7].TargetHosts != "*" || p.Rules[7].TargetPorts != "*" {
		t.Fatalf("default rule should be unfiltered wildcard: %+v", p.Rules[7])
	}
}

func TestEffectiveProxyAmbiguity(t *testing.T) {
	two := `
proxies:
  a:
    url: socks5://127.0.0.1:1080
  b:
    url: socks5://127.0.0.1:1081
`
	wantErr(t, two, "engine.proxy is not set")
	// With only direct/block policies no default proxy is needed.
	p := mustParse(t, two+`
engine:
  default_action: direct
  udp: direct
  ipv6: direct
`)
	if p.DefaultProxy != "" || len(p.Proxies) != 2 {
		t.Fatalf("unexpected plan: %+v", p)
	}
	// A rule without explicit proxy is ambiguous too.
	rule := two + `
rules:
  - action: proxy
`
	wantErr(t, rule, "rule #1")
	// Explicit engine.proxy fixes it.
	ok := two + "engine:\n  proxy: b\n"
	if p := mustParse(t, ok); p.DefaultProxy != "b" || p.UDPProxy != "b" || p.IPv6Proxy != "b" {
		t.Fatalf("resolved = %q/%q/%q", p.DefaultProxy, p.UDPProxy, p.IPv6Proxy)
	}
}

func TestRuleValidationErrors(t *testing.T) {
	head := `
proxies:
  web:
    url: http://127.0.0.1:8080
  warp:
    url: socks5://127.0.0.1:1080
engine:
  proxy: warp
  udp: direct
`
	cases := []struct {
		name string
		rule string
		want string
	}{
		{"http proxy udp", "process: [a.exe]\naction: proxy\nproxy: web", "does not support UDP"},
		{"unknown proxy", "process: [a.exe]\naction: proxy\nproxy: nope", "not found"},
		{"proxy on direct", "process: [a.exe]\naction: direct\nproxy: warp", "only valid with action: proxy"},
		{"port out of range", "process: [a.exe]\naction: direct\nports: [\"70000\"]", "expected a number"},
		{"port bad range", "process: [a.exe]\naction: direct\nports: [\"9000-8000\"]", "expected a number"},
		{"bad protocol", "process: [a.exe]\naction: direct\nprotocols: [icmp]", "invalid value"},
		{"missing action", "process: [a.exe]", "action is not set"},
		{"bad action", "process: [a.exe]\naction: tunnel", "invalid action"},
		{"comma in process", "process: [\"a.exe,b.exe\"]\naction: direct", "must not contain"},
		{"comma in ips", "ips: [\"10.0.0.1,10.0.0.2\"]\naction: direct", "must not contain"},
		{"empty list item", "process: [\"\"]\naction: direct", "empty value"},
		{"space in domain", "domains: [\"bad domain\"]\naction: direct", "spaces or slashes"},
		{"empty action", "process: [a.exe]\naction: \"\"", "action is not set"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			y := head + "rules:\n  - " + strings.ReplaceAll(tc.rule, "\n", "\n    ") + "\n"
			wantErr(t, y, tc.want)
		})
	}
}

func TestDNSPolicy(t *testing.T) {
	socks := `
proxies:
  warp:
    url: socks5h://127.0.0.1:1080
engine:
  dns: proxy
`
	p := mustParse(t, socks+`
rules:
  - name: by domain
    process: ["*"]
    domains: ["example.com"]
    action: direct
`)
	if p.DNSProxy != "warp" || !p.UDPRequired["warp"] {
		t.Fatalf("DNS proxy = %q, req=%v", p.DNSProxy, p.UDPRequired)
	}
	// LAN(0), user(1), DNS(2), UDP(3), IPv6(4), default(5)
	dnsRule := p.Rules[2]
	if dnsRule.Action != ActionProxy || dnsRule.Proxy != "warp" || dnsRule.TargetPorts != "53" || dnsRule.Protocol != ProtoBoth || dnsRule.TargetHosts != AllHosts {
		t.Fatalf("unexpected DNS rule: %+v", dnsRule)
	}
	if len(p.Warnings) == 0 || !strings.Contains(strings.Join(p.Warnings, "\n"), "domains") {
		t.Fatalf("expected domain warning, got %v", p.Warnings)
	}

	onlyHTTP := `
proxies:
  web:
    url: http://127.0.0.1:8080
engine:
  dns: proxy
  udp: direct
`
	wantErr(t, onlyHTTP, "engine.dns: proxy requires a SOCKS5")

	// dns: proxy without any domain rules is warning-free
	if p := mustParse(t, socks); len(p.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", p.Warnings)
	}
}

func TestUnknownFieldsRejected(t *testing.T) {
	wantErr(t, `
proxies:
  warp:
    url: socks5://127.0.0.1:1080
rules:
  - process_regex: "chrome.*"
    action: proxy
`, "process_regex")
	wantErr(t, `
engine:
  bogus_option: true
proxies:
  warp:
    url: socks5://127.0.0.1:1080
`, "bogus_option")
	wantErr(t, `
proxies:
  warp:
    url: socks5://127.0.0.1:1080
    retries: 3
`, "retries")
}

func TestOnUnavailableDirectRejected(t *testing.T) {
	wantErr(t, `
engine:
  on_unavailable: direct
proxies:
  warp:
    url: socks5://127.0.0.1:1080
`, "on_unavailable")
	wantErr(t, `
engine:
  default_action: tunnel
proxies:
  warp:
    url: socks5://127.0.0.1:1080
`, "engine.default_action")
}

func TestProxyURLAndTimeoutValidation(t *testing.T) {
	ok := []struct {
		name        string
		url         string
		timeout     string
		wantScheme  string
		wantHost    string
		wantPort    int
		wantRemote  bool
		wantAuth    bool
		wantTimeout time.Duration
	}{
		{"socks5 default port", "socks5://127.0.0.1", "", "socks5", "127.0.0.1", 1080, false, false, 10 * time.Second},
		{"http default port", "http://proxy.local", "", "http", "proxy.local", 8080, true, false, 10 * time.Second},
		{"socks5h", "socks5h://127.0.0.1:9050", "30s", "socks5h", "127.0.0.1", 9050, true, false, 30 * time.Second},
		{"timeout int seconds", "socks5://127.0.0.1:1080", "7", "socks5", "127.0.0.1", 1080, false, false, 7 * time.Second},
		{"user only", "socks5://bob@127.0.0.1:1080", "", "socks5", "127.0.0.1", 1080, false, true, 10 * time.Second},
	}
	for _, tc := range ok {
		t.Run(tc.name, func(t *testing.T) {
			y := "engine:\n  udp: direct\nproxies:\n  p:\n    url: \"" + tc.url + "\"\n"
			if tc.timeout != "" {
				y += "    timeout: " + tc.timeout + "\n"
			}
			p := mustParse(t, y)
			pr := p.Proxies[0]
			if pr.Scheme != tc.wantScheme || pr.Host != tc.wantHost || pr.Port != tc.wantPort ||
				pr.RemoteDNS != tc.wantRemote || pr.HasAuth != tc.wantAuth || pr.Timeout != tc.wantTimeout {
				t.Fatalf("got %+v", pr)
			}
		})
	}

	bad := []struct {
		name    string
		url     string
		timeout string
		want    string
	}{
		{"https", "https://127.0.0.1:443", "", "https scheme is not supported"},
		{"scheme", "ftp://127.0.0.1:21", "", "unsupported scheme"},
		{"no host", "socks5://:1080", "", "does not contain a proxy host"},
		{"bad port", "socks5://127.0.0.1:99999", "", "invalid port"},
		{"path", "socks5://127.0.0.1:1080/path", "", "path"},
		{"query", "socks5://127.0.0.1:1080?x=1", "", "query"},
		{"ipv6", "socks5://[::1]:1080", "", "IPv6"},
		{"empty url", "", "", "url is not set"},
		{"password only", "socks5://:pass@127.0.0.1:1080", "", "password without a username"},
		{"timeout short", "socks5://127.0.0.1:1080", "500ms", "timeout"},
		{"timeout long", "socks5://127.0.0.1:1080", "5m", "timeout"},
		{"timeout bad", "socks5://127.0.0.1:1080", "soon", "invalid duration"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			y := "engine:\n  udp: direct\nproxies:\n  p:\n    url: \"" + tc.url + "\"\n"
			if tc.timeout != "" {
				y += "    timeout: " + tc.timeout + "\n"
			}
			wantErr(t, y, tc.want)
		})
	}
}

func TestProxyOrderFollowsYAML(t *testing.T) {
	p := mustParse(t, `
engine:
  proxy: zeta
proxies:
  zeta:
    url: socks5://127.0.0.1:1080
  alpha:
    url: socks5://127.0.0.1:1081
  mid:
    url: socks5://127.0.0.1:1082
`)
	if got := strings.Join(p.ProxyOrder, ","); got != "zeta,alpha,mid" {
		t.Fatalf("order = %q", got)
	}
	if p.Proxies[0].Name != "zeta" || p.Proxies[2].Name != "mid" {
		t.Fatalf("proxies order wrong: %+v", p.Proxies)
	}
}

func TestDirectOnlyConfig(t *testing.T) {
	p := mustParse(t, `
engine:
  default_action: direct
  udp: direct
  ipv6: direct
`)
	if len(p.Proxies) != 0 || len(p.Rules) != 5 {
		t.Fatalf("proxies/rules = %d/%d", len(p.Proxies), len(p.Rules))
	}
	if p.Rules[4].Action != ActionDirect || p.Rules[4].Proxy != "" {
		t.Fatalf("default rule = %+v", p.Rules[4])
	}
	// allow_lan: false removes the LAN rule.
	p = mustParse(t, `
engine:
  default_action: direct
  udp: direct
  ipv6: direct
  allow_lan: false
`)
	if len(p.Rules) != 4 || strings.Contains(p.Rules[0].Origin, "LAN") {
		t.Fatalf("allow_lan=false rules = %+v", p.Rules)
	}
}

func TestWildcardRuleWarning(t *testing.T) {
	p := mustParse(t, `
engine:
  udp: direct
proxies:
  warp:
    url: socks5://127.0.0.1:1080
rules:
  - name: catch all
    process: ["*"]
    action: direct
  - name: browsers
    process: [chrome.exe]
    action: proxy
`)
	if len(p.Warnings) == 0 || !strings.Contains(p.Warnings[0], "evaluated last") {
		t.Fatalf("warnings = %v", p.Warnings)
	}
	// A wildcard rule with a filter is evaluated in place: no warning.
	q := mustParse(t, `
engine:
  udp: direct
proxies:
  warp:
    url: socks5://127.0.0.1:1080
rules:
  - name: filtered
    process: ["*"]
    ports: ["443"]
    action: direct
  - name: browsers
    process: [chrome.exe]
    action: proxy
`)
	if len(q.Warnings) != 0 {
		t.Fatalf("warnings = %v", q.Warnings)
	}
}

func TestQuestionMarkWarning(t *testing.T) {
	p := mustParse(t, `
proxies:
  warp:
    url: socks5://127.0.0.1:1080
rules:
  - process: ["app?.exe"]
    action: direct
`)
	if len(p.Warnings) == 0 || !strings.Contains(p.Warnings[0], "not a wildcard") {
		t.Fatalf("warnings = %v", p.Warnings)
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse(nil); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("empty config error = %v", err)
	}
	if _, err := Parse([]byte("engine: [oops\n")); err == nil || !strings.Contains(err.Error(), "YAML") {
		t.Fatalf("bad yaml error = %v", err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load("does-not-exist-12345.yaml"); err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestCompiledRuleDescribe(t *testing.T) {
	r := CompiledRule{
		Origin: "rule #1", ProcessName: "*", TargetHosts: AllHosts, TargetPorts: "53",
		TargetDomains: "*", Protocol: ProtoBoth, Action: ActionProxy, Proxy: "warp",
	}
	got := r.Describe()
	for _, want := range []string{"all processes", "TCP+UDP", "addresses: any", "ports: 53", `via proxy "warp"`, " -> "} {
		if !strings.Contains(got, want) {
			t.Fatalf("Describe() = %q, missing %q", got, want)
		}
	}
	d := CompiledRule{Origin: "x", ProcessName: "a.exe;b.exe", TargetHosts: "*", TargetPorts: "80", TargetDomains: "*.ex.com", Protocol: ProtoUDP, Action: ActionBlock}
	got = d.Describe()
	for _, want := range []string{"a.exe, b.exe", "UDP", "domains: *.ex.com", "ports: 80", "block"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Describe() = %q, missing %q", got, want)
		}
	}
}
