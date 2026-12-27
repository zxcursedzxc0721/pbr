[← Назад к README](../../README.ru.md) · [English](../en/licenses.md) | Русский

# Лицензии

`pbr` распространяется под лицензией MIT и включает неизменённые сторонние
компоненты. Ниже — краткий обзор; юридическую силу имеют оригинальные тексты
лицензий в файлах репозитория (на английском языке). Русский текст на этой
странице носит исключительно информационный характер.

## pbr

- Исходный код `pbr` — лицензия **MIT**.
- Полный текст: [`LICENSE`](../../LICENSE).

## ProxyBridgeCore (движок)

- Файл: `ProxyBridgeCore.dll`, версия **4.4.0** (встроен в `pbr.exe` в
  неизменённом виде).
- Проект: <https://github.com/InterceptSuite/ProxyBridge>.
- Авторские права: Copyright (c) 2025 Anof-cyber/InterceptSuite.
- Лицензия: **MIT**.
- Полный текст: [`assets/LICENSE-ProxyBridge.txt`](../../assets/LICENSE-ProxyBridge.txt).

`pbr` — независимая командная обёртка, которая вызывает публичный C API движка
(`ProxyBridge_AddProxyConfig`, `ProxyBridge_AddRule`, `ProxyBridge_Start`,
`ProxyBridge_Stop`, колбэки логов и соединений). `pbr` не является официальным
продуктом InterceptSuite и не поддерживается ею.

## WinDivert

- Файлы: `WinDivert.dll`, `WinDivert64.sys` (встроены в `pbr.exe` и
  распаковываются во время работы).
- Проект: <https://github.com/basil00/WinDivert>.
- Лицензирование: **LGPLv3 / GPLv3 / GPLv2**; `pbr` использует и
  распространяет эти файлы на условиях **GNU Lesser General Public License
  version 3 (LGPLv3)**. Файлы не изменяются и загружаются как динамические
  библиотеки во время работы, а не компонуются статически.
- Полные тексты (LGPLv3, GPLv3, GPLv2):
  [`assets/LICENSE-WinDivert.txt`](../../assets/LICENSE-WinDivert.txt).

## gopkg.in/yaml.v3

- Модуль: `gopkg.in/yaml.v3` v3.0.1 (статически скомпонован в `pbr.exe`).
- Лицензия: **MIT / Apache-2.0** (двойное лицензирование: MIT для файлов,
  перенесённых из libyaml, Copyright (c) 2006-2011 Kirill Simonov; Apache
  License 2.0 для остальных файлов, Copyright (c) 2011-2019 Canonical Ltd).
- Полный текст: [`assets/LICENSE-yaml.v3.txt`](../../assets/LICENSE-yaml.v3.txt).

## Стандартная библиотека Go

Стандартная библиотека и среда выполнения Go распространяются под лицензией
BSD 3-Clause.

## Уведомления и тексты лицензий

- [`THIRD_PARTY_NOTICES.md`](../../THIRD_PARTY_NOTICES.md) — уведомления о
  сторонних компонентах.
- [`LICENSE`](../../LICENSE) — лицензия `pbr` (MIT).
- [`assets/LICENSE-ProxyBridge.txt`](../../assets/LICENSE-ProxyBridge.txt) —
  ProxyBridge (MIT).
- [`assets/LICENSE-WinDivert.txt`](../../assets/LICENSE-WinDivert.txt) —
  WinDivert (LGPLv3/GPLv3/GPLv2).
- [`assets/LICENSE-yaml.v3.txt`](../../assets/LICENSE-yaml.v3.txt) —
  gopkg.in/yaml.v3 (MIT/Apache-2.0).

Смотрите также: [Как это устроено](how-it-works.md), [Участие в проекте](contributing.md),
[README.ru.md](../../README.ru.md).
