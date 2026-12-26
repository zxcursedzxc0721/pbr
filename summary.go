package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"pbr/internal/config"
	"pbr/internal/engine"
)

func defaultActionText(plan *config.Plan) string {
	switch plan.Config.Engine.DefaultAction {
	case "proxy":
		return "via proxy \"" + plan.DefaultProxy + "\""
	case "block":
		return "block"
	default:
		return "direct"
	}
}

func dnsText(plan *config.Plan) string {
	if plan.Config.Engine.DNS == "proxy" {
		return "via SOCKS5 proxy \"" + plan.DNSProxy + "\" (port 53)"
	}
	return "direct"
}

func udpText(plan *config.Plan) string {
	switch plan.Config.Engine.UDP {
	case "proxy":
		return "via SOCKS5 proxy \"" + plan.UDPProxy + "\""
	case "block":
		return "block"
	default:
		return "direct"
	}
}

func ipv6Text(plan *config.Plan) string {
	switch plan.Config.Engine.IPv6 {
	case "proxy":
		return "via proxy \"" + plan.IPv6Proxy + "\""
	case "block":
		return "block"
	default:
		return "direct"
	}
}

func policySummary(plan *config.Plan) string {
	e := plan.Config.Engine
	parts := []string{
		"default: " + defaultActionText(plan),
		"DNS: " + dnsText(plan),
		"UDP: " + udpText(plan),
		"IPv6: " + ipv6Text(plan),
	}
	if e.AllowLAN {
		parts = append(parts, "LAN and localhost: direct")
	} else {
		parts = append(parts, "LAN: subject to the rules")
	}
	if e.OnUnavailable == "block" {
		parts = append(parts, "proxy unavailable: block")
	}
	return strings.Join(parts, "; ")
}

// planLines renders the proxy list, policy, compiled rules and warnings.
func planLines(plan *config.Plan) []string {
	var lines []string
	if len(plan.Proxies) == 0 {
		lines = append(lines, "Proxies: none")
	} else {
		lines = append(lines, fmt.Sprintf("Proxies (%d):", len(plan.Proxies)))
		for i, p := range plan.Proxies {
			lines = append(lines, fmt.Sprintf("  [%d] %s", i+1, p.Describe()))
		}
	}
	lines = append(lines, "Policy: "+policySummary(plan))
	lines = append(lines, fmt.Sprintf("Engine rules (%d, evaluated in order, first match wins):", len(plan.Rules)))
	for i, r := range plan.Rules {
		lines = append(lines, fmt.Sprintf("  %2d. %s", i+1, r.Describe()))
	}
	if plan.UserDisabled > 0 {
		lines = append(lines, fmt.Sprintf("Disabled user rules: %d", plan.UserDisabled))
	}
	if len(plan.Warnings) > 0 {
		lines = append(lines, "Warnings:")
		for _, w := range plan.Warnings {
			lines = append(lines, "  ! "+w)
		}
	}
	return lines
}

func engineProxies(plan *config.Plan) []engine.ProxySpec {
	specs := make([]engine.ProxySpec, 0, len(plan.Proxies))
	for _, p := range plan.Proxies {
		specs = append(specs, engine.ProxySpec{
			Name:      p.Name,
			Host:      p.Host,
			Port:      p.Port,
			Username:  p.Username,
			Password:  p.Password,
			Type:      p.EngineType(),
			RemoteDNS: p.RemoteDNS,
		})
	}
	return specs
}

func engineRules(plan *config.Plan) []engine.RuleSpec {
	specs := make([]engine.RuleSpec, 0, len(plan.Rules))
	for _, r := range plan.Rules {
		specs = append(specs, engine.RuleSpec{
			Origin:            r.Origin,
			Process:           r.ProcessName,
			Hosts:             r.TargetHosts,
			Ports:             r.TargetPorts,
			Domains:           r.TargetDomains,
			Protocol:          r.Protocol,
			Action:            r.Action,
			Proxy:             r.Proxy,
			LocalhostViaProxy: r.LocalhostViaProxy,
		})
	}
	return specs
}

// validateTarget checks that target is "host:port" with a valid port.
func validateTarget(target string) error {
	host, portStr, err := net.SplitHostPort(target)
	if err != nil || strings.TrimSpace(host) == "" {
		return fmt.Errorf("invalid target address %q: expected host:port, for example example.com:443", target)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port in --target %q (expected 1-65535)", target)
	}
	return nil
}
