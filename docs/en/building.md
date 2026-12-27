[← Back to README](../../README.md) · English | [Русский](../ru/building.md)

# Building from Source

## Requirements

- Windows 10 or 11 x64.
- Go 1.26 or newer (the build cross-compiles for `windows/amd64` and does not
  need CGO).
- The engine binaries must be present in `assets` (in particular
  `assets\ProxyBridgeCore.dll`) when you build from the repository.
- PowerShell 5.1 or newer for `build.ps1`.

## Build with the script

From the project root:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
```

`dist\pbr.exe` is a build artifact: it is ignored by git and is not shipped in
the repository.

What the script does:

1. Checks that `assets\ProxyBridgeCore.dll` exists.
2. Sets `GOOS=windows`, `GOARCH=amd64`, and `CGO_ENABLED=0`.
3. Runs:

   ```powershell
   go test ./...
   go vet -unsafeptr=false ./...
   ```

   The `unsafeptr=false` setting disables only the `unsafeptr` analyzer, because
   the engine callback trampolines intentionally convert a C callback `uintptr`
   to a pointer; all other vet checks stay enabled.
4. Creates `dist` and builds:

   ```powershell
   go build -trimpath -ldflags '-s -w' -o dist\pbr.exe .
   ```

5. Runs `dist\pbr.exe version` and prints the result.
6. Prints the final path and size, for example
   `Done: <project root>\dist\pbr.exe (4.12 MB)`.

### `-SkipTests`

Pass `-SkipTests` to skip `go test ./...` and `go vet -unsafeptr=false ./...`
and only build:

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1 -SkipTests
```

## Manual build

From the project root in PowerShell:

```powershell
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go test ./...
go vet -unsafeptr=false ./...
go build -trimpath -ldflags '-s -w' -o dist\pbr.exe .
```

You can then check the result:

```powershell
.\dist\pbr.exe version
```

Expected output:

```text
pbr 1.0.0 (engine ProxyBridgeCore 4.4.0, embedded)
```

## Tests

`go test ./...` runs unit tests only. They do not load WinDivert, do not
intercept traffic, and do not require administrator rights. The configuration
tests include a check that the complete YAML templates in `docs/en/` and
`docs/ru/` parse with the current strict schema, so keep documentation templates
valid when editing docs.

## Continuous integration and releases

The GitHub Actions workflow in `.github/workflows/build.yml` runs on pushes to
`main`, tags matching `v*`, pull requests, and manual dispatches:

- The `build` job runs on `windows-latest`, installs Go from `go.mod`, and runs
  `.\build.ps1` (tests, vet, and build).
- It uploads `dist/pbr.exe` as the `pbr-windows-amd64` artifact.
- On a push, it publishes or updates a GitHub release:
  - for a tag push, the release tag is the pushed tag;
  - for a branch push, the version is read from the `version` constant in
    `main.go` and the tag is `v<version>`;
  - if the release already exists, `dist/pbr.exe` is uploaded with
    `--clobber`; otherwise a new release is created with generated notes and
    marked as latest.

To publish a new version, update the `version` constant in `main.go` (and
`engineVersion` if the engine changes), make sure the tests pass, and push to
`main` (or push a `v*` tag).

## Related pages

- [Quick Start](quick-start.md)
- [Contributing](contributing.md)
- [How it works](how-it-works.md)
- [Licenses](licenses.md)
