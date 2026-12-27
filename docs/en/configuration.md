[← Back to README](../../README.md) · English | [Русский](../ru/configuration.md)

# Configuration Reference

This is a step-by-step guide to the `pbr.yaml` configuration file for
`pbr.exe` 1.0.0. It explains **every field**: what it does, which values are
allowed, default values, and the caveats to watch for.

If you are in a hurry: copy one of the ready-made [templates](#ready-made-templates),
change the proxy port and the process list, then run
`pbr.exe check -c pbr.yaml`. If `check` prints `Configuration: valid.` and every
proxy is marked `[OK]`, start `pbr.exe run -c pbr.yaml` from an administrator
terminal.

> The examples below use a proxy at `127.0.0.1:1080`. If your proxy listens on a
> different address or port, change the `url` line.
>
> All program output and logs are in English (plain ASCII, no emojis or
> decorative separators). Output examples below are shown exactly as `pbr`
> prints them.

## Contents

- [What pbr does](#what-pbr-does)
- [YAML rules](#yaml-rules)
- [File structure](#file-structure)
- [The `engine` section](#the-engine-section)
- [The `proxies` section](#the-proxies-section)
- [The `rules` section](#the-rules-section)
- [The order in which rules actually run](#the-order-in-which-rules-actually-run)
- [Ready-made templates](#ready-made-templates)
- [Commands, options, and check output](#commands-options-and-check-output)
- [Configuration errors and FAQ](#configuration-errors-and-faq)
- [Checklist before running](#checklist-before-running)
- [What pbr cannot do](#what-pbr-cannot-do)
- [Where to look next](#where-to-look-next)

## What pbr does

`pbr` intercepts Windows network connections and decides for each connection:
**through a proxy**, **direct**, or **block**. The decision is made by rules
from top to bottom: the **first matching** rule wins.

`pbr` does not decrypt anything: HTTPS traffic goes through the tunnel as is.
It looks only at the process, address, domain, port, and protocol of a
connection.

Key facts to remember:

- `pbr check` validates the configuration and proxies. No administrator rights
  are needed.
- `pbr run` (or just `pbr.exe -c pbr.yaml`) enables interception. Administrator
  rights are required.
- Stop with **Ctrl+C** in the console window where `pbr` is running.
- One `pbr` instance per machine. Do not run it alongside the `ProxyBridgeSvc`
  service or the GUI ProxyBridge application: two WinDivert interceptors
  interfere with each other.
- Configuration changes take effect only after restarting `pbr`; there is no hot
  reload.
- Logging settings (`log_level`, `log_file`) are **top-level keys**, not part of
  the `engine` section.

## YAML rules

The configuration is an ordinary YAML text file. Five things are enough to get
started:

1. **Indentation must use spaces only.** Tabs are forbidden. The usual style is
   two spaces per level.
2. A colon followed by a space starts a key: `key: value`.
3. A list uses a hyphen and a space, or the inline form:

   ```yaml
   process:
     - chrome.exe
     - Telegram.exe
   ```

   ```yaml
   process: [chrome.exe, Telegram.exe]
   ```

4. A comment starts with `#` and is ignored to the end of the line.
5. **Quoting.** If a value contains `*`, a backslash `\`, a colon, or spaces, put
   it in quotes. For Windows paths, single quotes are convenient:

   ```yaml
   process:
     - "app*.exe"
     - 'C:\Program Files\App\app.exe'
   ```

Three more important points:

- **Do not repeat the same key twice** (for example, two `rules:` sections).
  Duplicate keys are invalid YAML.
- Only the top-level keys `log_level`, `log_file`, `engine`, `proxies`, and
  `rules` and only the fields described below are allowed. A typo in a field
  name (or a removed field) is a configuration error, not something silently
  ignored.
- After every edit, run:

  ```powershell
  .\pbr.exe check -c pbr.yaml
  ```

## File structure

The configuration has three sections and two top-level logging settings:

```yaml
log_level: info       # logging level (top level, not inside engine)
log_file: ""          # log file; empty means console only

engine:
  ...

proxies:
  ...

rules:
  ...
```

- `log_level` and `log_file` are **separate top-level keys**. They are written
  without indentation, at the same level as `engine:`, `proxies:`, and `rules:`.
- Logging used to be configured inside the `engine` section (a nested `log`
  section). That section has been removed: if it is left inside `engine`,
  configuration validation fails with an unknown-field error. See
  [Logging keys](#logging-keys-log_level-and-log_file-top-level) and the
  dedicated [Logging](logging.md) page.
- The order of top-level sections and keys does not matter in YAML:
  `log_level` and `log_file` may appear before `engine:`, after it, or at the end
  of the file. In the templates below they are placed after the `engine` block
  for clarity.
- Sections may be omitted; defaults apply to omitted fields. For real work
  through a proxy you usually need all three sections — `engine`, `proxies`, and
  `rules` (an empty rule list is written as `rules: []`).

The smallest complete configuration:

```yaml
engine:
  default_action: direct
  dns: direct
  udp: direct
  ipv6: direct
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 10s

rules:
  - name: "Chrome via proxy"
    process: ["chrome.exe"]
    protocols: [tcp]
    action: proxy
    proxy: main
```

Here everything that is not `chrome.exe` goes direct. The [templates](#ready-made-templates)
below cover the common scenarios in more detail.

## The `engine` section

```yaml
engine:
  default_action: direct     # proxy | direct | block
  proxy: main                # proxy name from the proxies section
  dns: direct                # direct | proxy
  udp: direct                # proxy | direct | block
  ipv6: direct               # proxy | direct | block
  allow_lan: true            # true | false
  on_unavailable: block      # only block is supported
```

This section has **no** logging settings. `log_level` and `log_file` are written
at the top level of the file.

### `default_action`

What to do with traffic that matches no rule:

- `proxy` — send it through a proxy. **This is the default when the field is
  omitted.**
- `direct` — send it directly, without a proxy.
- `block` — block it.

How to choose:

- **Only selected applications through a proxy** (a browser, Telegram, a
  downloader) -> `default_action: direct` plus rules with `action: proxy`.
- **All traffic through a proxy** -> `default_action: proxy` plus `action: direct`
  exception rules for traffic that should not use the proxy.
- `block` — when you want to block all traffic except what is allowed by rules.

### `proxy`

The name of an entry from the `proxies` section (for example, `main`). It is
used for:

- `default_action: proxy`;
- `dns: proxy`;
- `udp: proxy`;
- `ipv6: proxy`;
- rules with `action: proxy` that do not name their own `proxy`.

Proxy selection order:

1. If the rule specifies `proxy: name`, that proxy is used.
2. Otherwise, `engine.proxy`.
3. If `engine.proxy` is not set but the configuration has exactly one proxy,
   that proxy is used.
4. If there are several proxies, `engine.proxy` is not set, and the rule does
   not name its own proxy, validation fails with a configuration error; write
   the proxy name explicitly.

For beginners: **write the name explicitly**, even when there is only one proxy.

### `dns`

What to do with DNS queries (port 53, TCP and UDP):

- `direct` — DNS queries go direct, as usual. **This is the default.** It is
  required for domain rules (`domains`).
- `proxy` — DNS goes through a SOCKS5 proxy (port 53, TCP+UDP). Requires a
  SOCKS5 proxy that supports UDP ASSOCIATE; an HTTP proxy is not suitable.

Important: `dns: proxy` breaks rules based on `domains`, because the engine
learns domains only from direct DNS answers. `pbr` prints a warning about this
during `check`. If you use domain rules, keep `dns: direct`.

The DNS policy (port 53) is evaluated **before** the UDP policy. Therefore
`dns: direct` with `udp: block` keeps normal DNS working.

### `udp`

The policy for all UDP traffic (QUIC, games, calls, and so on):

- `proxy` — all UDP through a proxy. **This is the default.** Requires a SOCKS5
  proxy with UDP ASSOCIATE; HTTP proxies cannot carry UDP. If the proxy does not
  support UDP ASSOCIATE, `check` fails when UDP actually has to go through that
  proxy.
- `direct` — all UDP direct, bypassing the proxy.
- `block` — block all UDP. Browsers then fall back from QUIC to TCP through the
  proxy; this is convenient for TCP-only proxies (for example, Tor) and prevents
  direct UDP leaks.

How this interacts with rules:

1. Your rules are checked **before** the UDP policy. If a rule for an application
   allows `udp` (or `both`) and sends it through a SOCKS5 proxy with UDP, that
   application's UDP follows the rule rather than the policy.
2. The DNS policy (port 53) comes **before** the UDP policy. Even with
   `udp: block`, normal DNS works when `dns: direct`.
3. If your proxy is TCP-only, set `udp: block` (recommended: no leaks) or
   `udp: direct` (UDP bypasses the proxy).
4. If the configuration contains only an HTTP proxy, the default `udp: proxy`
   produces `engine.udp: proxy requires a SOCKS5 proxy: ...`. For an HTTP proxy,
   always set `udp: block` or `udp: direct`.

### `ipv6`

The policy for IPv6 traffic:

- `proxy` — all IPv6 through a proxy. **This is the default.**
- `direct` — all IPv6 directly.
- `block` — block all IPv6.

The IPv6 policy is evaluated after the UDP policy. If UDP goes through a proxy
(`udp: proxy`), IPv6 UDP also goes through the proxy; the IPv6 policy handles the
remaining IPv6 traffic (mostly TCP). If you want "everything through the proxy"
but the proxy does not support IPv6, set `ipv6: block`; otherwise some
connections may try to go direct over IPv6 or hang.

If only selected applications go through the proxy, `ipv6: direct` is usually
right. User rules are evaluated before the IPv6 policy, so IPv6 traffic of a
selected application still follows its rule.

### `allow_lan`

- `true` — **the default**. A first rule sends "LAN and localhost direct":
  private ranges (`127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`,
  `192.168.0.0/16`, `169.254.0.0/16`, `100.64.0.0/10`, `224.0.0.0/4`,
  `255.255.255.255`, `::1`, `fe80::/10`, `fc00::/7`, `ff00::/8`), including
  connections to `127.0.0.1`.
- `false` — this rule is not created, and local addresses are also subject to
  your rules and policies. Not recommended for beginners.

Because of `allow_lan: true`, local connections from applications to services on
the same computer (for example, a local API or database on `127.0.0.1`) always go
direct.

### `on_unavailable`

The only working value is `block` (also the default): if the proxy does not
answer, connections assigned to the proxy are **not established** and do not
leak direct. The engine does not support `direct`, and `check` reports:

```text
engine.on_unavailable: value "direct" is not supported by the engine: when the proxy is unavailable, connections are not established (behavior "block"). Keep block
```

This affects only traffic that is supposed to go through the proxy. With
`default_action: direct`, an unavailable proxy breaks only the applications that
are routed through the proxy by rules; the rest of the internet keeps working.
See [Troubleshooting](troubleshooting.md#proxy-is-unavailable-while-pbr-is-running).

### Logging keys: `log_level` and `log_file` (top level)

Logging settings live at the **top level** of the file:

```yaml
log_level: info            # debug | info | warning | error (default: info)
log_file: ""               # empty means console only (default)
```

The old nested logging section inside `engine` has been removed. If it is still
in the file, validation fails with an unknown-field error; move the settings to
the top level (no indentation).

#### `log_level`

Allowed values (case-insensitive): `debug`, `info`, `warning`, `error`. An empty
value means `info`. Abbreviated forms are not accepted; write `warning` in full.

- `debug` — everything, including raw engine lines with source `engine` and
  service messages hidden at other levels. Use it for diagnostics. At this
  level, repeated connection events from the same process, PID, protocol,
  destination, and port are logged only once.
- `info` — **the default**. Connections, warnings, errors, startup, and stop.
- `warning` — warnings and errors only.
- `error` — errors only.

The `--log-level` command-line flag overrides `log_level` for `run` (same
values).

#### `log_file`

An empty string (`""`) means console only (the default). If a path is set, the
log is **appended** to the file in addition to the console, without colors;
parent directories are created automatically. The file format matches the
console format: plain text, or JSON Lines when started with
`--log-format json`.

Example:

```yaml
log_level: warning
log_file: 'C:\apps\pbr\pbr.log'
```

Quote the path (especially if it contains spaces or backslashes). The
`--log-file` flag overrides `log_file` at startup; an empty value
(`--log-file=`) disables file logging even when `log_file` is set in the
configuration.

Logging flags (`--log-level`, `--log-file`, `--log-format`,
`--log-all-connections`) work only with the `run` command. `check` rejects them
with `Error: logging options (--log-*) apply only to run`. The output of `check`
is always plain text (source `check`), without colors and without JSON; the
`log_level` value in the configuration is still validated.

See [Logging](logging.md) for the full format, folding, and JSON details.

## The `proxies` section

```yaml
proxies:
  main:                        # proxy name, chosen by you
    url: socks5h://127.0.0.1:1080
    timeout: 30s
```

- **Proxy name** — any key (`main`, `work`, `corp`, ...). `engine.proxy` and the
  `proxy:` field of rules refer to it. At most 32 proxies. YAML order is
  preserved in `check` output.
- `url` — proxy address (required).
- `timeout` — probe timeout for `pbr check`, from `1s` to `120s`. Default `10s`.
  You can write `30s` (seconds), `1m` (one minute), or just `30`, which also means
  seconds. **This timeout does not affect traffic redirection in `run`**; it
  only affects the `check` probe.

### URL schemes

| Scheme | Proxy type | Who resolves the domain | Default port | UDP |
|---|---|---|---|---|
| `socks5://host:port` | SOCKS5 | first locally, then the proxy | 1080 | yes, if the proxy supports UDP ASSOCIATE |
| `socks5h://host:port` | SOCKS5 | the proxy (the domain is sent as is) | 1080 | yes, if the proxy supports UDP ASSOCIATE |
| `http://host:port` | HTTP CONNECT | the proxy (CONNECT with a domain) | 8080 | **no, TCP only** |

- `socks5h://` is usually the best choice for a normal SOCKS5 proxy: DNS queries
  do not leak to the local provider.
- `https://` **is not supported** (the engine only speaks HTTP CONNECT without
  TLS). `check` rejects it.
- The `url` must not contain a path, `?parameters`, or a `#fragment`. Only the
  scheme, credentials (if any), host, and port.
- The proxy host is an IPv4 address or a hostname. **IPv6 literals in `url` are
  not supported** by the engine (even for a local proxy on `::1`).
- The port may be omitted; the default port is used (`1080` for SOCKS5, `8080`
  for HTTP).

### Proxy username and password

```yaml
proxies:
  work:
    url: "socks5h://user:pass@proxy.example.com:1080"
```

Special characters in the username and password must be URL-encoded:

| Character | Replacement |
|---|---|
| `@` | `%40` |
| `:` | `%3A` |
| `#` | `%23` |
| `%` | `%25` |
| `/` | `%2F` |

Example: username `user`, password `p@ss:word` ->
`socks5h://user:p%40ss%3Aword@proxy.example.com:1080`.
In `check` output and in logs the password is masked (`user:***@`).

> Security: usernames and passwords are stored in plain text in the YAML file.
> Do not publish your configuration or give untrusted people access to it.

### How `check` validates proxies

See [Proxies](proxies.md#how-check-probes-proxies) for the probe steps and
typical `check` messages.

## The `rules` section

Each rule is an item of the `rules` list. Example with every field:

```yaml
rules:
  - name: "Chrome to selected sites"    # label, does not affect matching
    enabled: true                         # false disables the rule
    process:                              # which processes
      - "chrome.exe"
    domains:                              # which domains
      - "example.com"
      - "*.example.org"
    ips:                                  # which IP addresses and subnets
      - "93.184.216.34"
      - "10.0.0.0/8"
    ports:                                # which ports
      - "443"
      - "8000-9000"
    protocols: [tcp]                      # tcp | udp | both
    action: proxy                         # proxy | direct | block (required)
    proxy: main                           # only needed for action: proxy
```

You do not have to fill in every field. The fewer conditions, the broader the
rule. **Do not copy this example as is**: it restricts Chrome by domains, IPs,
and ports at the same time.

### How a rule decides whether a connection matches

All filled groups are combined with **AND**, except for one pair:

```text
process is in process
  AND
(address is in ips  OR  domain is in domains)
  AND
port is in ports
  AND
protocol is in protocols
```

The exception: `ips` and `domains` form one combined "where" condition, so a
connection matches if its **IP or its domain** matches (not necessarily both).

An omitted group means "any":

- no `process` -> any process;
- no `ips` and no `domains` -> any address;
- no `ports` -> any port;
- no `protocols` -> both TCP and UDP.

Within one field, values are combined with **OR**: matching one list item is
enough.

### `name`

A label for humans. It appears in `check` output and in warnings. Optional.

### `enabled`

`true` (default) — the rule works. `false` — the rule is skipped and not passed
to the engine. `check` reports disabled rules in a `Disabled user rules: N`
line, which is printed only when such rules exist.

### `process`

A list of executable names, wildcards, or full paths (case-insensitive).
See [Rules](rules.md#process) for the matching table.

- Only `*` is a wildcard (zero or more arbitrary characters); `?` is literal and
  triggers a warning.
- Regular expressions are not supported and there is no `process_regex` field.
- If the pattern contains `\` or `/`, it is matched against the full path;
  otherwise against the file name only.
- Do not put several names in one value separated by commas or semicolons; each
  name is a separate list item.
- Child processes have their own executable names and need their own `process`
  entries.

### `domains`

A list of domains (case-insensitive); spaces and slashes inside a value are
rejected. See [Rules](rules.md#domains) for details.

- `example.com` — exactly this domain.
- `*.example.com` — all subdomains plus `example.com` itself.
- `*` — any domain (same as omitting `domains`).
- General wildcards work too: `*google*` matches any domain containing `google`.

Limitations and caveats:

- Domains are learned from DNS answers that go **direct** (port 53). Therefore:
  - `dns: direct` is required; with `dns: proxy`, domain rules will almost
    certainly not match (`pbr` prints a warning);
  - DoH/DoT (DNS-over-HTTPS/TLS, "secure DNS" in a browser), manual `hosts`
    entries, and connections to an already known IP can bypass detection, and
    the domain rule will not match;
  - if an application cached an IP before `pbr` started, the engine flushes the
    Windows DNS cache at startup, but if problems persist, close and restart the
    application or run `ipconfig /flushdns`.
- For rules where reliability matters (for example, banks or specific
  services), also duplicate domains as addresses in `ips`, or use `ips` only.

### `ips`

A list of addresses and patterns. Spaces, commas, and semicolons inside a value
are rejected.

- `93.184.216.34` — a single IPv4 address;
- `10.0.0.0/8`, `192.168.1.0/24` — a subnet (CIDR);
- `192.168.1.5/32` — a single address in CIDR form;
- `192.168.*.*` — an octet pattern;
- `2001:db8::/32`, `2001:db8::1` — IPv6 addresses and prefixes;
- `*` — any address (same as omitting `ips`).

`ips` and `domains` in the same rule are combined with **OR** (an address
matches OR a domain matches).

### `ports`

A list of ports, ranges, or `*`:

```yaml
ports: ["443", "80", "8000-9000", "*"]
```

- a number from 1 to 65535;
- a range `start-end`, where start is less than or equal to end;
- `*` — any port.

Numbers or strings are both fine, but commas and semicolons inside one value are
rejected; use separate list items. If `ports` is omitted, any port matches.

### `protocols`

A list of `tcp`, `udp`, `both` (or `tcp` and `udp` separately):

```yaml
protocols: [tcp]          # TCP only
# protocols: [udp]        # UDP only
# protocols: [both]       # TCP and UDP (default when omitted)
```

- If `action: proxy` and the proxy is **HTTP**, `protocols: [tcp]` is mandatory.
  HTTP proxies cannot carry UDP, and `pbr` rejects such a rule.
- If `action: proxy` goes through SOCKS5 and the protocol includes UDP (`both`,
  `udp`, `[tcp, udp]`), the proxy must support UDP ASSOCIATE; otherwise
  `pbr check` fails with an error.

### `action`

Required. One of:

- `proxy` — send the connection through a proxy (the rule's `proxy:`, or the
  proxy selected via `engine.proxy`).
- `direct` — send it directly, without a proxy (an exception rule).
- `block` — block the connection.

If the field is missing or empty, it is a configuration error.

### `proxy`

A name from the `proxies` section. It is valid **only with `action: proxy`**; on
`direct`/`block` rules the field must be removed, otherwise validation fails.

If `action: proxy` and `proxy:` is not specified: `engine.proxy` is used, or the
only configured proxy if `engine.proxy` is not set.

For the complete field-by-field discussion and examples, see
[Rules](rules.md).

## The order in which rules actually run

This is important. The engine receives rules in this order:

1. **LAN** — when `allow_lan: true`: LAN, localhost, multicast -> direct.
2. **Your rules** from `rules`, top to bottom (only `enabled: true`).
3. **DNS policy** — port 53 (TCP+UDP) -> direct or through SOCKS5.
4. **UDP policy** — all remaining UDP -> proxy, direct, or block.
5. **IPv6 policy** — all remaining IPv6 -> proxy, direct, or block.
6. **Default action** — all remaining traffic.

The first matching rule wins; later rules are not checked.

What follows from this:

- Your exception rules (`direct`) must be placed **above** broad rules they are
  supposed to override. For example, if Chrome uses the proxy but one site
  should go direct for Chrome, put "this site -> direct" first (without
  `process`, so it applies to all processes), and "chrome.exe -> proxy" below it.
- Your rules are evaluated before the UDP policy, so a `Telegram.exe -> direct`
  rule with the default protocols (`both`) sends Telegram direct over both TCP
  and UDP, even when `udp: block` is set.
- The DNS rule (port 53) is evaluated before the UDP policy, so DNS works even
  with `udp: block`.
- **Unfiltered wildcard trap:** if a rule has `process: ["*"]` (or no
  `process`) and no `ips`, `domains`, or `ports`, the engine evaluates it
  **last**, even if it is first in the file. `pbr` prints a warning about this in
  `check` when such a rule is not the last enabled rule. To make a rule follow
  list order strictly, give it a process or at least one filter (address, domain,
  or port).

### Service bypasses the engine handles itself

Regardless of the rules, the engine bypasses direct: traffic of `pbr.exe`
itself, connections to the addresses and ports of the configured proxies (to
avoid loops), and DHCP. Local and multicast addresses go direct via the LAN rule
when `allow_lan: true`.

## Ready-made templates

In every complete template below, `log_level` and `log_file` are at the top level
(no indentation) after the `engine` block. You can move them to the top of the
file; the meaning does not change.

### Template 1: selected applications via proxy only

Suitable when **only Chrome** (or a couple of applications) should go through
the proxy, and all other internet traffic should go direct. This is the best
choice when the proxy client runs on the same computer: its own traffic will not
loop back into itself.

```yaml
engine:
  default_action: direct
  proxy: main
  dns: direct
  udp: block
  ipv6: direct
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 30s

rules:
  - name: "Chrome via proxy"
    enabled: true
    process:
      - "chrome.exe"
    protocols: [tcp]
    action: proxy
    proxy: main
```

What happens here:

- `chrome.exe` over TCP goes through `main`.
- Chrome's local connections to `127.0.0.1` go direct (LAN rule).
- Other applications (Telegram, games, Windows Update, the proxy client itself)
  go direct.
- UDP is blocked (`udp: block`): QUIC in Chrome will not pass, and the browser
  will fall back to TCP through the proxy. DNS still works because `dns: direct`
  is evaluated before the UDP policy. If other applications need UDP (games,
  calls), add an `action: direct` rule for them with `protocols: [tcp, udp]`, or
  replace `udp: block` with `udp: direct`.
- IPv6 for other applications goes direct (`ipv6: direct`). This does not affect
  Chrome: its rule comes before the IPv6 policy and does not restrict the
  address.
- If the proxy is unavailable, only Chrome's traffic stops working; the rest of
  the internet keeps working.

To add another application, add its executable to `process`:

```yaml
    process:
      - "chrome.exe"
      - "app.exe"
```

For a browser through a proxy, `udp: block` is convenient: the browser switches
to TCP by itself. An alternative is a SOCKS5 proxy with UDP ASSOCIATE,
`protocols: [both]` in the rule, and `udp: direct` or `udp: block` for the rest
of UDP.

### Template 2: everything through a proxy, exceptions direct

Suitable for a TCP-only SOCKS5 proxy (for example, Tor) or any SOCKS5 proxy.
Note: if the proxy client itself runs on this computer, read the warning about
loops in [Troubleshooting](troubleshooting.md#a-local-proxy-client-only-works-in-selected-apps-mode).

```yaml
engine:
  default_action: proxy
  proxy: main
  dns: direct
  udp: block          # TCP-only proxy: block UDP, no leaks
  ipv6: block         # so IPv6 does not slip past the proxy
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 30s

rules:
  - name: "Telegram direct"
    process: ["Telegram.exe"]
    action: direct
```

- All IPv4 TCP traffic that does not match an exception goes through `main`.
- UDP is blocked (DNS still works because `dns: direct` is evaluated before the
  UDP policy); browsers switch from QUIC to TCP.
- Telegram goes direct over both TCP and UDP (the rule is evaluated before the
  UDP block).
- IPv6 is blocked to prevent leaks around the proxy. If the proxy really
  supports IPv6, you can set `ipv6: proxy`.
- If the proxy supports UDP ASSOCIATE and all UDP should go through it, replace
  `udp: block` with `udp: proxy` (and `pbr check` will verify UDP support).

### Template 3: applications via proxy, selected sites direct

For example, Chrome and a downloader go through the proxy, banks go direct, and
everything else goes without a proxy. Built from Template 1:

```yaml
engine:
  default_action: direct
  proxy: main
  dns: direct
  udp: block
  ipv6: direct
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 30s

rules:
  - name: "Banks direct"
    domains:
      - "sberbank.ru"
      - "*.sberbank.ru"
      - "tbank.ru"
      - "*.tbank.ru"
    action: direct

  - name: "Chrome via proxy"
    process: ["chrome.exe"]
    protocols: [tcp]
    action: proxy
    proxy: main

  - name: "Downloader via proxy"
    process: ["download.exe"]
    protocols: [tcp]
    action: proxy
    proxy: main
```

The "Banks direct" rule is first and has no `process`, so it applies to all
processes. If a bank site is open in Chrome, the connection matches the first
rule and goes direct. For HTTPS sites that cannot be identified by domain, add
their IP addresses to `ips` in the first rule. Domain rules work only with
`dns: direct` and when the application does not use DoH/DoT.

### Template 4: a specific site via proxy (everything else direct)

```yaml
engine:
  default_action: direct
  proxy: main
  dns: direct
  udp: block
  ipv6: direct
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 30s

rules:
  - name: "Example domains via proxy"
    domains: ["example.com", "*.example.com"]
    protocols: [tcp]
    action: proxy
    proxy: main
```

This works only while `dns: direct` is set and the application does not use
DoH/DoT. `protocols: [tcp]` and `udp: block` prevent QUIC (UDP) from going direct
around the proxy: the browser falls back to TCP and matches the rule. If other
applications need UDP, replace `udp: block` with `udp: direct` (then UDP to these
domains goes direct), or add a rule with UDP if the proxy supports UDP
ASSOCIATE.

### Template 5: different applications through different proxies

```yaml
engine:
  default_action: direct
  dns: direct
  udp: direct
  ipv6: direct
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  first:
    url: socks5h://127.0.0.1:1080
    timeout: 10s
  second:
    url: "http://user:pass@proxy.example.com:8080"
    timeout: 15s

rules:
  - name: "Chrome via SOCKS5"
    process: ["chrome.exe"]
    protocols: [tcp]
    action: proxy
    proxy: first

  - name: "Downloader via HTTP proxy"
    process: ["download.exe"]
    protocols: [tcp]       # HTTP proxies are TCP-only
    action: proxy
    proxy: second
```

For an HTTP proxy, `protocols: [tcp]` is mandatory; UDP will not go through it.
Here `default_action`, `dns`, `udp`, and `ipv6` are all `direct`, so
`engine.proxy` is not needed: each proxy is named explicitly in its rule. If you
add a `proxy` policy or an `action: proxy` rule without `proxy:`, then with two
proxies you will have to set `engine.proxy`.

### Template 6: HTTP proxy only (TCP traffic)

```yaml
engine:
  default_action: proxy
  proxy: web
  dns: direct
  udp: block
  ipv6: block
  allow_lan: true
  on_unavailable: block

# Logging keys are top-level (not inside engine).
log_level: info
log_file: ""

proxies:
  web:
    url: "http://user:password@10.0.0.1:3128"
    timeout: 10s

rules:
  - name: "Telegram direct"
    process: ["Telegram.exe"]
    protocols: [tcp, udp]
    action: direct
```

An HTTP proxy (`http://`) is HTTP CONNECT without TLS and TCP only. Therefore
the template uses `dns: direct` (DNS does not go through the HTTP proxy),
`udp: block` (UDP is blocked, browsers fall back to TCP), and `ipv6: block` (so
IPv6 does not slip around the proxy). HTTPS sites still work: TLS runs inside
the CONNECT tunnel. The `direct` rule for Telegram is above the UDP block and the
IPv6 block, so it lets Telegram go direct. With an HTTP proxy, never use
`udp: proxy` or `dns: proxy`, and always set `protocols: [tcp]` on rules with
`action: proxy`.

### Template 7: blocking an application or a site (snippet)

`block` rules can be added to any complete configuration; place them in the
`rules` list at the position you need:

```yaml
rules:
  - name: "Block game"
    process: ["game.exe"]
    action: block

  - name: "Block site"
    domains: ["*.example.com"]
    action: block
```

## Commands, options, and check output

```text
pbr.exe [run] -c <file> [options]                 start traffic redirection (admin)
pbr.exe check -c <file> [--target host:port]     validate config and proxy availability
pbr.exe version                                  print version
pbr.exe help                                     print help
```

If the file is named `pbr.yaml` and is located next to `pbr.exe` or in the
current directory, `-c pbr.yaml` may be omitted: `pbr.exe` or `pbr.exe check`.
The configuration path can also be passed positionally: `pbr.exe pbr.yaml`,
`pbr.exe check pbr.yaml`. `run` is the default command.

| Option | Used by | Meaning |
|---|---|---|
| `-c`, `--config <file>` | run, check | Path to the YAML configuration. |
| `--log-level <debug\|info\|warning\|error>` | run | Overrides `log_level`. Abbreviated forms are not accepted. |
| `--log-file <file>` | run | Also write logs to a file; overrides `log_file`. An empty value (`--log-file=`) disables the file. |
| `--log-format <text\|json>` | run | `text` (default) or JSON Lines for machine parsing. |
| `--log-all-connections` | run | Log every connection instead of only the first per process and destination. Alias: `--log-connections`. |
| `--no-color` | run, check | Disable colors (a non-empty `NO_COLOR` environment variable also disables them). Accepted for `check` for compatibility; its output is always plain. |
| `--target <host:port>` | check | Target for the tunnel test, default `example.com:443`. |
| `-h`, `--help` | any | Print help. |
| `--version` | any | Print the version. |

Logging flags (`--log-*`) are rejected with `check`:

```text
Error: logging options (--log-*) apply only to run
```

`--target` with `run` is rejected:

```text
Error: --target applies only to the check command
```

Examples:

```powershell
# Check without administrator rights
.\pbr.exe check -c pbr.yaml

# Check through a specific site and port
.\pbr.exe check -c pbr.yaml --target 1.1.1.1:443

# Normal start (administrator terminal)
.\pbr.exe run -c pbr.yaml

# Start with verbose logging and a log file
.\pbr.exe run -c pbr.yaml --log-level debug --log-file pbr.log

# Log every connection
.\pbr.exe run -c pbr.yaml --log-all-connections

# JSON log for programs
.\pbr.exe run -c pbr.yaml --log-format json
```

### Exit codes

| Code | Meaning |
|---|---|
| 0 | Success. |
| 1 | Argument or configuration error (YAML, invalid value, typo). |
| 2 | Missing administrator rights, `pbr` already running, driver/engine error. |
| 3 | `check` failed: a proxy is unreachable or does not support required UDP. |

### What `check` prints

1. Validates the YAML and prints the proxy list (passwords masked) and the
   policy.
2. Prints the **resulting engine rules** in real evaluation order. Always review
   it: if the order is not what you intended, look for the reason in your rules.
3. Checks each proxy and prints `[OK]` or `[FAIL]` with the reason. If `proxies`
   contains no proxies, it prints
   `Proxy check: no proxies configured, nothing to check.` and `Check passed.`.
4. Exit code 0 means everything is fine; code 3 means the check failed.

Example of successful output for Template 1:

```text
[INFO] [2026-12-26 12:00:00] [check] pbr 1.0.0 - configuration check
[INFO] [2026-12-26 12:00:00] [check] File: C:\apps\pbr\pbr.yaml
[INFO] [2026-12-26 12:00:00] [check] Configuration: valid.
[INFO] [2026-12-26 12:00:00] [check] Proxies (1):
[INFO] [2026-12-26 12:00:00] [check]   [1] socks5h://127.0.0.1:1080 - SOCKS5, DNS via proxy; 127.0.0.1:1080; no auth; timeout 30s
[INFO] [2026-12-26 12:00:00] [check] Policy: default: direct; DNS: direct; UDP: block; IPv6: direct; LAN and localhost: direct; proxy unavailable: block
[INFO] [2026-12-26 12:00:00] [check] Engine rules (6, evaluated in order, first match wins):
[INFO] [2026-12-26 12:00:00] [check]    1. [LAN (engine.allow_lan)] process: all processes; protocol: TCP+UDP; addresses: 127.0.0.0/8, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, 100.64.0.0/10, 224.0.0.0/4, 255.255.255.255, ::1, fe80::/10, fc00::/7, ff00::/8 -> direct
[INFO] [2026-12-26 12:00:00] [check]    2. [rule #1 "Chrome via proxy"] process: chrome.exe; protocol: TCP -> via proxy "main"
[INFO] [2026-12-26 12:00:00] [check]    3. [DNS policy (engine.dns: direct)] process: all processes; protocol: TCP+UDP; addresses: any; ports: 53 -> direct
[INFO] [2026-12-26 12:00:00] [check]    4. [UDP policy (engine.udp: block)] process: all processes; protocol: UDP; addresses: any -> block
[INFO] [2026-12-26 12:00:00] [check]    5. [IPv6 policy (engine.ipv6: direct)] process: all processes; protocol: TCP+UDP; addresses: ::/0 -> direct
[INFO] [2026-12-26 12:00:00] [check]    6. [Default (engine.default_action: direct)] process: all processes; protocol: TCP+UDP -> direct
[INFO] [2026-12-26 12:00:00] [check] Proxy check (target: example.com:443):
[INFO] [2026-12-26 12:00:01] [check] [OK] main (127.0.0.1:1080): TCP 1 ms, tunnel 15 ms, UDP ASSOCIATE: supported
[INFO] [2026-12-26 12:00:01] [check] Check passed: all proxies are reachable.
```

If the proxy is unavailable:

```text
[ERROR] [2026-12-26 12:00:00] [check] [FAIL] main (127.0.0.1:1080): failed to connect to proxy 127.0.0.1:1080: dial tcp 127.0.0.1:1080: connectex: No connection could be made because the target machine actively refused it.
[ERROR] [2026-12-26 12:00:00] [check] Check failed: fix the problems above and run pbr.exe check again.
```

If the TCP tunnel works but required UDP does not, an `ERROR`-level line is
printed that starts with `[OK]` and ends with `ERROR`:

```text
[ERROR] [2026-12-26 12:00:00] [check] [OK] main (127.0.0.1:1080): TCP 1 ms, tunnel 15 ms, UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)
```

When UDP is not required through that proxy (`udp: block` or `udp: direct`), the
note is informational and does not fail the check:

```text
[INFO] [2026-12-26 12:00:00] [check] [OK] main (127.0.0.1:1080): TCP 1 ms, tunnel 15 ms, UDP ASSOCIATE: not supported (not critical: UDP will not use this proxy)
```

`check` does not load the WinDivert driver, does not change the network, and
does not require administrator rights: it is a safe configuration check.

## Configuration errors and FAQ

A configuration error is printed to stderr and exits with code 1:

```text
Configuration error in file C:\apps\pbr\pbr.yaml:
  - failed to parse YAML: yaml: unmarshal errors:
      line 9: field log not found in type config.EngineConfig
```

### Unknown field (`field ... not found`)

A typo or an unsupported field. For example:

- `process_regex` is not supported — use `*` wildcards in `process`;
- a `log` field inside `engine` no longer exists — move `log_level` and
  `log_file` to the top level of the file;
- any other unknown key in `engine`, `proxies`, `rules`, or at the top level
  also causes an error.

Check field names against this guide.

### YAML error: `mapping key "rules" already defined`

The file has two `rules:` sections (or another key is repeated). YAML does not
allow duplicate keys. Merge the rules into a single `rules:` section.

### `log_level: invalid value ... (allowed: debug, info, warning, error)`

An invalid level was specified. Use `debug`, `info`, `warning`, or `error`
(case-insensitive). For warnings, write the full name `warning`; abbreviated
forms are not accepted. Example:

```text
log_level: invalid value "verbose" (allowed: debug, info, warning, error)
```

### `engine.on_unavailable: direct` is not supported

Remove `direct`; keep `block` or delete the line (the default is `block`). The
exact error is shown in [on_unavailable](#on_unavailable).

### HTTP proxy and UDP: configuration errors

- `rule #N "...": HTTP proxy "..." does not support UDP; use protocols: [tcp] or a SOCKS5 proxy` —
  an HTTP proxy in an `action: proxy` rule has the default `protocols` (`both`)
  or `udp`. Add `protocols: [tcp]` or use SOCKS5. For example:
  `rule #1 "Downloader via HTTP proxy": HTTP proxy "second" does not support UDP; use protocols: [tcp] or a SOCKS5 proxy`.
- `engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy "..." does not support UDP ...` —
  for an HTTP proxy, set `udp: block` or `udp: direct`.
- `engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy "..." cannot carry UDP DNS ...` —
  for an HTTP proxy, set `dns: direct` or use SOCKS5.

Full wordings for the policy errors:

```text
engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy "web" does not support UDP (traffic would silently go direct). Set udp: direct, udp: block, or use a SOCKS5 proxy
engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy "web" cannot carry UDP DNS. Use dns: direct or a SOCKS5 proxy
```

### `engine.dns: proxy` or `engine.udp: proxy` with a TCP-only SOCKS5 proxy

Settings are valid at configuration time, but `check` fails with exit code 3 if
the proxy does not support UDP ASSOCIATE while UDP or DNS must go through it.
Use a SOCKS5 proxy with UDP support, or set `dns: direct` and `udp: block` (or
`udp: direct`).

### `proxy ... not found in the proxies section`

A name used in `engine.proxy`, a rule's `proxy:`, or another policy does not
exist in the `proxies` section. Check the spelling of the proxy name.

### `no proxy specified (engine.proxy is not set and there are multiple proxies: ...)`

The configuration has several proxies, and a rule or policy did not specify
which one to use. Add `proxy: name` to the rule or set `engine.proxy`.

### `a proxy is required, but the proxies section is empty`

A proxy action (`default_action: proxy`, `dns: proxy`, `udp: proxy`,
`ipv6: proxy`, or a rule with `action: proxy`) needs a proxy, but `proxies` is
empty. Add a proxy or change the action to `direct`/`block`.

### `action is not set` / `invalid action` / `proxy field is only valid with action: proxy`

- `rule #N: action is not set (proxy, direct or block)` — add `action` to the
  rule.
- `rule #N: invalid action "allow" (proxy, direct or block)` — use `proxy`,
  `direct`, or `block`.
- `rule #N: the proxy field is only valid with action: proxy` — remove `proxy:`
  from a `direct` or `block` rule.

### List value errors

- `value "..." must not contain "," or ";"` — split the value into separate list
  items.
- `ports: invalid value "70000" - expected a number 1-65535, a range like 8000-9000, or *`
  — fix the port or range.
- `protocols: invalid value "icmp" (allowed: tcp, udp, both)` — use `tcp`, `udp`,
  or `both`.
- `process: empty value in list` — remove the empty item or quote the value.

### Proxy URL errors

- `proxies.main: the https scheme is not supported: the engine only supports plain HTTP CONNECT without TLS; use http, socks5 or socks5h`
- `proxies.main: IPv6 proxy address is not supported by the engine (only IPv4 or a hostname)`
- `proxies.main: url is not set` / `url does not contain a proxy host`
- `proxies.main: url must not contain a path ("/foo")` /
  `url must not contain a query or fragment`
- `proxies.main: invalid port "0"`
- `proxies.main: timeout must be between 1s and 120s, got 500ms`
- `proxies: the engine supports at most 32 proxies, got 33`

### Missing configuration file

If `pbr.yaml` is not found next to `pbr.exe` or in the current directory and
`-c` is not given:

- `run`: `Error: no configuration file specified, and pbr.yaml was not found next to pbr.exe or in the current directory.` followed by `Use: pbr.exe -c pbr.yaml  (see pbr.exe help)`.
- `check`: `Error: no configuration file specified. Use: pbr.exe check -c pbr.yaml`.

Run with `-c pbr.yaml`, or rename the configuration to `pbr.yaml` and put it
next to the executable.

### A rule with `domains` does not match

Check in order:

1. Is `dns: direct` set? With `dns: proxy`, domains are not detected.
2. Does the application use DoH/DoT ("DNS over HTTPS" in the browser) or is the
   domain hard-coded in `hosts`? The domain may be unknown; use `ips`.
3. Is the domain spelled correctly? For subdomains use `*.example.com`.
4. Is the rule **above** a broader rule that catches this traffic first?
5. Is `enabled` not set to `false`?
6. Did the application resolve the domain again after `pbr` started
   (`ipconfig /flushdns`, restart the application)?

### Where is the verbose engine log for `check`?

`check` always prints plain text with source `check`, without colors and without
level configuration, and rejects `--log-*` flags. For a detailed engine log, use
`pbr.exe run -c pbr.yaml --log-level debug`.

## Checklist before running

- [ ] `log_level` and `log_file` (if used) are at the top level, not inside
      `engine`; `log_level` is one of `debug`, `info`, `warning`, `error`.
- [ ] `url` has the correct address, port, and scheme (`socks5h://`, `socks5://`,
      or `http://`).
- [ ] If there is a username/password, special characters are encoded (`@` ->
      `%40`, and so on).
- [ ] For an HTTP proxy, rules use `protocols: [tcp]`, and neither `udp` nor
      `dns` is set to `proxy`.
- [ ] For a TCP-only SOCKS5 proxy (for example, Tor), `udp: block` or
      `udp: direct` is set.
- [ ] You understand what `default_action` does: `direct` — only rules use the
      proxy; `proxy` — everything uses the proxy except exceptions.
- [ ] `process` uses real executable names and only `*` wildcards.
- [ ] `direct` exception rules are above broad `proxy` rules.
- [ ] `pbr.exe check -c pbr.yaml` prints `Configuration: valid.`, all proxies
      are marked `[OK]` (exit code 0), the compiled rule order is as expected,
      and any `Warnings:` are resolved.
- [ ] Start is from an administrator terminal; `ProxyBridgeSvc` and GUI
      ProxyBridge are not running.

## What pbr cannot do

- No regular expressions in `process`; `?` is not a wildcard, only `*` is.
- No hot reload of the configuration — restart `pbr`.
- No proxy chains or load balancing across several proxies; at most 32 proxies.
- HTTP proxies are TCP only, without UDP and without TLS (`https://` is not
  supported).
- IPv6 literals are not supported as the proxy address itself (use IPv4 or a
  hostname).
- `on_unavailable: direct` is not supported, only `block`.
- Domain rules depend on direct DNS answers (see the `domains` section).
- `pbr` does not decrypt HTTPS and is not a VPN: it routes connections through a
  proxy or directly.
- Do not run it at the same time as `ProxyBridgeSvc` or GUI ProxyBridge.
- One `pbr` instance per computer; one profile per run.
- `check` output does not support JSON or level configuration; `--log-*` flags
  do not work with `check`.

## Where to look next

- [README.md](../../README.md) — short project overview and navigation in
  English.
- [README.ru.md](../../README.ru.md) — short project overview and navigation in
  Russian.
- [docs/ru/configuration.md](../ru/configuration.md) — the Russian version of
  this guide.
- [config.example.yaml](../../config.example.yaml) — commented example
  configuration.
- [Proxies](proxies.md), [Rules](rules.md), [Logging](logging.md),
  [Troubleshooting](troubleshooting.md).
- [THIRD_PARTY_NOTICES.md](../../THIRD_PARTY_NOTICES.md) — third-party notices.
- Licenses: [LICENSE](../../LICENSE) (pbr, MIT),
  [assets/LICENSE-ProxyBridge.txt](../../assets/LICENSE-ProxyBridge.txt)
  (ProxyBridge, MIT),
  [assets/LICENSE-WinDivert.txt](../../assets/LICENSE-WinDivert.txt) (WinDivert,
  LGPLv3/GPLv2), [assets/LICENSE-yaml.v3.txt](../../assets/LICENSE-yaml.v3.txt)
  (gopkg.in/yaml.v3, MIT/Apache-2.0). See also [Licenses](licenses.md).
