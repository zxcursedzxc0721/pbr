package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pbr/internal/logx"
)

const (
	version       = "1.0.0"
	engineVersion = "4.4.0"
)

// Exit codes.
const (
	exitOK        = 0
	exitConfig    = 1
	exitRuntime   = 2
	exitCheckFail = 3
)

type cliOptions struct {
	command           string
	commandSet        bool
	configPath        string
	configSet         bool
	logLevel          string
	logLevelSet       bool
	logFile           string
	logFileSet        bool
	logFormat         string
	logFormatSet      bool
	logAllConnections bool
	noColor           bool
	target            string
	targetSet         bool
	help              bool
	version           bool
}

func main() {
	setupConsoleUTF8()
	code := runCLI(os.Args[1:])
	os.Exit(code)
}

func runCLI(args []string) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error: "+err.Error())
		fmt.Fprintln(os.Stderr, "Hint: pbr.exe help")
		return exitConfig
	}
	if opts.help || opts.command == "help" {
		printHelp()
		return exitOK
	}
	if opts.version || opts.command == "version" {
		fmt.Printf("pbr %s (engine ProxyBridgeCore %s, embedded)\n", version, engineVersion)
		return exitOK
	}
	cmd := opts.command
	if cmd == "" {
		cmd = "run"
	}
	if cmd == "check" {
		if opts.logLevelSet || opts.logFileSet || opts.logFormatSet || opts.logAllConnections {
			fmt.Fprintln(os.Stderr, "Error: logging options (--log-*) apply only to run")
			return exitConfig
		}
	} else {
		if opts.targetSet {
			fmt.Fprintln(os.Stderr, "Error: --target applies only to the check command")
			return exitConfig
		}
	}

	configPath := opts.configPath
	if !opts.configSet {
		found := findDefaultConfig()
		if found == "" {
			if cmd == "check" {
				fmt.Fprintln(os.Stderr, "Error: no configuration file specified. Use: pbr.exe check -c pbr.yaml")
			} else {
				fmt.Fprintln(os.Stderr, "Error: no configuration file specified, and pbr.yaml was not found next to pbr.exe or in the current directory.")
				fmt.Fprintln(os.Stderr, "Use: pbr.exe -c pbr.yaml  (see pbr.exe help)")
			}
			return exitConfig
		}
		configPath = found
	}
	absPath, err := filepath.Abs(configPath)
	if err == nil {
		configPath = absPath
	}

	if cmd == "check" {
		return cmdCheck(configPath, opts)
	}
	return cmdRun(configPath, opts)
}

// findDefaultConfig looks for pbr.yaml next to the executable, then in the
// current working directory.
func findDefaultConfig() string {
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "pbr.yaml"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "pbr.yaml"))
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func parseArgs(args []string) (*cliOptions, error) {
	o := &cliOptions{logFormat: "text"}
	positionalOnly := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !positionalOnly && arg == "--" {
			positionalOnly = true
			continue
		}
		if !positionalOnly && strings.HasPrefix(arg, "-") && arg != "-" {
			name, val, hasVal := arg, "", false
			if idx := strings.IndexByte(arg, '='); idx > 0 {
				name, val, hasVal = arg[:idx], arg[idx+1:], true
			}
			needValue := func() (string, error) {
				if hasVal {
					return val, nil
				}
				if i+1 >= len(args) {
					return "", fmt.Errorf("option %s requires a value", name)
				}
				i++
				return args[i], nil
			}
			noValue := func() error {
				if hasVal {
					return fmt.Errorf("option %s does not accept a value", name)
				}
				return nil
			}
			switch name {
			case "-h", "--help":
				o.help = true
			case "--version":
				o.version = true
			case "-c", "--config":
				v, err := needValue()
				if err != nil {
					return nil, err
				}
				if strings.TrimSpace(v) == "" {
					return nil, fmt.Errorf("option %s: empty configuration path", name)
				}
				o.configPath, o.configSet = v, true
			case "--log-level":
				v, err := needValue()
				if err != nil {
					return nil, err
				}
				if _, err := logx.ParseLevel(v); err != nil {
					return nil, fmt.Errorf("--log-level: %v", err)
				}
				o.logLevel, o.logLevelSet = strings.ToLower(strings.TrimSpace(v)), true
			case "--log-file":
				v, err := needValue()
				if err != nil {
					return nil, err
				}
				o.logFile, o.logFileSet = v, true
			case "--log-format":
				v, err := needValue()
				if err != nil {
					return nil, err
				}
				v = strings.ToLower(strings.TrimSpace(v))
				if v != "text" && v != "json" {
					return nil, fmt.Errorf("--log-format: invalid value %q (text or json)", v)
				}
				o.logFormat, o.logFormatSet = v, true
			case "--log-all-connections", "--log-connections":
				if err := noValue(); err != nil {
					return nil, err
				}
				o.logAllConnections = true
			case "--no-color":
				if err := noValue(); err != nil {
					return nil, err
				}
				o.noColor = true
			case "--target":
				v, err := needValue()
				if err != nil {
					return nil, err
				}
				o.target, o.targetSet = v, true
			default:
				return nil, fmt.Errorf("unknown option %q", name)
			}
			continue
		}
		// Positional argument: a command name or the config path.
		if !o.commandSet {
			switch arg {
			case "run", "check", "version", "help":
				o.command, o.commandSet = arg, true
				continue
			}
		}
		if o.configSet {
			return nil, fmt.Errorf("unexpected argument %q (configuration file already specified: %s)", arg, o.configPath)
		}
		o.configPath, o.configSet = arg, true
	}
	return o, nil
}

func printHelp() {
	fmt.Print(`pbr ` + version + ` - a small wrapper around the ProxyBridge engine (WinDivert) for Windows

Usage:
  pbr.exe [run] -c <file> [options]                 start traffic redirection
  pbr.exe check -c <file> [--target host:port]     validate config and proxy availability
  pbr.exe version                                  print version
  pbr.exe help                                     print this help

Examples:
  pbr.exe -c pbr.yaml
  pbr.exe run -c pbr.yaml --log-level debug
  pbr.exe run -c pbr.yaml --log-file pbr.log --log-format json
  pbr.exe check -c pbr.yaml
  pbr.exe check -c pbr.yaml --target 1.1.1.1:443

Run options:
  -c, --config <file>        YAML configuration (default: pbr.yaml next to
                             pbr.exe, then in the current directory)
  --log-level <level>        debug, info, warning or error (overrides log_level)
  --log-file <file>          also write logs to a file (overrides log_file;
                             an empty value disables file logging)
  --log-format <format>      text (default) or json (one object per line)
  --log-all-connections      log every connection instead of only the first
                             one per process and destination (INFO level; at
                             DEBUG level repeated connections from the same
                             client to the same destination are logged once)
  --no-color                 disable colors (colors are also disabled by
                             NO_COLOR or when output is not a terminal)

Check options:
  --target <host:port>       target for the tunnel test (default: example.com:443)
  --no-color                 accepted for compatibility (check output is plain)

Exit codes:
  0 - success
  1 - argument or configuration error
  2 - missing administrator rights, driver/engine error, or startup failure
  3 - check failed

Run requires administrator rights: WinDivert intercepts traffic at the kernel
level. Open a terminal as administrator (Win+X, then Terminal (Admin)).
Press Ctrl+C to stop; pbr shuts the engine down cleanly.

The check command does not require administrator rights and does not load the
driver: it validates the configuration, prints the resulting engine rules and
probes every proxy (SOCKS5 CONNECT and username/password auth, UDP ASSOCIATE,
HTTP CONNECT).

The configuration format is described in config.example.yaml and README.md.
`)
}
