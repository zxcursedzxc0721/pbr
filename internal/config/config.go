// Package config loads, validates and compiles pbr YAML configuration into
// ordered ProxyBridge engine rules.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Engine ABI values (must match ProxyBridge.h).
const (
	ActionProxy  = 0
	ActionDirect = 1
	ActionBlock  = 2

	ProtoTCP  = 0
	ProtoUDP  = 1
	ProtoBoth = 2

	TypeHTTP   = 0
	TypeSOCKS5 = 1
)

// AllHosts is a real target_hosts filter (not "*") that matches every IPv4
// and IPv6 address. ProxyBridge defers unfiltered "*" process rules to the
// very end of rule evaluation; giving a generated policy rule this filter
// keeps it in its configured position while still matching all addresses.
const AllHosts = "0.0.0.0/0;::/0"

// LANHosts is the target_hosts list for the allow_lan rule.
const LANHosts = "127.0.0.0/8;10.0.0.0/8;172.16.0.0/12;192.168.0.0/16;169.254.0.0/16;100.64.0.0/10;224.0.0.0/4;255.255.255.255;::1;fe80::/10;fc00::/7;ff00::/8"

// DefaultTarget is the default tunnel test target for `pbr check`.
const DefaultTarget = "example.com:443"

// Duration is a YAML duration ("10s", "1m"); a bare integer means seconds.
type Duration time.Duration

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.ScalarNode {
		return fmt.Errorf("expected a duration, for example 10s")
	}
	if value.Tag == "!!int" {
		n, err := strconv.Atoi(strings.TrimSpace(value.Value))
		if err != nil {
			return fmt.Errorf("invalid duration %q", value.Value)
		}
		*d = Duration(time.Duration(n) * time.Second)
		return nil
	}
	v, err := time.ParseDuration(strings.TrimSpace(value.Value))
	if err != nil {
		return fmt.Errorf("invalid duration %q (examples: 10s, 1m)", value.Value)
	}
	*d = Duration(v)
	return nil
}

// StringList accepts either a single scalar or a YAML list of scalars.
type StringList []string

func (s *StringList) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		if value.Value == "" {
			*s = nil
		} else {
			*s = StringList{value.Value}
		}
		return nil
	case yaml.SequenceNode:
		out := make(StringList, 0, len(value.Content))
		for _, n := range value.Content {
			if n.Kind != yaml.ScalarNode {
				return fmt.Errorf("list must contain only strings or numbers")
			}
			out = append(out, n.Value)
		}
		*s = out
		return nil
	default:
		return fmt.Errorf("expected a string or a list")
	}
}

// EngineConfig is the "engine" section.
type EngineConfig struct {
	DefaultAction string `yaml:"default_action"`
	Proxy         string `yaml:"proxy"`
	DNS           string `yaml:"dns"`
	UDP           string `yaml:"udp"`
	IPv6          string `yaml:"ipv6"`
	AllowLAN      bool   `yaml:"allow_lan"`
	OnUnavailable string `yaml:"on_unavailable"`
}

// Proxy is one entry of the "proxies" map.
type Proxy struct {
	URL     string   `yaml:"url"`
	Timeout Duration `yaml:"timeout"`
}

// Rule is one entry of "rules".
type Rule struct {
	Name      string     `yaml:"name"`
	Enabled   *bool      `yaml:"enabled"`
	Process   StringList `yaml:"process"`
	Domains   StringList `yaml:"domains"`
	IPs       StringList `yaml:"ips"`
	Ports     StringList `yaml:"ports"`
	Protocols StringList `yaml:"protocols"`
	Action    string     `yaml:"action"`
	Proxy     string     `yaml:"proxy"`
}

// IsEnabled reports whether the rule is active (default true).
func (r Rule) IsEnabled() bool { return r.Enabled == nil || *r.Enabled }

// Config is the whole YAML document.
type Config struct {
	LogLevel string           `yaml:"log_level"`
	LogFile  string           `yaml:"log_file"`
	Engine   EngineConfig     `yaml:"engine"`
	Proxies  map[string]Proxy `yaml:"proxies"`
	Rules    []Rule           `yaml:"rules"`
}

// ProxyEntry is a parsed, validated proxy.
type ProxyEntry struct {
	Name      string
	Scheme    string // socks5, socks5h or http
	Host      string
	Port      int
	Username  string
	Password  string
	HasAuth   bool
	RemoteDNS bool
	Timeout   time.Duration
	Label     string // credentials masked, for display
}

// EngineType maps the URL scheme to ProxyType from ProxyBridge.h.
func (p ProxyEntry) EngineType() uint32 {
	if p.Scheme == "http" {
		return TypeHTTP
	}
	return TypeSOCKS5
}

// Addr returns host:port of the proxy endpoint.
func (p ProxyEntry) Addr() string {
	return net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
}

// Describe returns a human-readable one-line description (no secrets).
func (p ProxyEntry) Describe() string {
	kind := p.Scheme
	switch p.Scheme {
	case "socks5":
		kind = "SOCKS5, DNS locally"
	case "socks5h":
		kind = "SOCKS5, DNS via proxy"
	case "http":
		kind = "HTTP CONNECT, DNS via proxy"
	}
	auth := "no auth"
	if p.HasAuth {
		auth = "username/password"
	}
	return fmt.Sprintf("%s - %s; %s; %s; timeout %s", p.Label, kind, p.Addr(), auth, p.Timeout)
}

// CompiledRule is one engine rule ready to pass to ProxyBridge_AddRule.
type CompiledRule struct {
	Origin            string // "LAN", "rule #1 \"x\"", "DNS policy" ...
	ProcessName       string
	TargetHosts       string
	TargetPorts       string
	TargetDomains     string
	Protocol          uint32
	Action            uint32
	Proxy             string // proxy name when Action == ActionProxy
	LocalhostViaProxy bool
	IsUserRule        bool
}

// Describe renders a compiled rule for check/run output.
func (r CompiledRule) Describe() string {
	proc := "all processes"
	if r.ProcessName != "*" {
		proc = strings.Join(strings.Split(r.ProcessName, ";"), ", ")
	}
	proto := "TCP+UDP"
	switch r.Protocol {
	case ProtoTCP:
		proto = "TCP"
	case ProtoUDP:
		proto = "UDP"
	}
	parts := []string{"process: " + proc, "protocol: " + proto}
	if r.TargetHosts != "*" {
		if r.TargetHosts == AllHosts {
			parts = append(parts, "addresses: any")
		} else {
			parts = append(parts, "addresses: "+strings.ReplaceAll(r.TargetHosts, ";", ", "))
		}
	}
	if r.TargetDomains != "*" {
		parts = append(parts, "domains: "+strings.ReplaceAll(r.TargetDomains, ";", ", "))
	}
	if r.TargetPorts != "*" {
		parts = append(parts, "ports: "+strings.ReplaceAll(r.TargetPorts, ";", ", "))
	}
	action := "direct"
	switch r.Action {
	case ActionProxy:
		action = "via proxy \"" + r.Proxy + "\""
	case ActionBlock:
		action = "block"
	}
	return fmt.Sprintf("[%s] %s -> %s", r.Origin, strings.Join(parts, "; "), action)
}

// Plan is the validated configuration prepared for the engine and for output.
type Plan struct {
	Config       *Config
	Proxies      []ProxyEntry // YAML order
	ProxyOrder   []string
	Rules        []CompiledRule // engine order, enabled rules only
	Warnings     []string
	UDPRequired  map[string]bool // proxies that must support UDP ASSOCIATE
	DefaultProxy string          // effective proxy for default_action: proxy
	UDPProxy     string          // effective proxy for engine.udp: proxy
	IPv6Proxy    string          // effective proxy for engine.ipv6: proxy
	DNSProxy     string          // effective proxy for engine.dns: proxy
	UserEnabled  int
	UserDisabled int
}

// ProxyIndex returns the index of a proxy in Plan.Proxies, or -1.
func (p *Plan) ProxyIndex(name string) int {
	for i := range p.Proxies {
		if p.Proxies[i].Name == name {
			return i
		}
	}
	return -1
}

// ValidationError is returned when the configuration has one or more problems.
type ValidationError struct {
	Problems []string
}

func (e *ValidationError) Error() string {
	return "configuration errors:\n  - " + strings.Join(e.Problems, "\n  - ")
}

// Load reads and compiles a configuration file.
func Load(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read configuration file %q: %w", path, err)
	}
	plan, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return plan, nil
}

func defaultConfig() Config {
	return Config{
		LogLevel: "info",
		LogFile:  "",
		Engine: EngineConfig{
			DefaultAction: "proxy",
			DNS:           "direct",
			UDP:           "proxy",
			IPv6:          "proxy",
			AllowLAN:      true,
			OnUnavailable: "block",
		},
	}
}

// Parse validates raw YAML and compiles the rules.
func Parse(data []byte) (*Plan, error) {
	cfg := defaultConfig()
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, &ValidationError{Problems: []string{"configuration file is empty"}}
		}
		return nil, &ValidationError{Problems: []string{"failed to parse YAML: " + err.Error()}}
	}
	order := proxyKeyOrder(data)

	var problems []string
	cfg.LogLevel = strings.ToLower(strings.TrimSpace(cfg.LogLevel))
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	if !validLogLevel(cfg.LogLevel) {
		problems = append(problems, fmt.Sprintf("log_level: invalid value %q (allowed: debug, info, warning, error)", cfg.LogLevel))
	}
	problems = append(problems, validateEngine(&cfg.Engine, cfg.Proxies)...)

	if cfg.Engine.Proxy != "" {
		if _, ok := cfg.Proxies[cfg.Engine.Proxy]; !ok {
			problems = append(problems, fmt.Sprintf("engine.proxy: proxy %q not found in the proxies section", cfg.Engine.Proxy))
		}
	}
	if len(cfg.Proxies) > 32 {
		problems = append(problems, fmt.Sprintf("proxies: the engine supports at most 32 proxies, got %d", len(cfg.Proxies)))
	}

	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}

	plan := &Plan{
		Config:      &cfg,
		UDPRequired: make(map[string]bool),
		ProxyOrder:  order,
	}

	for _, name := range order {
		entry, errs := parseProxy(name, cfg.Proxies[name])
		plan.Proxies = append(plan.Proxies, entry)
		problems = append(problems, errs...)
	}
	if len(problems) > 0 {
		return nil, &ValidationError{Problems: problems}
	}

	c := &compiler{plan: plan, cfg: &cfg}
	c.compile()
	if len(c.problems) > 0 {
		return nil, &ValidationError{Problems: c.problems}
	}
	// Effective proxy selections that depend on compiled policies.
	plan.DefaultProxy = c.defaultProxy
	plan.UDPProxy = c.udpProxy
	plan.IPv6Proxy = c.ipv6Proxy
	plan.DNSProxy = c.dnsProxy
	return plan, nil
}

// proxyKeyOrder extracts the YAML order of keys in the top-level "proxies" map.
func proxyKeyOrder(data []byte) []string {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil || len(root.Content) == 0 {
		return nil
	}
	m := root.Content[0]
	if m.Kind != yaml.MappingNode {
		return nil
	}
	var order []string
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value != "proxies" {
			continue
		}
		pm := m.Content[i+1]
		if pm.Kind != yaml.MappingNode {
			return nil
		}
		for j := 0; j+1 < len(pm.Content); j += 2 {
			order = append(order, pm.Content[j].Value)
		}
	}
	return order
}

func validLogLevel(v string) bool {
	switch v {
	case "debug", "info", "warning", "error":
		return true
	}
	return false
}

func validateEngine(e *EngineConfig, proxies map[string]Proxy) []string {
	var problems []string
	checkEnum := func(field, value string, allowed ...string) string {
		v := strings.ToLower(strings.TrimSpace(value))
		for _, a := range allowed {
			if v == a {
				return v
			}
		}
		problems = append(problems, fmt.Sprintf("%s: invalid value %q (allowed: %s)", field, value, strings.Join(allowed, ", ")))
		return v
	}
	e.DefaultAction = checkEnum("engine.default_action", e.DefaultAction, "proxy", "direct", "block")
	e.DNS = checkEnum("engine.dns", e.DNS, "direct", "proxy")
	e.UDP = checkEnum("engine.udp", e.UDP, "proxy", "direct", "block")
	e.IPv6 = checkEnum("engine.ipv6", e.IPv6, "proxy", "direct", "block")
	on := checkEnum("engine.on_unavailable", e.OnUnavailable, "block", "direct")
	if on == "direct" {
		problems = append(problems, "engine.on_unavailable: value \"direct\" is not supported by the engine: when the proxy is unavailable, connections are not established (behavior \"block\"). Keep block")
	}
	return problems
}

func parseProxy(name string, p Proxy) (ProxyEntry, []string) {
	var problems []string
	fail := func(format string, args ...any) (ProxyEntry, []string) {
		problems = append(problems, fmt.Sprintf("proxies.%s: %s", name, fmt.Sprintf(format, args...)))
		return ProxyEntry{}, problems
	}
	if strings.TrimSpace(name) == "" {
		return fail("empty proxy name")
	}
	raw := strings.TrimSpace(p.URL)
	if raw == "" {
		return fail("url is not set")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fail("invalid url: %v", err)
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "socks5", "socks5h", "http":
	case "https":
		return fail("the https scheme is not supported: the engine only supports plain HTTP CONNECT without TLS; use http, socks5 or socks5h")
	default:
		return fail("unsupported scheme %q (allowed: socks5, socks5h, http)", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return fail("url does not contain a proxy host")
	}
	if u.Path != "" && u.Path != "/" {
		return fail("url must not contain a path (%q)", u.Path)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return fail("url must not contain a query or fragment")
	}
	portStr := u.Port()
	if portStr == "" {
		if scheme == "http" {
			portStr = "8080"
		} else {
			portStr = "1080"
		}
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fail("invalid port %q", portStr)
	}
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		return fail("IPv6 proxy address is not supported by the engine (only IPv4 or a hostname)")
	}
	var username, password string
	hasAuth := false
	if u.User != nil {
		username = u.User.Username()
		pw, hasPW := u.User.Password()
		if username == "" {
			return fail("url specifies a password without a username")
		}
		password = pw
		_ = hasPW
		hasAuth = true
		if len(username) > 255 || len(password) > 255 {
			return fail("username and password must not exceed 255 bytes")
		}
	}
	timeout := 10 * time.Second
	if p.Timeout != 0 {
		timeout = time.Duration(p.Timeout)
		if timeout < time.Second || timeout > 120*time.Second {
			return fail("timeout must be between 1s and 120s, got %s", timeout)
		}
	}
	remoteDNS := scheme == "socks5h" || scheme == "http"
	authPart := ""
	if hasAuth {
		authPart = username
		if _, hasPW := u.User.Password(); hasPW {
			authPart += ":***"
		}
		authPart += "@"
	}
	label := fmt.Sprintf("%s://%s%s:%d", scheme, authPart, host, port)
	return ProxyEntry{
		Name:      name,
		Scheme:    scheme,
		Host:      host,
		Port:      port,
		Username:  username,
		Password:  password,
		HasAuth:   hasAuth,
		RemoteDNS: remoteDNS,
		Timeout:   timeout,
		Label:     label,
	}, nil
}

type compiler struct {
	plan     *Plan
	cfg      *Config
	problems []string

	defaultProxy string
	udpProxy     string
	ipv6Proxy    string
	dnsProxy     string
}

func (c *compiler) addProblem(format string, args ...any) {
	c.problems = append(c.problems, fmt.Sprintf(format, args...))
}

func (c *compiler) warn(format string, args ...any) {
	c.plan.Warnings = append(c.plan.Warnings, fmt.Sprintf(format, args...))
}

func (c *compiler) proxyByName(name string) *ProxyEntry {
	for i := range c.plan.Proxies {
		if c.plan.Proxies[i].Name == name {
			return &c.plan.Proxies[i]
		}
	}
	return nil
}

// proxyFor resolves the proxy for a proxy action: explicit rule proxy, then
// engine.proxy, then the only configured proxy.
func (c *compiler) proxyFor(explicit, what string) (string, bool) {
	if explicit != "" {
		if c.proxyByName(explicit) == nil {
			c.addProblem("%s: proxy %q not found in the proxies section", what, explicit)
			return "", false
		}
		return explicit, true
	}
	if c.cfg.Engine.Proxy != "" {
		return c.cfg.Engine.Proxy, true
	}
	switch len(c.plan.Proxies) {
	case 0:
		c.addProblem("%s: a proxy is required, but the proxies section is empty", what)
		return "", false
	case 1:
		return c.plan.Proxies[0].Name, true
	default:
		names := make([]string, 0, len(c.plan.Proxies))
		for _, p := range c.plan.Proxies {
			names = append(names, p.Name)
		}
		c.addProblem("%s: no proxy specified (engine.proxy is not set and there are multiple proxies: %s)", what, strings.Join(names, ", "))
		return "", false
	}
}

func (c *compiler) compile() {
	e := &c.cfg.Engine

	// 1. allow_lan: LAN and loopback always direct.
	if e.AllowLAN {
		c.plan.Rules = append(c.plan.Rules, CompiledRule{
			Origin:        "LAN (engine.allow_lan)",
			ProcessName:   "*",
			TargetHosts:   LANHosts,
			TargetPorts:   "*",
			TargetDomains: "*",
			Protocol:      ProtoBoth,
			Action:        ActionDirect,
		})
	}

	// 2. User rules in YAML order.
	hasDomainRule := false
	enabledIdx := make([]int, 0, len(c.cfg.Rules))
	for i, r := range c.cfg.Rules {
		if r.IsEnabled() {
			enabledIdx = append(enabledIdx, i)
		} else {
			c.plan.UserDisabled++
		}
	}
	lastEnabled := -1
	if len(enabledIdx) > 0 {
		lastEnabled = enabledIdx[len(enabledIdx)-1]
	}
	for _, idx := range enabledIdx {
		rule := c.cfg.Rules[idx]
		label := fmt.Sprintf("rule #%d", idx+1)
		if strings.TrimSpace(rule.Name) != "" {
			label = fmt.Sprintf("rule #%d %q", idx+1, strings.TrimSpace(rule.Name))
		}
		cr, ok := c.compileUserRule(rule, label)
		if !ok {
			continue
		}
		if len(rule.Domains) > 0 {
			hasDomainRule = true
		}
		// Warn when a fully open wildcard rule will be deferred to the end
		// by the engine (it only counts as an unfiltered fallback).
		openWildcard := cr.ProcessName == "*" && cr.TargetHosts == "*" && cr.TargetPorts == "*" && cr.TargetDomains == "*"
		if openWildcard && idx != lastEnabled {
			c.warn("%s: a rule without a process or filters (process: \"*\" and no domains/ips/ports) is evaluated last by the engine, so it works as a fallback rather than in list order", label)
		}
		cr.Origin = label
		cr.IsUserRule = true
		c.plan.Rules = append(c.plan.Rules, cr)
		c.plan.UserEnabled++
		if cr.Action == ActionProxy && cr.Protocol != ProtoTCP {
			c.plan.UDPRequired[cr.Proxy] = true
		}
	}

	// 3. DNS policy (port 53), before the UDP policy so udp: block does not
	// cut off direct DNS.
	switch e.DNS {
	case "direct":
		c.plan.Rules = append(c.plan.Rules, CompiledRule{
			Origin:        "DNS policy (engine.dns: direct)",
			ProcessName:   "*",
			TargetHosts:   AllHosts,
			TargetPorts:   "53",
			TargetDomains: "*",
			Protocol:      ProtoBoth,
			Action:        ActionDirect,
		})
	case "proxy":
		name, ok := c.proxyFor("", "engine.dns: proxy")
		if ok {
			p := c.proxyByName(name)
			if p != nil && p.EngineType() != TypeSOCKS5 {
				c.addProblem("engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy %q cannot carry UDP DNS. Use dns: direct or a SOCKS5 proxy", name)
				break
			}
			if hasDomainRule {
				c.warn("engine.dns: proxy is enabled, but there are rules with domains: the engine only learns domains from direct DNS answers, so rules with domains will most likely not match when DNS goes through a proxy. Use dns: direct, ips instead of domains, or disable such rules")
			}
			c.dnsProxy = name
			c.plan.UDPRequired[name] = true
			c.plan.Rules = append(c.plan.Rules, CompiledRule{
				Origin:        "DNS policy (engine.dns: proxy, " + name + ")",
				ProcessName:   "*",
				TargetHosts:   AllHosts,
				TargetPorts:   "53",
				TargetDomains: "*",
				Protocol:      ProtoBoth,
				Action:        ActionProxy,
				Proxy:         name,
			})
		}
	}

	// 4. UDP policy.
	switch e.UDP {
	case "block", "direct":
		action := uint32(ActionDirect)
		if e.UDP == "block" {
			action = ActionBlock
		}
		c.plan.Rules = append(c.plan.Rules, CompiledRule{
			Origin:        "UDP policy (engine.udp: " + e.UDP + ")",
			ProcessName:   "*",
			TargetHosts:   AllHosts,
			TargetPorts:   "*",
			TargetDomains: "*",
			Protocol:      ProtoUDP,
			Action:        action,
		})
	case "proxy":
		name, ok := c.proxyFor("", "engine.udp: proxy")
		if ok {
			p := c.proxyByName(name)
			if p != nil && p.EngineType() != TypeSOCKS5 {
				c.addProblem("engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy %q does not support UDP (traffic would silently go direct). Set udp: direct, udp: block, or use a SOCKS5 proxy", name)
				break
			}
			c.udpProxy = name
			c.plan.UDPRequired[name] = true
			c.plan.Rules = append(c.plan.Rules, CompiledRule{
				Origin:        "UDP policy (engine.udp: proxy, " + name + ")",
				ProcessName:   "*",
				TargetHosts:   AllHosts,
				TargetPorts:   "*",
				TargetDomains: "*",
				Protocol:      ProtoUDP,
				Action:        ActionProxy,
				Proxy:         name,
			})
		}
	}

	// 5. IPv6 policy. Placed after the UDP policy, so UDP (including IPv6 UDP)
	// is already decided; this rule effectively handles IPv6 TCP unless
	// udp: proxy in which case the same proxy is used for both.
	switch e.IPv6 {
	case "block", "direct":
		action := uint32(ActionDirect)
		if e.IPv6 == "block" {
			action = ActionBlock
		}
		c.plan.Rules = append(c.plan.Rules, CompiledRule{
			Origin:        "IPv6 policy (engine.ipv6: " + e.IPv6 + ")",
			ProcessName:   "*",
			TargetHosts:   "::/0",
			TargetPorts:   "*",
			TargetDomains: "*",
			Protocol:      ProtoBoth,
			Action:        action,
		})
	case "proxy":
		name, ok := c.proxyFor("", "engine.ipv6: proxy")
		if ok {
			c.ipv6Proxy = name
			c.plan.Rules = append(c.plan.Rules, CompiledRule{
				Origin:        "IPv6 policy (engine.ipv6: proxy, " + name + ")",
				ProcessName:   "*",
				TargetHosts:   "::/0",
				TargetPorts:   "*",
				TargetDomains: "*",
				Protocol:      ProtoBoth,
				Action:        ActionProxy,
				Proxy:         name,
			})
		}
	}

	// 6. Default action. Unfiltered wildcard => engine evaluates it last.
	switch e.DefaultAction {
	case "direct", "block":
		action := uint32(ActionDirect)
		if e.DefaultAction == "block" {
			action = ActionBlock
		}
		c.plan.Rules = append(c.plan.Rules, CompiledRule{
			Origin:        "Default (engine.default_action: " + e.DefaultAction + ")",
			ProcessName:   "*",
			TargetHosts:   "*",
			TargetPorts:   "*",
			TargetDomains: "*",
			Protocol:      ProtoBoth,
			Action:        action,
		})
	case "proxy":
		name, ok := c.proxyFor("", "engine.default_action: proxy")
		if ok {
			c.defaultProxy = name
			c.plan.Rules = append(c.plan.Rules, CompiledRule{
				Origin:        "Default (engine.default_action: proxy, " + name + ")",
				ProcessName:   "*",
				TargetHosts:   "*",
				TargetPorts:   "*",
				TargetDomains: "*",
				Protocol:      ProtoBoth,
				Action:        ActionProxy,
				Proxy:         name,
			})
		}
	}
}

func (c *compiler) compileUserRule(rule Rule, label string) (CompiledRule, bool) {
	cr := CompiledRule{
		ProcessName:   "*",
		TargetHosts:   "*",
		TargetPorts:   "*",
		TargetDomains: "*",
		Protocol:      ProtoBoth,
	}

	cleanList := func(field string, values StringList, forbidSep bool, validate func(string) string) []string {
		var out []string
		for _, raw := range values {
			v := strings.TrimSpace(raw)
			if v == "" {
				c.addProblem("%s: %s: empty value in list", label, field)
				continue
			}
			if forbidSep && strings.ContainsAny(v, ",;") {
				c.addProblem("%s: %s: value %q must not contain \",\" or \";\"", label, field, v)
				continue
			}
			if validate != nil {
				if msg := validate(v); msg != "" {
					c.addProblem("%s: %s: invalid value %q - %s", label, field, v, msg)
					continue
				}
			}
			out = append(out, v)
		}
		return out
	}

	// process
	proc := cleanList("process", rule.Process, true, func(v string) string {
		return ""
	})
	if len(proc) > 0 {
		cr.ProcessName = strings.Join(proc, ";")
	}
	for _, p := range proc {
		if strings.Contains(p, "?") {
			c.warn("%s: \"?\" in process %q is not a wildcard (the engine only supports \"*\")", label, p)
		}
	}

	// ips
	ips := cleanList("ips", rule.IPs, true, func(v string) string {
		if strings.ContainsAny(v, " \t") {
			return "address/prefix must not contain spaces"
		}
		return ""
	})
	if len(ips) > 0 {
		cr.TargetHosts = strings.Join(ips, ";")
	}

	// domains
	domains := cleanList("domains", rule.Domains, true, func(v string) string {
		if strings.ContainsAny(v, " \t/\\") {
			return "domain must not contain spaces or slashes"
		}
		return ""
	})
	if len(domains) > 0 {
		cr.TargetDomains = strings.Join(domains, ";")
	}

	// ports
	ports := cleanList("ports", rule.Ports, true, func(v string) string {
		if !validPortPattern(v) {
			return "expected a number 1-65535, a range like 8000-9000, or *"
		}
		return ""
	})
	if len(ports) > 0 {
		cr.TargetPorts = strings.Join(ports, ";")
	}

	// protocols
	proto, perr := parseProtocols(rule.Protocols)
	if perr != "" {
		c.addProblem("%s: protocols: %s", label, perr)
	} else {
		cr.Protocol = proto
	}

	// action
	action := strings.ToLower(strings.TrimSpace(rule.Action))
	switch action {
	case "proxy":
		cr.Action = ActionProxy
	case "direct":
		cr.Action = ActionDirect
	case "block":
		cr.Action = ActionBlock
	case "":
		c.addProblem("%s: action is not set (proxy, direct or block)", label)
		return cr, false
	default:
		c.addProblem("%s: invalid action %q (proxy, direct or block)", label, rule.Action)
		return cr, false
	}

	if cr.Action == ActionProxy {
		name, ok := c.proxyFor(strings.TrimSpace(rule.Proxy), label)
		if !ok {
			return cr, false
		}
		cr.Proxy = name
		p := c.proxyByName(name)
		if p != nil && p.EngineType() == TypeHTTP && cr.Protocol != ProtoTCP {
			c.addProblem("%s: HTTP proxy %q does not support UDP; use protocols: [tcp] or a SOCKS5 proxy", label, name)
		}
	} else if strings.TrimSpace(rule.Proxy) != "" {
		c.addProblem("%s: the proxy field is only valid with action: proxy", label)
	}
	return cr, true
}

func validPortPattern(s string) bool {
	if s == "*" {
		return true
	}
	if i := strings.IndexByte(s, '-'); i >= 0 {
		if strings.Count(s, "-") != 1 {
			return false
		}
		lo, err1 := strconv.Atoi(s[:i])
		hi, err2 := strconv.Atoi(s[i+1:])
		if err1 != nil || err2 != nil {
			return false
		}
		return lo >= 1 && hi <= 65535 && lo <= hi
	}
	n, err := strconv.Atoi(s)
	return err == nil && n >= 1 && n <= 65535
}

func parseProtocols(values StringList) (uint32, string) {
	if len(values) == 0 {
		return ProtoBoth, ""
	}
	hasTCP, hasUDP, hasBoth := false, false, false
	for _, raw := range values {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "tcp":
			hasTCP = true
		case "udp":
			hasUDP = true
		case "both":
			hasBoth = true
		default:
			return 0, fmt.Sprintf("invalid value %q (allowed: tcp, udp, both)", raw)
		}
	}
	if hasBoth || (hasTCP && hasUDP) {
		return ProtoBoth, ""
	}
	if hasTCP {
		return ProtoTCP, ""
	}
	return ProtoUDP, ""
}

// SortedProxyNames returns proxy names sorted alphabetically (for messages).
func SortedProxyNames(proxies map[string]Proxy) []string {
	names := make([]string, 0, len(proxies))
	for n := range proxies {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
