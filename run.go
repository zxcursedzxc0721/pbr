package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"pbr/internal/config"
	"pbr/internal/engine"
	"pbr/internal/logx"
)

func cmdRun(configPath string, opts *cliOptions) int {
	plan, err := config.Load(configPath)
	if err != nil {
		printConfigError(configPath, err)
		return exitConfig
	}

	levelStr := plan.Config.LogLevel
	if opts.logLevelSet {
		levelStr = opts.logLevel
	}
	level, err := logx.ParseLevel(levelStr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return exitConfig
	}
	logFile := plan.Config.LogFile
	if opts.logFileSet {
		logFile = opts.logFile
	}
	jsonOut := opts.logFormat == "json"
	color := false
	if !jsonOut && !opts.noColor && os.Getenv("NO_COLOR") == "" && stdoutIsConsole() {
		color = enableVT()
	}
	lg, err := logx.New(logx.Options{
		Level: level,
		File:  logFile,
		JSON:  jsonOut,
		Color: color,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		return exitConfig
	}
	defer lg.Close()

	if !isAdmin() {
		lg.Error("Administrator rights are required: WinDivert cannot intercept traffic without them.")
		lg.Error("Close this window, open a terminal as administrator (Win+X, then Terminal (Admin)), and run pbr.exe again.")
		return exitRuntime
	}
	release, err := acquireSingleInstance()
	if err != nil {
		lg.Error(err.Error())
		return exitRuntime
	}
	defer release()

	lg.Info("pbr " + version + " starting")
	lg.Info("Configuration: " + configPath)
	for _, line := range planLines(plan) {
		lg.Info(line)
	}

	loop := newEventLoop(lg, len(plan.UDPRequired) > 0)
	eng, err := engine.Start(engine.Options{
		Proxies:            engineProxies(plan),
		Rules:              engineRules(plan),
		LogEveryConnection: opts.logAllConnections,
		OnLog:              loop.emitLog,
		OnConn:             loop.emitConn,
	})
	if err != nil {
		loop.stop()
		lg.Error(err.Error())
		if dropped := loop.dropped.Load(); dropped > 0 {
			lg.Warn(fmt.Sprintf("%d events were dropped from the log (queue overflow)", dropped))
		}
		return exitRuntime
	}

	lg.Info("pbr is running: traffic is redirected according to the rules. Press Ctrl+C to stop.")
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	signal.Stop(sigCh)

	lg.Info("Stopping...")
	eng.Stop()
	lg.Info("pbr stopped.")
	loop.stop()
	if dropped := loop.dropped.Load(); dropped > 0 {
		lg.Warn(fmt.Sprintf("%d connection events were dropped from the log (queue overflow)", dropped))
	}
	return exitOK
}
