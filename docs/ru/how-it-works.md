[← Назад к README](../../README.ru.md) · [English](../en/how-it-works.md) | Русский

# Как это устроено

`pbr` — небольшая консольная обёртка над движком **ProxyBridge 4.4.0** для
Windows. Сам `pbr` не перехватывает пакеты и не реализует SOCKS5 или HTTP: разбор
YAML, проверку прокси, логирование и управление движком делает код на Go, а
перехват трафика и прокси-туннели — встроенный движок и WinDivert.

## Компоненты

```text
pbr.exe
 +- internal/config  - разбор YAML, проверка, сборка правил движка
 +- internal/probe   - проверка прокси для check (SOCKS5, UDP ASSOCIATE, HTTP CONNECT)
 +- internal/logx    - текстовый/JSON логгер, сворачивание, цвета, запись в файл
 +- internal/engine  - распаковка и загрузка ProxyBridgeCore.dll, вызовы C API
 +- assets           - встроенные ProxyBridgeCore.dll, WinDivert.dll, WinDivert64.sys, лицензии
```

- `internal/config` читает строгий YAML (неизвестные поля отклоняются),
  проверяет значения, выбирает прокси для политик и правил и компилирует
  конфигурацию в упорядоченный список правил движка.
- `internal/probe` используется командой `check`: проверяет TCP-соединение с
  прокси, авторизацию, открытие туннеля до цели и для SOCKS5 — поддержку
  UDP ASSOCIATE.
- `internal/logx` отвечает за текстовый и JSON Lines вывод, сворачивание
  одинаковых записей, цвета и запись в файл.
- `internal/engine` распаковывает встроенные бинарные файлы, загружает
  `ProxyBridgeCore.dll` и вызывает её C API.
- `assets` содержит встроенные `ProxyBridgeCore.dll` (4.4.0, MIT),
  `WinDivert.dll`, `WinDivert64.sys` (LGPLv3) и тексты лицензий.

## Поток данных при `run`

```text
pbr.yaml + аргументы командной строки
        |
        v
internal/config: разбор YAML, проверка, сборка правил
        |
        v
internal/engine: распаковка runtime и загрузка ProxyBridgeCore.dll
        |
        v
ProxyBridgeCore.dll 4.4.0 (неизменённый, MIT)
        |
        v
WinDivert.dll + WinDivert64.sys (LGPLv3), перехват пакетов в ядре Windows
```

1. `pbr` разбирает аргументы, находит конфигурацию (`-c` или `pbr.yaml` рядом с
   `pbr.exe`, затем в текущем каталоге) и загружает её через `internal/config`.
2. Настраивается логгер по `log_level`, `log_file` и флагам `--log-*`.
3. Проверяются права администратора и захватывается глобальный мьютекс (один
   экземпляр `pbr` на компьютер).
4. `pbr` печатает список прокси, политику и собранные правила движка.
5. `internal/engine` распаковывает три встроенных бинарных файла в
   `%ProgramData%\pbr\runtime\<хеш>` и загружает оттуда `ProxyBridgeCore.dll`
   через `LoadLibraryEx`. Запасные пути, если в `%ProgramData%` нет прав:
   `%LOCALAPPDATA%\pbr\runtime\<хеш>`, затем `%TEMP%\pbr\runtime\<хеш>`.
6. Движок получает прокси и правила через C API: `ProxyBridge_AddProxyConfig`,
   `ProxyBridge_AddRule`, `ProxyBridge_Start`; при остановке вызывается
   `ProxyBridge_Stop`. `pbr` подписывается на колбэки логов и соединений движка
   и передаёт их в логгер (записи источников `engine` и `conn`).
7. Движок через WinDivert перехватывает соединения в ядре Windows и направляет
   их через прокси, напрямую или блокирует согласно правилам.
8. По **Ctrl+C** `pbr` вызывает `ProxyBridge_Stop`, дожидается остановки движка,
   освобождает WinDivert и завершается.

Сам `pbr.exe` не перехватывает пакеты и не реализует сетевые протоколы
прокси-серверов: это делают `ProxyBridgeCore.dll` и WinDivert.

## Брандмауэр Windows

При старте движок добавляет в брандмауэр Windows входящее разрешающее правило для
`pbr.exe` с именем `ProxyBridge relay <хеш>`. В логе это выглядит так:

```text
[INFO] [2026-12-26 12:00:00] [engine] Windows Firewall: added an inbound allow rule for pbr.exe.
```

После остановки `pbr` правило можно удалить, если оно не нужно. Подробнее о
runtime, антивирусе и ошибках WinDivert — в разделе
[Устранение проблем](troubleshooting.md).

## Компиляция и порядок правил

`internal/config` собирает правила движка в фиксированном порядке (срабатывает
первое подходящее):

1. **LAN** при `allow_lan: true` — явные диапазоны LAN, loopback, link-local,
   CGNAT и multicast → напрямую.
2. **Включённые пользовательские правила** в порядке YAML.
3. **DNS-политика** — порт 53 (TCP+UDP), напрямую или через SOCKS5.
4. **UDP-политика** — оставшийся UDP.
5. **IPv6-политика** — оставшийся IPv6 (`::/0`).
6. **Действие по умолчанию** — весь оставшийся трафик.

Политики LAN, DNS и UDP получают явный фильтр адресов вместо `*`, чтобы движок
не переносил их в конец, а политика IPv6 использует `::/0`. Правило по умолчанию
и любое пользовательское правило с `process: "*"` без фильтров
`domains`/`ips`/`ports` движок считает запасным и проверяет последним; `check` и
`run` предупреждают, если такое пользовательское правило не является последним
включённым.

## Что никогда не перехватывается

Независимо от правил движок сам пропускает напрямую:

- трафик собственного процесса `pbr.exe`;
- соединения к адресам и портам настроенных прокси (защита от зацикливания);
- DHCP.

При `allow_lan: true` (по умолчанию) первым правилом идут напрямую LAN, localhost,
link-local, CGNAT и multicast-адреса. Кроме того, `pbr` не расшифровывает TLS:
HTTPS идёт через туннель как есть. `pbr` — не VPN и не прокси-сервер, а
маршрутизатор соединений по процессу, адресу, домену, порту и протоколу.

## Независимость и лицензии

`pbr` — независимый проект. Он **не** является официальным продуктом
InterceptSuite, не аффилирован с InterceptSuite и не поддерживается ею. Проект
встраивает и загружает неизменённый `ProxyBridgeCore.dll` версии 4.4.0 под
лицензией MIT и использует WinDivert под LGPLv3.

Подробности:

- [Лицензии](licenses.md)
- [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md)
- [`LICENSE`](../../LICENSE) — лицензия `pbr` (MIT)
- [`assets/LICENSE-ProxyBridge.txt`](../../assets/LICENSE-ProxyBridge.txt)
- [`assets/LICENSE-WinDivert.txt`](../../assets/LICENSE-WinDivert.txt)
- [`assets/LICENSE-yaml.v3.txt`](../../assets/LICENSE-yaml.v3.txt)

Смотрите также: [Конфигурация](configuration.md), [Правила](rules.md),
[Логирование](logging.md), [Сборка](building.md), [Устранение проблем](troubleshooting.md).
