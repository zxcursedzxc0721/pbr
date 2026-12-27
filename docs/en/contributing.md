[← Back to README](../../README.md) · English | [Русский](../ru/contributing.md)

# Contributing

Contributions to `pbr` are welcome. The project lives at
<https://github.com/zxcursedzxc0721/pbr>.

## Reporting issues

When opening an issue, include:

- the `pbr` version (`pbr.exe version`) and the engine version it prints;
- your Windows version and architecture (for example, Windows 11 x64);
- the command you ran (`run` or `check`) and its options;
- the relevant part of your configuration, **with credentials and personal data
  redacted**;
- the exact program output or log lines, copied as text when possible;
- steps to reproduce the problem, what you expected, and what happened instead.

Never paste real proxy usernames, passwords, private host names, or other
secrets. If logs are needed, reproduce with `--log-level debug` (and optionally
`--log-file pbr.log`) and redact sensitive values before posting.

## Pull requests

1. Fork the repository and create a focused branch for your change.
2. Keep changes small and consistent with the existing code style and package
   layout (`internal/config`, `internal/probe`, `internal/logx`,
   `internal/engine`, `assets`).
3. Format, test, vet, and build before submitting:

   ```powershell
   gofmt -l .
   go test ./...
   go vet -unsafeptr=false ./...
   powershell -ExecutionPolicy Bypass -File .\build.ps1
   ```

   `go vet` is run with `-unsafeptr=false` because the engine callback
   trampolines intentionally convert C callback `uintptr` values to pointers;
   keep all other vet checks enabled.
4. Describe what changed, why, and how you tested it. Link related issues.
5. Make sure CI (`.github/workflows/build.yml`) passes.

## Documentation changes

- Keep English and Russian documentation in sync: update `README.md` and
  `README.ru.md`, and the matching pages under `docs/en/` and `docs/ru/`
  together.
- Keep complete YAML templates valid against the current strict schema.
  `internal/config/docs_test.go` parses every complete template in `docs/en/`
  and `docs/ru/` during `go test ./...`; update that test if you add
  documentation with templates that should be checked.
- Use top-level `log_level` and `log_file` in templates (not a section inside
  `engine`), valid levels only, and remember that unknown fields are rejected.
- Console output and error strings are plain English ASCII. Keep them consistent
  with the program; do not add emojis or decorative separators.
- Never include secrets, real credentials, or personal paths in examples, tests,
  or documentation.

## Tests and network safety

- Automated tests must not intercept live traffic. Do not start WinDivert, do
  not load `ProxyBridgeCore.dll`, and do not require administrator rights in
  tests.
- Use unit tests and the `check` path for validation. Tests that exercise
  networking must use local loopback test servers and must not make dangerous
  live network changes.
- When adding a configuration feature, add both positive and negative tests
  (valid configuration compiles; invalid values are rejected with a clear
  message).

## Security and secrets

- Do not commit credentials, tokens, private keys, unrelated personal data, or
  generated binaries. `dist/` is ignored by git, and built executables are
  published through GitHub Releases, not committed.
- Redact secrets from issue reports, logs, and test fixtures.

## License

By contributing, you agree that your contributions are licensed under the MIT
License, the same license as the project. See [LICENSE](../../LICENSE) and
[Licenses](licenses.md).
