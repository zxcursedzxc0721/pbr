[← Back to README](../../README.md) · English | [Русский](../ru/proxies.md)

# Proxies

Proxies are defined in the `proxies` section of `pbr.yaml`. Each entry is a
named proxy with a `url` and an optional `timeout`:

```yaml
proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 10s
```

- The key (`main`, `work`, `corp`, and so on) is the proxy name used by
  `engine.proxy` and by the `proxy` field of rules.
- `url` is required.
- `timeout` is optional: from `1s` to `120s`, default `10s`. It is used **only by
  `check`**, not by traffic redirection during `run`.
- At most **32 proxies** are supported. YAML order is preserved in `check`
  output.
- `pbr` has no proxy chains and no load balancing between proxies.

## URL schemes

| URL scheme | Transport | DNS resolution | Default port | UDP |
|---|---|---|---|---|
| `socks5://host:port` | SOCKS5 | resolved locally by `pbr` | 1080 | Yes, if the proxy supports UDP ASSOCIATE |
| `socks5h://host:port` | SOCKS5 | resolved by the proxy (remote DNS) | 1080 | Yes, if the proxy supports UDP ASSOCIATE |
| `http://host:port` | HTTP CONNECT | resolved by the proxy | 8080 | **No, TCP only** |

- `socks5h://` is usually the best choice for a SOCKS5 proxy: hostnames are sent
  to the proxy, so DNS queries do not leak to the local network.
- `http://` uses plain HTTP CONNECT without TLS. `https://` (an HTTP proxy over
  TLS) is **not supported** by the engine and is rejected by `check`.
- The port can be omitted; the default port is then used (`1080` for SOCKS5,
  `8080` for HTTP).
- The URL must not contain a path, query string, or fragment. Only the scheme,
  optional credentials, host, and port are allowed.
- The proxy host must be an IPv4 address or a hostname. **IPv6 literals as the
  proxy host are rejected** by the engine, even for a local proxy on `::1`.

## Credentials

Credentials go in the URL:

```yaml
proxies:
  work:
    url: "socks5h://user:pass@proxy.example.com:1080"
```

Percent-encode special characters in the username and password:

| Character | Encoding |
|---|---|
| `@` | `%40` |
| `:` | `%3A` |
| `#` | `%23` |
| `%` | `%25` |
| `/` | `%2F` |

For example, username `user` and password `p@ss:word` become:

```text
socks5h://user:p%40ss%3Aword@proxy.example.com:1080
```

- Credentials are masked in `check` output and in logs (`user:***@`).
- Usernames and passwords are stored in plain text in the YAML file. Do not
  publish your configuration or share it with untrusted people.
- A password without a username is rejected; usernames and passwords must not
  exceed 255 bytes.

## Timeout

`timeout` accepts a Go-style duration such as `30s` or `1m`, or a plain integer
meaning seconds (`30` is 30 seconds). The valid range is `1s` to `120s`; values
outside that range fail validation. The timeout limits the whole proxy probe in
`check` and has no effect on `run`.

## UDP through proxies

- **SOCKS5** proxies can carry UDP only if they support **UDP ASSOCIATE**.
  `check` probes UDP ASSOCIATE on every SOCKS5 proxy.
- **HTTP proxies are TCP-only.** They cannot carry UDP, so an HTTP proxy cannot be
  combined with:
  - `engine.udp: proxy` (error: `engine.udp: proxy requires a SOCKS5 proxy: ...`);
  - `engine.dns: proxy` (error: `engine.dns: proxy requires a SOCKS5 proxy: ...`);
  - a rule with `action: proxy` pointing at the HTTP proxy unless the rule
    explicitly sets `protocols: [tcp]` (otherwise the default `both` or `udp`
    includes UDP and validation fails).
- For an HTTP proxy, keep `dns: direct` and set `udp: block` or `udp: direct`.
- For a TCP-only SOCKS5 proxy (for example Tor), set `udp: block` (recommended:
  no leaks, browsers fall back to TCP) or `udp: direct`. DNS still works,
  because the DNS rule (port 53) is evaluated before the UDP policy.
- If UDP or DNS must go through a SOCKS5 proxy that does not support UDP
  ASSOCIATE, `check` fails with
  `UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)`
  and exits with code 3.

## Choosing a proxy

When a rule or policy needs a proxy, it is chosen in this order:

1. the `proxy` field of the rule, if set;
2. `engine.proxy`;
3. the only configured proxy, if there is exactly one.

If several proxies are configured and neither the rule nor `engine.proxy` names
one, configuration validation fails with
`no proxy specified (engine.proxy is not set and there are multiple proxies: ...)`.
When in doubt, write the proxy name explicitly.

## How `check` probes proxies

`pbr check` checks every proxy (in parallel):

1. TCP connection to the proxy address and port;
2. protocol greeting and authentication, if credentials are configured;
3. a real tunnel to the target (`--target`, default `example.com:443`);
4. for SOCKS5, support for UDP ASSOCIATE. If UDP or DNS must go through this
   proxy, missing support is an error; otherwise it is an informational note.

Typical probe messages:

- `failed to connect to proxy 127.0.0.1:1080: ... actively refused it` — nothing
  is listening on that address and port (the proxy is not running or the port is
  wrong).
- `i/o timeout` — the proxy does not answer (wrong address, firewall, overload).
- `SOCKS5: invalid username or password` or
  `SOCKS5: proxy requires a username and password, but none are configured` —
  check credentials and their URL encoding.
- `HTTP proxy requires authentication (407)` — add or fix `user:pass@` in `url`.
- `UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)` —
  the proxy is TCP-only but the configuration requires UDP or DNS through it.
  Set `udp: block` or `udp: direct` and `dns: direct`, or use a proxy that
  supports UDP ASSOCIATE.

If any proxy entry fails, `check` returns code 3. Do not keep unused broken
entries in `proxies` "just in case": either remove them or fix them.

## Practical examples

Local SOCKS5 proxy with remote DNS, TCP-only rules, no UDP leaks:

```yaml
engine:
  default_action: direct
  proxy: main
  dns: direct
  udp: block
  ipv6: direct
  allow_lan: true
  on_unavailable: block

log_level: info
log_file: ""

proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 30s

rules:
  - name: "Chrome via proxy"
    process: ["chrome.exe"]
    protocols: [tcp]
    action: proxy
    proxy: main
```

Authenticated HTTP proxy, TCP only:

```yaml
engine:
  default_action: proxy
  proxy: web
  dns: direct
  udp: block
  ipv6: block
  allow_lan: true
  on_unavailable: block

log_level: info
log_file: ""

proxies:
  web:
    url: "http://user:pass@10.0.0.1:3128"
    timeout: 10s

rules:
  - name: "Telegram direct"
    process: ["Telegram.exe"]
    protocols: [tcp, udp]
    action: direct
```

Two proxies, each rule naming its own:

```yaml
engine:
  default_action: direct
  dns: direct
  udp: block
  ipv6: direct
  allow_lan: true
  on_unavailable: block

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
    protocols: [tcp]
    action: proxy
    proxy: second
```

For complete configurations with explanations, see
[Configuration](configuration.md). For proxy-related failures, see
[Troubleshooting](troubleshooting.md).
