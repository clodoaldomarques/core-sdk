# AGENTS.md

Go library (`github.com/clodoaldomarques/core-sdk`), not an application. No `main`, no CI, no Makefile, no lint/format/typecheck config — `go test` is the only executable verification.

## Commands

- Setup: `go mod download` (Go 1.26.1 per `go.mod`; README says "1.26+").
- All tests: `go test ./...`; race: `go test -race ./...`.
- Focused: `go test ./pkg/expression/` or `go test ./pkg/expression/ -run TestCalculate`.
- No codegen, migrations, build artifacts, or generated files to refresh.

## Layout / boundaries

- `pkg/` is the public API consumed by other services; `internal/request` is private to this module (holds `x-cid`/`x-tenant`/`x-caller` header and context helpers) and is imported by `pkg/otel/tracer`.
- README documents the package tree and components. When adding a package, update its Architecture section too.
- `docs/` holds as-built EARS specs. On behavior changes, update the affected spec and `docs/matriz-rastreabilidade.md` in the same commit (format rules in `docs/convencoes-ears.md`).
- Only `pkg/expression` has tests (`expression_test.go`, table-driven, testify). Tests are offline — no AWS, DB, or external services needed.

## Gotchas that change how you edit

- Many packages have import-time side effects. `pkg/commons` `init()` sets `decimal.MarshalJSONWithoutQuotes = true` process-wide; `pkg/zap/logger` `init()` calls `zap.ReplaceGlobals`. Importing either changes global behavior for the whole binary.
- Env is read once at `init()` into exported globals (`otel.OtlpUrl`, `tracer.OtlService`, `otellogger.OtlService`) from `pkg/env` constants. Changing the process env after import has no effect. There is no dotenv loading — `.env` is gitignored and never read automatically.
- Two different `logger` packages export the same `Info/Warn/Error/Fatal` and `Fields` API: `pkg/zap/logger` works immediately; `pkg/otel/logger`'s `slogLogger` stays nil until `InitLogger` is called, so its logging funcs panic if used first. Check imports carefully.
- `otel.Start()` sets only tracer and meter providers; it does not initialize the OTel logger. `otel.Shutdown()` type-asserts global providers to SDK types and will panic if they were replaced.
- `sqs.NewConsumer` seeds DLQ URL / maxReceiveCount from config, then `ConsumerOption`s override them. Handler errors are not deleted or sent to DLQ immediately — retry relies on visibility timeout plus `ApproximateReceiveCount`. DLQ move is publish-then-delete (non-atomic; documented trade-off in README). `Consumer.svc` is a concrete `*sqs.Client`, so it is not mockable without a refactor.
- Code comments and most log/error messages are in Portuguese; README and tests are in English. Match the surrounding file's language.
- `go.work` / `go.work.sum` are gitignored — do not add workspace files.
