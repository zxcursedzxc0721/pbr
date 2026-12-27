[← Назад к README](../../README.ru.md) · [English](../en/quick-start.md) | Русский

# Быстрый старт

`pbr` — небольшая консольная утилита для Windows, которая перехватывает сетевые
соединения и по правилам из YAML-файла решает, что с ними делать: отправить через
SOCKS5- или HTTP-прокси, пустить напрямую или заблокировать. Один `pbr.exe` и один
конфигурационный файл — без GUI, службы Windows и установщика.

Важно понимать:

- `pbr` — **не VPN и не прокси-сервер**. Он не шифрует и не расшифровывает трафик:
  HTTPS идёт через туннель как есть. `pbr` смотрит только на процесс, адрес, домен,
  порт и протокол соединения.
- `pbr` — обёртка над движком **ProxyBridge 4.4.0** и использует WinDivert для
  перехвата трафика на уровне ядра.
- Один экземпляр `pbr` на компьютер. Не запускайте его одновременно со службой
  `ProxyBridgeSvc` или GUI-приложением ProxyBridge.

## Что понадобится

- Windows 10 или 11 x64.
- `pbr.exe` — скачайте из [GitHub Releases](https://github.com/zxcursedzxc0721/pbr/releases/latest).
- Уже запущенный и работающий SOCKS5- или HTTP-прокси (локальный или удалённый).
- Файл `pbr.yaml` — копия [`config.example.yaml`](../../config.example.yaml), изменённая
  под ваш прокси и задачи.
- Права администратора — только для `run`. Для `check` они не нужны.

## Быстрый старт

1. **Скачайте `pbr.exe`** со страницы
   [GitHub Releases](https://github.com/zxcursedzxc0721/pbr/releases/latest) и положите
   его в удобную папку, например `C:\apps\pbr\`.

2. **Создайте `pbr.yaml`** рядом с `pbr.exe`: скопируйте
   [`config.example.yaml`](../../config.example.yaml) в `pbr.yaml` и отредактируйте под
   свою схему. Пример рассчитан на локальный SOCKS5-прокси на `127.0.0.1:1080`.
   Минимальный рабочий пример, где через прокси идёт только Chrome:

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

   Подробнее о полях: [Конфигурация](configuration.md), [Прокси](proxies.md),
   [Правила](rules.md).

3. **Проверьте конфигурацию и прокси** без запуска перехвата. Права администратора
   не нужны:

   ```powershell
   .\pbr.exe check -c pbr.yaml
   ```

   Успех — `Configuration: valid.`, все прокси отмечены `[OK]`, код возврата `0`.
   Код `3` означает, что какой-то прокси не прошёл проверку (причина — в строке
   `[FAIL]`), код `1` — ошибка аргументов или конфигурации.

4. **Запустите перехват от имени администратора.** Откройте терминал через
   Win+X → «Терминал (Администратор)» и выполните:

   ```powershell
   .\pbr.exe run -c pbr.yaml
   ```

   При запуске печатаются собранные правила, затем записи о соединениях, например:

   ```text
   [INFO] [2026-12-26 12:00:00] [pbr] pbr 1.0.0 starting
   [INFO] [2026-12-26 12:00:00] [engine] Windows Firewall: added an inbound allow rule for pbr.exe.
   [INFO] [2026-12-26 12:00:00] [pbr] pbr is running: traffic is redirected according to the rules. Press Ctrl+C to stop.
   [INFO] [2026-12-26 12:00:01] [conn] chrome.exe (42) TCP example.com (1.2.3.4):443 -> proxy SOCKS5://127.0.0.1:1080
   ```

   Остановка — **Ctrl+C** в окне, где запущен `pbr`. Программа дождётся остановки
   движка и освободит WinDivert.

Если файл называется `pbr.yaml` и лежит рядом с `pbr.exe` или в текущем каталоге,
`-c` можно не указывать: достаточно `pbr.exe` или `pbr.exe check`.

> **Важно:** не запускайте `pbr` одновременно с установленной службой
> `ProxyBridgeSvc` или GUI-приложением ProxyBridge — два перехватчика WinDivert мешают
> друг другу. Сначала остановите службу от администратора:
> `sc stop ProxyBridgeSvc`, а при необходимости отключите автозапуск:
> `sc config ProxyBridgeSvc start= demand`.

Изменения в конфигурации применяются только после перезапуска `pbr`: горячей
перезагрузки нет.

## Где искать конфигурацию

Если флаг `-c` / `--config` не указан, `pbr` ищет `pbr.yaml` в таком порядке:

1. рядом с `pbr.exe`;
2. в текущем рабочем каталоге.

Путь к конфигурации можно передать и позиционно: `pbr.exe pbr.yaml`,
`pbr.exe check pbr.yaml`. Если файл не найден, выводится ошибка
`no configuration file specified` и код возврата `1`.

## Команды

```text
pbr.exe [run] -c <file> [options]                 start traffic redirection (admin)
pbr.exe check -c <file> [--target host:port]     validate config and proxy availability
pbr.exe version                                  print version
pbr.exe help                                     print help
```

`run` — команда по умолчанию: `pbr.exe -c pbr.yaml` запускает перехват. `version`
печатает:

```text
pbr 1.0.0 (engine ProxyBridgeCore 4.4.0, embedded)
```

## Параметры

| Параметр | Команда | Описание |
|---|---|---|
| `-c`, `--config <file>` | run, check | YAML-конфигурация. По умолчанию: `pbr.yaml` рядом с `pbr.exe`, затем `pbr.yaml` в текущем каталоге. |
| `--log-level <level>` | run | `debug`, `info`, `warning` или `error` (регистр не важен). Переопределяет `log_level`. Пишите полное имя уровня `warning`; сокращения не принимаются. |
| `--log-file <path>` | run | Дополнительно писать логи в файл; переопределяет `log_file`. Пустое значение (`--log-file=`) отключает запись в файл. |
| `--log-format <format>` | run | `text` (по умолчанию) или `json` (по одному JSON-объекту в строке). |
| `--log-all-connections` | run | Писать каждое соединение, а не только первое для пары «процесс + назначение» (включает режим всех соединений движка на уровне INFO). Псевдоним: `--log-connections`. |
| `--no-color` | run, check | Отключить цвета. Цвета также отключаются переменной окружения `NO_COLOR`, при выводе не в терминал и для JSON. Для `check` параметр принимается, но вывод всегда без цветов. |
| `--target <host:port>` | check | Цель проверки туннеля. По умолчанию: `example.com:443`. |
| `-h`, `--help` | любая | Вывести справку и завершиться. |
| `--version` | любая | Вывести версию и завершиться. |

Ограничения:

- Параметры логирования (`--log-level`, `--log-file`, `--log-format`,
  `--log-all-connections`) относятся только к `run`. С командой `check` они
  отклоняются с ошибкой `Error: logging options (--log-*) apply only to run`.
- `--target` относится только к `check` и отклоняется для `run` с ошибкой
  `Error: --target applies only to the check command`.

## Коды возврата

| Код | Значение |
|---|---|
| 0 | Успех. |
| 1 | Ошибка аргументов или конфигурации. |
| 2 | Нет прав администратора, ошибка драйвера/движка, сбой запуска или `pbr` уже запущен. |
| 3 | `check` не пройден (прокси недоступен или не поддерживает обязательный UDP). |

## Что дальше

- [Прокси](proxies.md) — схемы URL, логин и пароль, UDP ASSOCIATE.
- [Правила](rules.md) — все поля правил и порядок их проверки.
- [Конфигурация](configuration.md) — подробный разбор каждого параметра и готовые шаблоны.
- [Логирование](logging.md) — уровни, формат, JSON Lines и файлы логов.
- [Устранение проблем](troubleshooting.md) — частые ошибки и способы их исправить.
- [Как это устроено](how-it-works.md), [Сборка](building.md),
  [Участие в проекте](contributing.md), [Лицензии](licenses.md).
