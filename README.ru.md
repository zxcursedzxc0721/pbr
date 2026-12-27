<p align="center">
  <img src="docs/banner-ru.png" alt="pbr - не VPN и не прокси-сервер, просто ваши правила" width="100%">
</p>

<p align="center">
  <a href="https://github.com/zxcursedzxc0721/pbr/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/zxcursedzxc0721/pbr/build.yml?branch=main&style=for-the-badge&label=build" alt="Сборка"></a>
  <a href="https://github.com/zxcursedzxc0721/pbr/releases/latest"><img src="https://img.shields.io/github/v/release/zxcursedzxc0721/pbr?style=for-the-badge&label=release" alt="Релиз"></a>
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/github/license/zxcursedzxc0721/pbr?style=for-the-badge&label=license&color=blue" alt="Лицензия">
</p>

<p align="center">
  <a href="https://github.com/zxcursedzxc0721/pbr/releases/latest"><b>Скачать pbr</b></a>
</p>

<p align="center">
  <a href="README.md">English</a> | Русский
</p>

`pbr` — консольный маршрутизатор трафика для Windows. Он направляет соединения
выбранных приложений через ваш существующий SOCKS5- или HTTP-прокси, пускает их
напрямую или блокирует — по простым правилам в YAML-файле.

> **`pbr` — не VPN и не прокси-сервер.** Он не предоставляет собственный прокси и
> сам по себе не меняет ваш IP-адрес. Вам нужен существующий SOCKS5, SOCKS5H или
> HTTP CONNECT прокси; `pbr` решает, какой трафик Windows пойдёт через него, какой
> напрямую, а какой будет заблокирован.

## Что нужно

- Windows 10 или 11 x64.
- `pbr.exe` из [последнего релиза](https://github.com/zxcursedzxc0721/pbr/releases/latest).
- Запущенный SOCKS5 (`socks5://`, `socks5h://`) или HTTP CONNECT (`http://`) прокси.
- YAML-файл конфигурации. Начните с копии [`config.example.yaml`](config.example.yaml)
  под именем `pbr.yaml`.

## Что можно делать

- Пускать через прокси **только выбранные приложения**, остальное — напрямую.
- Пускать **весь трафик** через прокси с исключениями напрямую для отдельных
  приложений, доменов или диапазонов IP.
- **Блокировать** приложение или сайт, пока остальное работает как обычно.
- Настроить **несколько прокси** и выбирать в каждом правиле, какой из них использовать.

## Быстрый старт

1. Скачайте `pbr.exe` из [релизов](https://github.com/zxcursedzxc0721/pbr/releases/latest)
   и положите в любую папку, например `C:\pbr\pbr.exe`.
2. Скопируйте `config.example.yaml` в `pbr.yaml` рядом с `pbr.exe` и отредактируйте:
   укажите URL вашего прокси и приложения или трафик, который нужно маршрутизировать.
   Все параметры описаны в [справочнике конфигурации](docs/ru/configuration.md).
3. Проверьте конфигурацию и прокси — **без перехвата и без прав администратора**:

   ```powershell
   .\pbr.exe check -c pbr.yaml
   ```

   Код возврата `0` — всё готово; `3` — проверка прокси не пройдена; `1` — ошибка
   аргументов или конфигурации.
4. Откройте терминал **от имени администратора** и запустите:

   ```powershell
   .\pbr.exe run -c pbr.yaml
   ```

   При запуске печатаются собранные правила, затем записи о соединениях. Остановка —
   **Ctrl+C**.

Если файл называется `pbr.yaml` и лежит рядом с `pbr.exe` или в текущем каталоге,
`-c` можно не указывать: используйте `.\pbr.exe` или `.\pbr.exe check`.

## Навигация

| Раздел | Что внутри |
|---|---|
| [Быстрый старт](docs/ru/quick-start.md) | Все команды и параметры, коды возврата, первый запуск и остановка |
| [Настройка прокси](docs/ru/proxies.md) | SOCKS5, SOCKS5H, HTTP CONNECT, авторизация, UDP, таймауты |
| [Правила маршрутизации](docs/ru/rules.md) | Совпадения по процессу, домену, IP, порту и протоколу; порядок правил и примеры |
| [Справочник конфигурации](docs/ru/configuration.md) | Все параметры `engine`, `proxies`, `rules` и готовые полные шаблоны |
| [Логирование](docs/ru/logging.md) | Уровни, текстовый и JSON-формат, сворачивание повторов, файл лога, отладка |
| [Решение проблем / FAQ](docs/ru/troubleshooting.md) | Типичные ошибки и исправления: недоступный прокси, домены, UDP, WinDivert, брандмауэр, конфликт с `ProxyBridgeSvc` |
| [Как это работает](docs/ru/how-it-works.md) | Путь запроса, встроенный движок и WinDivert, распаковка при запуске, правило брандмауэра |
| [Сборка из исходников](docs/ru/building.md) | `build.ps1`, тесты, ручная кросс-компиляция и релиз в CI |
| [Участие в проекте](docs/ru/contributing.md) | Как сообщать об ошибках и присылать изменения |
| [Лицензия и сторонние компоненты](docs/ru/licenses.md) | Лицензии `pbr` и встроенных компонентов |

## Важно знать

- **Для `run` нужны права администратора.** Для `check` они не нужны, и он не
  перехватывает трафик.
- **Не запускайте `pbr` одновременно со службой `ProxyBridgeSvc` или GUI-приложением
  ProxyBridge.** Два перехватчика WinDivert мешают друг другу. Сначала остановите
  службу (от администратора: `sc stop ProxyBridgeSvc`) или отключите её автозапуск
  (`sc config ProxyBridgeSvc start= demand`).
- **Антивирус может ругаться на WinDivert.** Движок распаковывается в
  `%ProgramData%\pbr\runtime\<hash>` (с запасными папками для пользователя) и включает
  драйвер WinDivert. Если его блокируют, добавьте эту папку в исключения антивируса.
  Движок также добавляет в брандмауэр Windows входящее разрешающее правило для `pbr.exe`.
- Один конфиг на запуск; горячая перезагрузка не поддерживается. После правки
  `pbr.yaml` остановите `pbr` через Ctrl+C и запустите снова.

## Лицензия

`pbr` распространяется по лицензии MIT. См. [LICENSE](LICENSE),
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) и
[Лицензия и сторонние компоненты](docs/ru/licenses.md).
