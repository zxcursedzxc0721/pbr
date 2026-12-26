package main

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"pbr/internal/config"
	"pbr/internal/logx"
	"pbr/internal/probe"
)

func printConfigError(path string, err error) {
	fmt.Fprintf(os.Stderr, "Configuration error in file %s:\n", path)
	var ve *config.ValidationError
	if errors.As(err, &ve) {
		for _, p := range ve.Problems {
			fmt.Fprintln(os.Stderr, "  - "+p)
		}
		return
	}
	fmt.Fprintln(os.Stderr, "  "+err.Error())
}

func cmdCheck(configPath string, opts *cliOptions) int {
	plan, err := config.Load(configPath)
	if err != nil {
		printConfigError(configPath, err)
		return exitConfig
	}
	target := config.DefaultTarget
	if opts.targetSet {
		target = opts.target
	}
	if err := validateTarget(target); err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return exitConfig
	}

	cl, err := logx.New(logx.Options{Level: logx.Info, Out: os.Stdout, Source: logx.SourceCheck})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return exitConfig
	}
	defer cl.Close()

	cl.Info(fmt.Sprintf("pbr %s - configuration check", version))
	cl.Info("File: " + configPath)
	cl.Info("Configuration: valid.")
	for _, line := range planLines(plan) {
		cl.Info(line)
	}

	if len(plan.Proxies) == 0 {
		cl.Info("Proxy check: no proxies configured, nothing to check.")
		cl.Info("Check passed.")
		return exitOK
	}

	type outcome struct {
		idx int
		res probe.Result
	}
	ch := make(chan outcome, len(plan.Proxies))
	var wg sync.WaitGroup
	for i := range plan.Proxies {
		p := plan.Proxies[i]
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			proto := "socks5"
			if p.EngineType() == config.TypeHTTP {
				proto = "http"
			}
			var auth *probe.Auth
			if p.HasAuth {
				auth = &probe.Auth{Username: p.Username, Password: p.Password}
			}
			res := probe.Check(proto, p.Addr(), auth, p.RemoteDNS, target, p.Timeout)
			ch <- outcome{idx: idx, res: res}
		}(i)
	}
	wg.Wait()
	close(ch)
	results := make([]probe.Result, len(plan.Proxies))
	for o := range ch {
		results[o.idx] = o.res
	}

	cl.Info(fmt.Sprintf("Proxy check (target: %s):", target))
	failed := false
	for i, p := range plan.Proxies {
		r := results[i]
		if !r.OK() {
			failed = true
			cl.Error(fmt.Sprintf("[FAIL] %s (%s): %v", p.Name, p.Addr(), r.Err))
			continue
		}
		proxyOK := true
		line := fmt.Sprintf("[OK] %s (%s): TCP %d ms, tunnel %d ms", p.Name, p.Addr(), r.TCPMs, r.TunnelMs)
		if r.UDPSupport != nil {
			switch {
			case *r.UDPSupport:
				line += ", UDP ASSOCIATE: supported"
			case plan.UDPRequired[p.Name]:
				proxyOK = false
				line += ", UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)"
			default:
				line += ", UDP ASSOCIATE: not supported (not critical: UDP will not use this proxy)"
			}
		}
		if proxyOK {
			cl.Info(line)
		} else {
			failed = true
			cl.Error(line)
		}
	}
	if failed {
		cl.Error("Check failed: fix the problems above and run pbr.exe check again.")
		return exitCheckFail
	}
	cl.Info("Check passed: all proxies are reachable.")
	return exitOK
}
