[← Назад к README](../../README.ru.md) · [English](../en/building.md) | Русский

# Сборка

## Требования

- Windows 10 или 11 x64.
- Go 1.26 или новее (см. `go.mod`).
- В папке `assets` должны присутствовать встроенные бинарные файлы, в частности
  `assets\ProxyBridgeCore.dll`: без них `build.ps1` завершится ошибкой
  `assets\ProxyBridgeCore.dll not found: engine binaries must be present in the assets folder.`
- Сборка кросс-компилируется под `windows/amd64` и не требует CGO.

`dist\pbr.exe` — артефакт сборки: он игнорируется git (`dist/` в `.gitignore`) и не
поставляется в репозитории. Соберите его после клонирования из корня проекта.

## Быстрая сборка

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

Скрипт:

1. Проверяет наличие `assets\ProxyBridgeCore.dll`.
2. Задаёт `GOOS=windows`, `GOARCH=amd64`, `CGO_ENABLED=0`.
3. Запускает `go test ./...`.
4. Запускает `go vet -unsafeptr=false ./...` (проверка `unsafeptr` отключена,
   потому что `cstr()` в `internal/engine` намеренно преобразует `uintptr` из
   C-колбэка в указатель; остальные проверки включены).
5. Создаёт папку `dist` и собирает `dist\pbr.exe` командой
   `go build -trimpath -ldflags '-s -w' -o dist\pbr.exe .`.
6. Запускает `dist\pbr.exe version` для проверки результата:

   ```text
   pbr 1.0.0 (engine ProxyBridgeCore 4.4.0, embedded)
   ```

7. Печатает версию и размер готового файла.

Если любой шаг завершается с ненулевым кодом, скрипт останавливается с этим
кодом.

С ключом `-SkipTests` тесты и `go vet` пропускаются, сборка выполняется сразу:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1 -SkipTests
```

## Ручная сборка

Из корня проекта:

```powershell
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go test ./...
go vet -unsafeptr=false ./...
New-Item -ItemType Directory -Force dist | Out-Null
go build -trimpath -ldflags '-s -w' -o dist\pbr.exe .
```

Команда `go build` создаст `dist\pbr.exe`; папку `dist` нужно создать заранее
(это делает `build.ps1` и указанная выше команда `New-Item`).

## CI и релизы (GitHub Actions)

Workflow `.github/workflows/build.yml` запускается на `windows-latest`:

- при push в ветку `main`;
- при push тега вида `v*`;
- при pull request;
- вручную (`workflow_dispatch`).

Шаги:

1. `actions/checkout@v4` и `actions/setup-go@v5` с `go-version-file: go.mod`.
2. `.\build.ps1` — тесты, `go vet` и сборка `dist/pbr.exe`.
3. Загрузка артефакта `pbr-windows-amd64` (`dist/pbr.exe`; если файла нет —
   ошибка).
4. На push (не на pull request) — публикация или обновление GitHub Release:
   - если сборка запущена по тегу, тег берётся из `GITHUB_REF_NAME`;
   - если по ветке, тег формируется как `v<версия>` из константы `version` в
     `main.go` (регулярное выражение `^\s*version\s*=\s*"([^"]+)"`);
   - если релиз уже существует, выполняется
     `gh release upload $tag dist/pbr.exe --clobber`;
   - иначе — `gh release create $tag dist/pbr.exe --title "pbr $tag"` с
     `--generate-notes --latest` (для ветки дополнительно `--target` с SHA
     коммита).

Поэтому при выпуске новой версии обновите константу `version` в `main.go` (и
`engineVersion`, если меняется движок). Workflow использует `contents: write`
для публикации релиза.

## Проверки перед отправкой изменений

```powershell
gofmt -l .
go test ./...
go vet -unsafeptr=false ./...
```

Тест `internal/config/docs_test.go` проверяет, что полные шаблоны конфигурации
разбираются текущей строгой схемой. Если вы меняете документацию или схему
конфигурации, убедитесь, что тесты проходят. Подробнее — в разделе
[Участие в проекте](contributing.md).

Смотрите также: [Быстрый старт](quick-start.md), [Конфигурация](configuration.md),
[Как это устроено](how-it-works.md), [Лицензии](licenses.md).
