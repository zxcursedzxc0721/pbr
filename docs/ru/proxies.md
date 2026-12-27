[← Назад к README](../../README.ru.md) · [English](../en/proxies.md) | Русский

# Прокси

Раздел `proxies` описывает прокси-серверы, через которые `pbr` может направлять
трафик. Это словарь «имя прокси → настройки»:

```yaml
proxies:
  main:                        # имя прокси придумываете сами
    url: socks5h://127.0.0.1:1080
    timeout: 30s
```

- **Имя прокси** — любой ключ (`main`, `work`, `corp` и т.п.). На него ссылаются
  `engine.proxy` и поле `proxy:` в правилах.
- **`url`** — адрес прокси, обязательное поле.
- **`timeout`** — таймаут проверки для `pbr check`: от `1s` до `120s`, по умолчанию
  `10s`. Принимается длительность (`30s`, `1m`) или простое целое число секунд
  (`30` — это 30 секунд). На реальную работу прокси в `run` этот таймаут **не
  влияет**, только на `check`.
- Максимум **32 прокси**. Порядок записей в YAML сохраняется в выводе `check`.
- Пустой раздел `proxies` допустим (например, если всё идёт напрямую или
  блокируется), но тогда правила и политики с действием `proxy` использовать нельзя.

Использование прокси в политиках и правилах описано в разделах
[Конфигурация](configuration.md) и [Правила](rules.md).

## Схемы URL

| Схема | Тип прокси | Кто разрешает домен | Порт по умолчанию | UDP |
|---|---|---|---|---|
| `socks5://host:port` | SOCKS5 | сначала локально, затем прокси | 1080 | да, если прокси умеет UDP ASSOCIATE |
| `socks5h://host:port` | SOCKS5 | прокси (домен передаётся как есть) | 1080 | да, если прокси умеет UDP ASSOCIATE |
| `http://host:port` | HTTP CONNECT | прокси (CONNECT с доменом) | 8080 | **нет, только TCP** |

- `socks5h://` — лучший выбор для обычного SOCKS5-прокси: DNS-запросы не утекают
  локальному провайдеру, домен разрешает сам прокси.
- `socks5://` разрешает имена локально, силами `pbr`, а затем подключается к
  полученному адресу через прокси.
- `http://` — это HTTP CONNECT **без TLS**, только TCP. HTTPS-сайты через такой
  прокси работают: TLS идёт внутри туннеля CONNECT.
- `https://` (HTTP-прокси поверх TLS) **не поддерживается**: движок умеет только
  HTTP CONNECT без TLS. `check` отклонит такую схему с сообщением:
  `the https scheme is not supported: the engine only supports plain HTTP CONNECT without TLS; use http, socks5 or socks5h`.
- В `url` нельзя указывать путь, query-параметры (`?`) или fragment (`#`). Только
  схему, логин/пароль (если есть), хост и порт.
- Хост прокси — IPv4-адрес или доменное имя. **IPv6-литерал в `url` не
  поддерживается** движком (даже если это локальный прокси на `::1`): проверка
  выдаст `IPv6 proxy address is not supported by the engine (only IPv4 or a hostname)`.
- Порт можно не указывать — тогда берётся порт по умолчанию: `1080` для SOCKS5 и
  `8080` для HTTP. Порт должен быть в диапазоне 1–65535.

## Логин и пароль

Учётные данные указываются прямо в URL:

```yaml
proxies:
  work:
    url: "socks5h://user:pass@proxy.example.com:1080"
```

Спецсимволы в логине и пароле нужно URL-кодировать:

| Символ | Замена |
|---|---|
| `@` | `%40` |
| `:` | `%3A` |
| `#` | `%23` |
| `%` | `%25` |
| `/` | `%2F` |

Пример: логин `user`, пароль `p@ss:word` →

```yaml
url: "socks5h://user:p%40ss%3Aword@proxy.example.com:1080"
```

В выводе `check` и в логах пароль маскируется: `socks5h://user:***@proxy.example.com:1080`.

Ограничения: логин и пароль не должны быть длиннее 255 байт; URL с паролем без
логина отклоняется (`url specifies a password without a username`).

> **Безопасность:** логин и пароль хранятся в YAML-файле в открытом виде. Не
> выкладывайте конфигурацию в интернет и не давайте к ней доступ посторонним.

## UDP ASSOCIATE и ограничения HTTP-прокси

- UDP через SOCKS5 возможен только тогда, когда прокси поддерживает **UDP
  ASSOCIATE**.
- `http://` — только TCP. HTTP-прокси нельзя сочетать с:
  - `engine.udp: proxy` — ошибка
    `engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy "..." does not support UDP ...`;
  - `engine.dns: proxy` — ошибка
    `engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy "..." cannot carry UDP DNS ...`;
  - правилами `action: proxy`, которые допускают UDP (по умолчанию `protocols`
    равен `both`, то есть TCP+UDP). Для HTTP-прокси в таком правиле обязательно
    указывайте `protocols: [tcp]`, иначе ошибка
    `rule #N "...": HTTP proxy "...": does not support UDP; use protocols: [tcp] or a SOCKS5 proxy`.
- Если в конфигурации только HTTP-прокси, значения по умолчанию `udp: proxy` и
  `default_action: proxy` потребуют явно задать `udp: block` или `udp: direct`.
  Для HTTP-прокси также держите `dns: direct`.
- Для TCP-only SOCKS5-прокси (например, Tor) задайте `udp: block` (рекомендуется:
  нет утечек, браузеры переходят с QUIC на TCP) или `udp: direct` (UDP идёт
  напрямую мимо прокси). DNS продолжит работать, потому что DNS-политика (порт 53)
  проверяется раньше UDP-политики.

Требования к UDP описаны также в разделе [Правила](rules.md) и в разделе
[Устранение проблем](troubleshooting.md).

## Как `check` проверяет прокси

`pbr check` для каждого прокси (параллельно) проверяет:

1. TCP-соединение с прокси;
2. приветствие и вход (если нужен логин/пароль);
3. реальное открытие туннеля до цели (`--target`, по умолчанию `example.com:443`);
4. для SOCKS5 — поддержку UDP ASSOCIATE. Если UDP или DNS должны идти через этот
   прокси, отсутствие поддержки — ошибка; если нет — информационная пометка.

Если хотя бы один прокси в разделе не прошёл проверку, `check` вернёт код `3`.
Поэтому не держите в `proxies` нерабочие записи «на всякий случай»: либо уберите
их, либо `check` будет сообщать об ошибке. Таймаут проверки задаётся полем
`timeout` у конкретного прокси.

Типичные сообщения в выводе `check` (вывод программы на английском):

- `failed to connect to proxy 127.0.0.1:1080: ... actively refused it` — на этом
  адресе и порту никто не слушает (прокси не запущен или указан не тот порт).
- `i/o timeout` — прокси не отвечает (неверный адрес, брандмауэр, перегрузка).
- `SOCKS5: invalid username or password` или
  `SOCKS5: proxy requires a username and password, but none are configured` —
  проверьте логин/пароль и их URL-кодирование в `url`.
- `HTTP proxy requires authentication (407)` — добавьте `user:pass@` в `url` или
  исправьте учётные данные.
- `UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)` —
  прокси умеет только TCP, а конфигурация требует UDP через него. Поставьте
  `udp: block` или `udp: direct` (и `dns: direct`).
- `UDP ASSOCIATE: not supported (not critical: UDP will not use this proxy)` —
  информационная пометка: UDP через этот прокси в текущей конфигурации не идёт,
  поэтому `check` проходит.

## Практические примеры

### Локальный SOCKS5-прокси с удалённым DNS

```yaml
proxies:
  main:
    url: socks5h://127.0.0.1:1080
    timeout: 10s
```

### Удалённый SOCKS5-прокси с логином и паролем

```yaml
proxies:
  work:
    url: "socks5h://user:p%40ss%3Aword@proxy.example.com:1080"
    timeout: 15s
```

### HTTP-прокси (только TCP)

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
    url: "http://user:password@10.0.0.1:3128"
    timeout: 10s

rules:
  - name: "Telegram direct"
    process: ["Telegram.exe"]
    protocols: [tcp, udp]
    action: direct
```

### Несколько прокси

```yaml
proxies:
  first:
    url: socks5h://127.0.0.1:1080
    timeout: 10s
  second:
    url: "http://user:pass@proxy.example.com:8080"
    timeout: 15s
```

Если прокси несколько, а `engine.proxy` не задан, то каждое правило с
`action: proxy` и каждая политика со значением `proxy` должны явно указывать имя
прокси — иначе ошибка
`no proxy specified (engine.proxy is not set and there are multiple proxies: ...)`.
Подробнее о выборе прокси — в разделе [Правила](rules.md).

## Смотрите также

- [Конфигурация](configuration.md) — раздел `engine`, шаблоны конфигурации.
- [Правила](rules.md) — как связать правило с прокси.
- [Устранение проблем](troubleshooting.md) — ошибки проверки прокси.
- [`config.example.yaml`](../../config.example.yaml) — пример с комментариями.
