[← Back to README](../../README.md) · English | [Русский](../ru/rules.md)

# Routing Rules

Rules live in the `rules` list of `pbr.yaml`. They are evaluated from top to
bottom and the **first matching rule wins**; later rules are not checked.

```yaml
rules:
  - name: "Telegram direct"
    enabled: true
    process: [Telegram.exe]
    action: direct
    protocols: [tcp, udp]
```

Each rule decides whether a connection matches and what to do with it: send it
through a proxy (`proxy`), let it go direct (`direct`), or block it (`block`).

## Rule fields

| Field | Description |
|---|---|
| `name` | Optional label shown in `check` output and warnings. |
| `enabled` | `true` (default) or `false`. Disabled rules are skipped and not passed to the engine. |
| `process` | Executable name (`chrome.exe`), wildcard (`chrome*.exe`), or full path with wildcards (`C:\Games\*\game.exe`). Only `*` is a wildcard; `?` is literal and triggers a warning. Regular expressions are not supported. Omitted or `*` means all processes. |
| `domains` | `example.com`, `*.example.com` (the domain and its subdomains), or `*` patterns such as `*google*`. |
| `ips` | IP addresses, CIDR subnets, octet patterns (`192.168.*.*`), and IPv6 prefixes/addresses. |
| `ports` | A port (`443`), a range (`8000-9000`), or `*`. |
| `protocols` | `tcp`, `udp`, or `both` (default). |
| `action` | Required: `proxy`, `direct`, or `block`. |
| `proxy` | Proxy name for `action: proxy`; only valid with `action: proxy`. Defaults to `engine.proxy`, or the only configured proxy. |

## Matching semantics

- Within one value list, entries are combined with **OR**: it is enough to match
  one list item.
- Across fields, conditions are combined with **AND**:

  ```text
  process from process
    AND
  (address from ips  OR  domain from domains)
    AND
  port from ports
    AND
  protocol from protocols
  ```

- `domains` and `ips` in the same rule are combined with **OR**: a connection
  matches if its address **or** its domain matches. They are one combined
  "where" condition.
- An omitted filter means "any":
  - no `process` — any process;
  - no `ips` and no `domains` — any address;
  - no `ports` — any port;
  - no `protocols` — both TCP and UDP.
- Values in `process`, `ips`, `domains`, and `ports` must not contain commas or
  semicolons; use separate list items. `ports`, `ips`, and `domains` are
  trimmed. An empty value in a list is a configuration error.

## `name`

An optional label for humans. It appears in `check` output and in warnings. It
does not affect matching.

## `enabled`

- `true` (default) — the rule is compiled and passed to the engine.
- `false` — the rule is skipped and never passed to the engine.

When disabled rules exist, `check` prints a `Disabled user rules: N` line.

## `process`

A list of executable names, wildcards, or full paths. Matching is
case-insensitive.

| Entry | Matches |
|---|---|
| `chrome.exe` | Chrome, any copy, from any folder |
| `app*.exe` | `app.exe`, `app-cli.exe`, `app-desktop.exe`, and any other name starting with `app` |
| `*telegram*.exe` | any executable whose name contains `telegram` |
| `*` | all processes (same as omitting `process`) |
| `'C:\Program Files\App\app.exe'` | only that file, by full path |
| `'C:\Games\*\game.exe'` | `game.exe` in any subfolder of `C:\Games` |

Important details:

- The comparison is against the **executable file name**, not the window title
  or service name. The exact name appears in `pbr` logs (`chrome.exe (1234)`) and
  in Task Manager on the Details tab.
- If the pattern contains `\` or `/`, it is compared against the full path;
  otherwise it is compared against the file name only.
- **Only `*` is a wildcard** (zero or more arbitrary characters). `?` is not a
  wildcard: it is treated literally and `pbr` prints a warning such as
  `"?" in process "chrome?.exe" is not a wildcard (the engine only supports "*")`.
- **Regular expressions are not supported.** There is no `process_regex` field;
  a configuration containing it fails validation as an unknown field.
- Do not put several names in one value separated by commas or semicolons; use
  separate list items.
- A rule applies only to the process with that executable name. Child processes
  (browser helper processes, `cmd.exe` started by an application, and so on) are
  separate processes with their own names; add their executables if they also
  need the rule.

## `domains`

A list of domains. Matching is case-insensitive. Spaces and slashes inside a
value are rejected.

- `example.com` — only that domain, exactly.
- `*.example.com` — all subdomains (`mail.example.com`, `api.example.com`, ...)
  **and** `example.com` itself.
- `*` — any domain (same as omitting `domains`).
- General wildcards also work: `*google*` matches any domain containing
  `google`.

Domain rules have an important limitation:

- Domains are learned from plain DNS answers that go **direct** (port 53).
  Therefore:
  - `engine.dns: direct` is required; with `dns: proxy`, domain rules will
    usually not match, and `pbr` prints a warning during `check`.
  - DoH/DoT (DNS-over-HTTPS/TLS, "secure DNS" in a browser), manual `hosts`
    entries, and connections made directly to an IP address can bypass domain
    detection, so a domain rule may not match.
  - If an application cached an IP address before `pbr` started, the engine
    flushes the Windows DNS cache at startup; if problems remain, restart the
    application or run `ipconfig /flushdns`.
- For rules where reliability matters (for example, banking or specific
  services), add the addresses to `ips` as well, or use `ips` only.

## `ips`

A list of addresses and patterns. Spaces, commas, and semicolons inside a value
are rejected.

- `93.184.216.34` — a single IPv4 address.
- `10.0.0.0/8`, `192.168.1.0/24` — a CIDR subnet.
- `192.168.1.5/32` — a single address in CIDR form.
- `192.168.*.*` — an octet pattern.
- `2001:db8::/32`, `2001:db8::1` — IPv6 addresses and prefixes.
- `*` — any address (same as omitting `ips`).

`ips` and `domains` in one rule are combined with **OR**: "the IP is in the list
OR the domain is in the list".

## `ports`

A list of ports, ranges, or `*`:

```yaml
ports: ["443", "80", "8000-9000", "*"]
```

- A port number from 1 to 65535.
- A range `start-end`, where start is less than or equal to end.
- `*` — any port.

Numbers and strings are both accepted, but commas and semicolons inside one
value are rejected; use separate list items. If `ports` is omitted, any port
matches.

## `protocols`

A list of `tcp`, `udp`, or `both` (or `tcp` and `udp` as separate entries):

```yaml
protocols: [tcp]          # TCP only
# protocols: [udp]        # UDP only
# protocols: [both]       # TCP and UDP (default when omitted)
```

- If `action: proxy` points at an **HTTP** proxy, `protocols: [tcp]` is
  mandatory. HTTP proxies cannot carry UDP, and `pbr` rejects a rule that sends
  UDP to one with:
  `HTTP proxy "web" does not support UDP; use protocols: [tcp] or a SOCKS5 proxy`.
- If `action: proxy` goes through a SOCKS5 proxy and the protocol includes UDP
  (`both`, `udp`, or `[tcp, udp]`), the proxy must support UDP ASSOCIATE;
  otherwise `pbr check` fails with exit code 3.

## `action`

Required. One of:

- `proxy` — send the connection through a proxy (the rule's `proxy`, or the
  proxy resolved from `engine.proxy` / the only configured proxy).
- `direct` — send it directly, without a proxy (useful as an exception).
- `block` — block the connection.

If the field is missing or empty, validation fails with
`action is not set (proxy, direct or block)`.

## `proxy`

The name of a proxy from the `proxies` section. It is valid **only with
`action: proxy`**; on a `direct` or `block` rule the field must be removed,
otherwise validation fails with
`the proxy field is only valid with action: proxy`.

Proxy resolution order for `action: proxy`:

1. the rule's `proxy` field;
2. `engine.proxy`;
3. the only configured proxy, if there is exactly one.

## Compiled rule order

`pbr` compiles the configuration into engine rules in this order (first match
wins):

1. **LAN** (when `allow_lan: true`) — direct for private, loopback, link-local,
   CGNAT, and multicast addresses.
2. **Enabled user rules** in YAML order.
3. **DNS policy** — port 53 (TCP+UDP): direct, or via SOCKS5 with `dns: proxy`.
4. **UDP policy** — remaining UDP: via SOCKS5, direct, or block.
5. **IPv6 policy** — remaining IPv6: via proxy, direct, or block.
6. **Default action** — all remaining traffic.

Consequences of this order:

- Put exception rules (`direct`) **above** broad rules they should override.
  For example, if Chrome uses the proxy but one site should go direct for Chrome,
  first add "this site -> direct" (without `process`, so it applies to all
  processes), then below it "chrome.exe -> proxy".
- User rules are evaluated before the UDP policy, so a `Telegram.exe -> direct`
  rule with the default `both` protocols sends both TCP and UDP direct even when
  `udp: block` is set.
- The DNS rule (port 53) is evaluated before the UDP policy, so DNS keeps working
  even with `udp: block` when `dns: direct`.
- **Unfiltered wildcard trap:** a rule with `process: ["*"]` (or no `process`)
  and no `ips`, `domains`, or `ports` filters matches every process and every
  destination. The engine evaluates such an unfiltered fallback **last**, even if
  it is first in the file. `check` and `run` print a warning when such a user
  rule is not the last enabled rule:

  ```text
  rule #1: a rule without a process or filters (process: "*" and no domains/ips/ports) is evaluated last by the engine, so it works as a fallback rather than in list order
  ```

  To make a rule obey list order strictly, give it a process or at least one
  filter (address, domain, or port).

The LAN policy uses explicit LAN ranges, the DNS and UDP policies use an
explicit all-addresses filter, and the IPv6 policy uses `::/0`, so they keep
their configured position in the engine's evaluation order.

### Built-in bypasses and direct traffic

Regardless of your rules, the engine itself handles some traffic specially:

- Traffic of its own process (`pbr.exe`) and connections to the configured proxy
  endpoints are bypassed so the engine does not loop.
- DHCP is sent direct.
- With `allow_lan: true` (default), the first compiled rule sends LAN, loopback,
  link-local, CGNAT, and multicast addresses direct. The LAN ranges are:
  `127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`,
  `169.254.0.0/16`, `100.64.0.0/10`, `224.0.0.0/4`, `255.255.255.255`, `::1`,
  `fe80::/10`, `fc00::/7`, and `ff00::/8`.

## Examples

Send Telegram direct, so it is not caught by a later proxy or UDP policy:

```yaml
rules:
  - name: "Telegram direct"
    process: ["Telegram.exe"]
    action: direct
    protocols: [tcp, udp]
```

Banks direct (all processes), browsers and a downloader through a proxy:

```yaml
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

Block an application and a website:

```yaml
rules:
  - name: "Block game"
    process: ["game.exe"]
    action: block

  - name: "Block site"
    domains: ["*.example.com"]
    action: block
```

For complete, ready-to-copy configurations, see the templates in
[Configuration](configuration.md). For proxy selection and URL formats, see
[Proxies](proxies.md).
