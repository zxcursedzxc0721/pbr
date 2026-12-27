[← Назад к README](../../README.ru.md) · [English](../en/troubleshooting.md) | Русский

# Устранение проблем

На этой странице собраны частые ошибки `pbr`, сообщения об ошибках конфигурации и
способы их исправить.

Сначала полезно помнить:

- `pbr check -c pbr.yaml` **не требует прав администратора**, не загружает
  WinDivert, не меняет сеть и не перехватывает трафик. Это безопасный способ
  проверить YAML, собранные правила и доступность прокси.
- `pbr run -c pbr.yaml` требует прав администратора: WinDivert перехватывает
  трафик на уровне ядра.
- Вывод программы и сообщения об ошибках — на английском языке.
- Не запускайте `pbr` одновременно со службой `ProxyBridgeSvc` или GUI ProxyBridge.

## `check` проходит конфигурацию, но прокси завершается ошибкой (код 3)

YAML корректен (`Configuration: valid.`), проблема в прокси или сети. Прочитайте
английскую ошибку после `[FAIL]` (или пометку `UDP ASSOCIATE: not supported - ERROR`):

- `actively refused` / `connection refused` — на этом адресе и порту никто не
  слушает; запустите прокси или исправьте порт в `url`.
- `timeout` / `i/o timeout` — прокси не отвечает; проверьте адрес, порт,
  брандмауэр и то, что прокси запущен.
- `SOCKS5: invalid username or password` /
  `SOCKS5: proxy requires a username and password, but none are configured` /
  `SOCKS5: ... username or password` — исправьте логин/пароль или их
  URL-кодирование в `url`.
- `HTTP proxy requires authentication (407)` — добавьте `user:pass@` в `url` или
  исправьте учётные данные.
- `UDP ASSOCIATE ... not supported - ERROR` — конфигурация требует UDP или DNS
  через прокси, который умеет только TCP. Поставьте `udp: block` или
  `udp: direct` и `dns: direct`, либо используйте прокси с поддержкой
  UDP ASSOCIATE.

Порядок действий:

1. Запустите прокси-клиент и убедитесь, что он слушает именно тот адрес и порт,
   что указаны в `url`.
2. Проверьте адрес, порт, схему (`socks5://`, `socks5h://`, `http://`) и
   логин/пароль (спецсимволы должны быть URL-кодированы: `@` → `%40` и т. д.).
3. Убедитесь, что брандмауэр не блокирует соединение к прокси.
4. Повторите `pbr.exe check -c pbr.yaml`. Можно проверить туннель до другой цели:
   `pbr.exe check -c pbr.yaml --target 1.1.1.1:443`.
5. Уберите из раздела `proxies` нерабочие записи: если хотя бы один прокси не
   прошёл проверку, `check` возвращает код 3.

## Показано `[OK] ... UDP ASSOCIATE: not supported`, но `check` проходит

Это информационное сообщение:

```text
[INFO] ... [check] [OK] main (127.0.0.1:1080): TCP 1 ms, tunnel 15 ms, UDP ASSOCIATE: not supported (not critical: UDP will not use this proxy)
```

UDP не идёт через этот SOCKS5-прокси в текущей конфигурации (`udp: block` или
`udp: direct`, а `dns` не равен `proxy`), поэтому поддержка UDP не обязательна.
Если же UDP или DNS должны идти через этот прокси, строка становится уровнем
`ERROR` и `check` завершается кодом 3:

```text
[ERROR] ... [check] [OK] main (127.0.0.1:1080): TCP 1 ms, tunnel 15 ms, UDP ASSOCIATE: not supported - ERROR (UDP/DNS must go through this proxy)
```

В этом случае задайте `udp: block` или `udp: direct` и `dns: direct` либо
используйте SOCKS5-прокси с поддержкой UDP ASSOCIATE.

## Прокси недоступен во время работы `pbr`

При `on_unavailable: block` (единственное поддерживаемое поведение) соединения,
назначенные в прокси, обрываются, а не утекают напрямую. Это касается только
трафика через прокси; при `default_action: direct` остальные приложения
продолжают работать.

1. Проверьте прокси командой `pbr.exe check -c pbr.yaml`.
2. Если прокси работает на этом же компьютере, убедитесь, что он запущен и не
   перегружен.
3. При необходимости перезапустите прокси-клиент.
4. Запустите `pbr` с `--log-level debug`, чтобы увидеть сообщения движка о
   причине сбоя.

## Ограничения UDP и HTTP-прокси

HTTP-прокси (`http://`) — это HTTP CONNECT без TLS, только TCP. HTTP-прокси не
умеют UDP, поэтому их нельзя использовать с `udp: proxy`, `dns: proxy` и
правилами, включающими UDP (по умолчанию `protocols` равен `both`).

Что делать:

1. Для правил на HTTP-прокси указывайте `protocols: [tcp]`.
2. Задайте `dns: direct` и `udp: block` или `udp: direct`.
3. Для TCP-only SOCKS5-прокси задайте `udp: block` (рекомендуется) или
   `udp: direct`; DNS продолжит работать, потому что DNS-политика проверяется
   раньше UDP-политики.
4. Помните: `https://` не поддерживается (только `http://`, `socks5://`,
   `socks5h://`), а IPv6-литерал в адресе прокси отклоняется.

Соответствующие ошибки конфигурации:

- `rule #N "...": HTTP proxy "...": does not support UDP; use protocols: [tcp] or a SOCKS5 proxy`
- `engine.udp: proxy requires a SOCKS5 proxy: HTTP proxy "..." does not support UDP ...`
- `engine.dns: proxy requires a SOCKS5 proxy: HTTP proxy "..." cannot carry UDP DNS ...`

## Конфликт с `ProxyBridgeSvc` или GUI ProxyBridge

Два перехватчика WinDivert мешают друг другу и могут вызывать проблемы при
запуске или с трафиком. Остановите службу от имени администратора:

```powershell
sc stop ProxyBridgeSvc
sc config ProxyBridgeSvc start= demand
```

Закройте GUI-приложение ProxyBridge, если оно запущено, и только затем запускайте
`pbr`. Если `pbr` не открывает WinDivert, в сообщении об ошибке также будет
подсказка остановить службу `ProxyBridgeSvc`.

## Правило брандмауэра, распаковка движка и антивирус

- При `run` движок записывает `ProxyBridgeCore.dll`, `WinDivert.dll` и
  `WinDivert64.sys` в `%ProgramData%\pbr\runtime\<хеш>` (запасные пути:
  `%LOCALAPPDATA%\pbr\runtime\<хеш>`, затем `%TEMP%\pbr\runtime\<хеш>`) и
  добавляет входящее разрешающее правило брандмауэра Windows с именем
  `ProxyBridge relay <хеш>` для `pbr.exe`. Это нормальное поведение движка.
- Если антивирус помещает `WinDivert64.sys` в карантин, добавьте
  `%ProgramData%\pbr\runtime` в исключения. Папка runtime при необходимости
  заново создаётся из встроенных копий.
- Ошибка запуска движка выводит строку `Reason:` с пояснением кода WinDivert:

  ```text
  failed to start the ProxyBridge engine
  Reason: ...
  Engine details: ...
  If the ProxyBridgeSvc service is installed, stop it (as administrator: sc stop ProxyBridgeSvc): two WinDivert interceptors may interfere with each other.
  ```

- Коды ошибок WinDivert:
  - код 2 — драйвер отсутствует (`WinDivert64.sys was not found ...`, возможно,
    удалён или помещён в карантин антивирусом): добавьте
    `%ProgramData%\pbr\runtime` в исключения антивируса;
  - код 5 — доступ запрещён (`access denied ...`): запустите от имени
    администратора; если права уже есть, проверьте антивирус и политики
    безопасности;
  - код 577 — сбой проверки цифровой подписи (`the digital signature check for WinDivert64.sys failed ...`):
    удалите папку `%ProgramData%\pbr\runtime` и запустите `pbr` снова;
  - код 1058 — служба драйвера WinDivert отключена: удалите службу
    (`sc delete WinDivert`), затем повторите запуск или перезагрузитесь;
  - код 1275 — драйвер заблокирован политикой безопасности Windows или
    антивирусом (защита уязвимых драйверов): разрешите `WinDivert64.sys` в
    настройках безопасности/антивируса.

Чтобы удалить правило брандмауэра после остановки `pbr`, удалите правило
`ProxyBridge relay ...` в брандмауэре Windows. Папку runtime при желании можно
удалить — она будет создана заново.

## В логе не видно соединений

1. По умолчанию движок сообщает только **первое соединение** для пары «процесс +
   назначение». Используйте `--log-all-connections` (псевдоним
   `--log-connections`), чтобы писать все соединения на уровне `INFO`.
2. На уровне `DEBUG` повторяющиеся события соединений с одним процессом, PID,
   протоколом, назначением и портом пишутся только один раз — это отбрасывание
   повторов, а не сворачивание.
3. Одинаковые записи подряд сворачиваются в `(xN)`; проверьте суффикс.
4. Проверьте точное имя exe в логе. Дочерние процессы имеют свои имена и требуют
   отдельных записей в `process`.
5. Убедитесь, что правило вообще существует и включено (`enabled` не `false`), и
   проверьте его место в списке правил, который печатает `check`.

## Локальный прокси-клиент работает только в режиме «выбранные приложения»

Если прокси-клиент запущен на этом же компьютере, а `default_action: proxy` гонит
через него весь трафик, его собственные исходящие соединения могут перехватываться
и возвращаться в тот же прокси — возникает петля и предупреждения вида
`WARNING ... Failed to connect to proxy ... (10048)` или `(10055)`.

Код 10048 — «адрес уже используется», 10055 — «не хватает буферов».

Что делать:

1. Используйте `default_action: direct` и пускайте через прокси только нужные
   приложения по правилам `action: proxy`.
2. Либо добавьте правила `direct` для процесса прокси-клиента и его назначений
   (адресов).
3. Не запускайте одновременно `ProxyBridgeSvc` или GUI ProxyBridge.

## Интернет перестал работать после запуска `pbr`

1. Остановите `pbr` по **Ctrl+C** и убедитесь, что процесс `pbr.exe` завершён.
2. Если задан `default_action: proxy`, а прокси недоступен, трафик через прокси
   блокируется по замыслу (`on_unavailable: block`). Проверьте прокси командой
   `pbr.exe check -c pbr.yaml`.
3. Убедитесь, что не запущены `ProxyBridgeSvc` или GUI ProxyBridge.
4. Запустите с `--log-level debug`, чтобы увидеть сырые сообщения движка.
5. Проверьте, не блокирует ли антивирус `WinDivert64.sys` в папке runtime
   (`%ProgramData%\pbr\runtime`), и при необходимости добавьте её в исключения.

## `pbr` не запускается

- `run` требует прав администратора; откройте терминал от имени администратора
  (Win+X → «Терминал (Администратор)»). Без прав выводится
  `Administrator rights are required: WinDivert cannot intercept traffic without them.`
  и код возврата 2. Для `check` права не нужны.
- Если `pbr` сообщает
  `pbr is already running (another instance was found). Stop it (Ctrl+C in its window) and try again`,
  остановите другой экземпляр по Ctrl+C и повторите.
- Если WinDivert не открывается, проверьте `ProxyBridgeSvc`, исключения
  антивируса и пояснение `Reason:` к коду ошибки в сообщении (см. раздел про
  брандмауэр и антивирус выше).

## Ошибки конфигурации

При ошибке конфигурации `pbr` печатает (в `stderr`, код возврата 1):

```text
Configuration error in file C:\apps\pbr\pbr.yaml:
  - <описание проблемы>
```

### Неизвестное поле (`field ... not found`)

Опечатка или неподдерживаемое поле. Неизвестные поля специально отклоняются, а не
игнорируются молча. Пример вывода:

```text
Configuration error in file C:\apps\pbr\pbr.yaml:
  - failed to parse YAML: yaml: unmarshal errors:
      line 9: field log not found in type config.EngineConfig
```

- `process_regex` не поддерживается — используйте маски `*` в `process`.
- Старый вложенный раздел логирования внутри `engine` удалён — перенесите
  `log_level` и `log_file` на верхний уровень файла (без отступа).
- Любой другой неизвестный ключ в `engine`, `proxies`, `rules` или на верхнем
  уровне тоже вызовет ошибку.

### Повторяющийся ключ YAML

`mapping key "rules" already defined` (или другой ключ повторяется) — в файле два
раздела `rules:` или два одинаковых ключа. YAML не разрешает дубли ключей.
Объедините их в один раздел.

### `log_level: invalid value ... (allowed: debug, info, warning, error)`

Указано недопустимое значение уровня. Используйте `debug`, `info`, `warning` или
`error` (регистр не важен). Для предупреждений пишите полное имя `warning` —
сокращённые формы не принимаются.

### `engine.on_unavailable: value "direct" is not supported by the engine ...`

Поддерживается только `block`. Уберите `direct`, оставьте `block` или удалите
строку (по умолчанию `block`).

### `proxy ... not found in the proxies section`

В `engine.proxy`, поле `proxy:` правила или политике указано имя, которого нет в
разделе `proxies`. Исправьте написание имени.

### `no proxy specified (engine.proxy is not set and there are multiple proxies: ...)`

В конфигурации несколько прокси, а правило или политика не указали, какой
использовать. Добавьте `proxy: имя` в правило или задайте `engine.proxy`.

Также встречаются:

- `a proxy is required, but the proxies section is empty` — действие `proxy`
  выбрано, но раздел `proxies` пуст.
- `engine.proxy: proxy "..." not found in the proxies section` — неверное имя в
  `engine.proxy`.

### `the proxy field is only valid with action: proxy`

Поле `proxy:` указано у правила с `action: direct` или `action: block`. Уберите
`proxy:` из такого правила.

### `action is not set (proxy, direct or block)` / `invalid action "..." (proxy, direct or block)`

Поле `action` обязательно для каждого правила и должно быть одним из `proxy`,
`direct`, `block`.

### Ошибки в разделе `proxies`

- `proxies.<имя>: url is not set` — не указан `url`.
- `proxies.<имя>: the https scheme is not supported: the engine only supports plain HTTP CONNECT without TLS; use http, socks5 or socks5h` — используйте `http://`, `socks5://` или `socks5h://`.
- `proxies.<имя>: unsupported scheme "..." (allowed: socks5, socks5h, http)` — недопустимая схема.
- `proxies.<имя>: IPv6 proxy address is not supported by the engine (only IPv4 or a hostname)` — IPv6-литерал в адресе прокси не поддерживается.
- `proxies.<имя>: url must not contain a path (...)` / `url must not contain a query or fragment` — уберите путь, параметры и якорь из `url`.
- `proxies.<имя>: timeout must be between 1s and 120s, got ...` — таймаут проверки должен быть от 1s до 120s.
- `proxies.<имя>: url specifies a password without a username` — добавьте логин.
- `proxies.<имя>: username and password must not exceed 255 bytes` — сократите логин/пароль.
- `proxies: the engine supports at most 32 proxies, got N` — удалите лишние прокси.

### `dns: proxy` и `udp: proxy` требуют SOCKS5

Для HTTP-прокси или пустого/неверного выбора прокси эти политики не работают.
Поставьте `dns: direct` и `udp: block` или `udp: direct`, либо используйте
SOCKS5-прокси.

### Правило с `domains` не срабатывает

Проверьте по порядку:

1. Задан ли `dns: direct`? При `dns: proxy` домены не определяются.
2. Не использует ли приложение DoH/DoT («защищённый DNS» в браузере) и не
   прописано ли имя в `hosts`? Тогда домен может быть неизвестен — используйте
   `ips`.
3. Нет ли опечатки в домене? Для поддоменов нужен `*.example.com`.
4. Стоит ли правило **выше** более широкого правила, которое перехватывает этот
   трафик первым?
5. Не отключено ли правило (`enabled` не `false`)?
6. Разрешило ли приложение домен заново после запуска `pbr`? Выполните
   `ipconfig /flushdns` и перезапустите приложение.

### Ошибки аргументов

- `Error: logging options (--log-*) apply only to run` — флаги `--log-level`,
  `--log-file`, `--log-format`, `--log-all-connections` нельзя использовать с
  `check`.
- `Error: --target applies only to the check command` — `--target` нельзя
  использовать с `run`.
- `Error: unknown option "..."` и `Hint: pbr.exe help` — незнакомый флаг.
- `Error: no configuration file specified, and pbr.yaml was not found next to pbr.exe or in the current directory.`
  — для `run` не найден `pbr.yaml`; укажите `-c pbr.yaml`.
- `Error: no configuration file specified. Use: pbr.exe check -c pbr.yaml` — то же
  для `check`.

### Не удалось открыть файл лога

Если `log_file` или `--log-file` указывает на папку или нет прав на запись, `run`
завершается с ошибкой и кодом 1. Укажите путь к файлу в доступной папке.

## Удаление

1. Остановите `pbr` по Ctrl+C, затем удалите `pbr.exe`, `pbr.yaml` и созданные
   вами файлы логов.
2. При желании удалите `%ProgramData%\pbr` (а также `%LOCALAPPDATA%\pbr` или
   `%TEMP%\pbr`, если использовались запасные папки).
3. При желании удалите правило брандмауэра Windows `ProxyBridge relay <хеш>`,
   созданное движком.

`pbr` не устанавливает службу или постоянные системные компоненты.

## Смотрите также

- [Конфигурация](configuration.md) — разбор всех полей и шаблоны.
- [Прокси](proxies.md) — схемы URL, авторизация, UDP ASSOCIATE.
- [Правила](rules.md) — поля правил и порядок проверки.
- [Логирование](logging.md) — уровни и формат логов.
- [Как это устроено](how-it-works.md) — движок, runtime и брандмауэр.
