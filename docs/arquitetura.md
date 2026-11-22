# Arquitetura (as-built)

## Contexto

Core SDK é uma **biblioteca Go**, não um serviço: não há `main`, servidor, fila ou banco próprio. O "sistema" especificado é o processo consumidor que importa `github.com/clodoaldomarques/core-sdk`. Por isso, efeitos globais (providers OpenTelemetry, logger Zap, variáveis `decimal`) são comportamento observável e precisam constar nas specs.

Módulo: `github.com/clodoaldomarques/core-sdk`. Go 1.26.1 conforme `go.mod`. Não há CI, Makefile, codegen, migrações nem config de lint no repositório; a única verificação executável é `go test ./...`.

## Fronteiras

| Caminho | Regra |
|---|---|
| `pkg/` | API pública suportada. É o que serviços consumidores devem importar. |
| `internal/request` | Detalhe privado do módulo. Não pode ser importado por consumidores; é usado por `pkg/otel/tracer`. |

## Mapa de pacotes

| Pacote | Responsabilidade | Símbolos de entrada |
|---|---|---|
| `pkg/env` | Nomes e leitura de variáveis de ambiente | `GetString`, `GetInt`, constantes |
| `pkg/commons` | Tipos reutilizáveis de persistência | `DecimalMap` |
| `pkg/aws` | Config AWS compartilhada | `Config`, `NewCustomConfig`, `NewCustomCredentials`, `ParseAWSString` |
| `pkg/aws/sns` | Publicação de eventos | `Config`, `Event`, `Publisher` |
| `pkg/aws/sqs` | Produtor e consumidor de filas | `Config`, `Message`, `MessageHandler`, `Publisher`, `Consumer` |
| `pkg/expression` | Avaliação decimal de expressões | `Calculate`, `Env`, erros tipados |
| `pkg/otel` | Ciclo de vida da telemetria | `Start`, `Shutdown`, `OtlpUrl` |
| `pkg/otel/tracer` | Spans, provider e middleware | `InitTracer`, `TraceSpan`, `NewSpanFromContext`, `Interceptor` |
| `pkg/otel/meter` | Provider de métricas | `InitMeter` |
| `pkg/otel/echo` | Métricas HTTP de servidor | `Interceptor`, `InterceptorWithConfig` |
| `pkg/otel/httpclient` | Propagação de trace em saída | `Client`, `Transport` |
| `pkg/otel/logger` | Ponte slog → OTel e middleware de log | `InitLogger`, `Interceptor`, `InterceptorWithConfig` |
| `pkg/zap/logger` | Logger Zap global e middleware de log | `NewZapLogger`, `Info/Warn/Error/Fatal`, `Interceptor` |
| `internal/request` | Contexto de requisição HTTP | `NewContext`, `GetRequestContext`, constantes de header |

## Dependências internas relevantes

- `pkg/otel` → `pkg/env`, `pkg/otel/tracer`, `pkg/otel/meter`, `pkg/zap/logger`.
- `pkg/otel/tracer` → `internal/request`, `pkg/env`.
- `pkg/aws/sns` e `pkg/aws/sqs` → `pkg/aws`, `pkg/zap/logger`.
- `pkg/expression` e `pkg/commons` → `shopspring/decimal`.
- Não existe dependência de `pkg/*` para `internal/*` além de `pkg/otel/tracer`.

## Inicialização e estado global

| Pacote | Efeito no `init()` | Impacto no consumidor |
|---|---|---|
| `pkg/commons` | `decimal.MarshalJSONWithoutQuotes = true` | Muda o JSON de todo `decimal.Decimal` no processo. |
| `pkg/zap/logger` | `zap.ReplaceGlobals` com `AddCallerSkip(1)` | Todo `zap.L()` passa a usar o logger do SDK. |
| `pkg/env` (via consumidores) | `otel.OtlpUrl`, `tracer.OtlService`, `otel/logger.OtlService`, `otel/echo.meterName` leem env | Variáveis precisam estar definidas **antes** da importação. |
| `pkg/otel/echo` | `meterName` calculado no init | `OTEL_SERVICE_NAME` alterado depois não afeta o nome do meter. |

Não há carregamento de `.env`: `go.mod` não inclui godotenv e `.env` está no `.gitignore`. `go.work` também é ignorado — o repositório não usa workspace Go.

## Variáveis de ambiente

| Nome | Constante em `pkg/env` | Consumida por |
|---|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | `OTEL_EXPORTER_ENDPOINT` | `pkg/otel` (para tracer e meter) |
| `OTEL_SERVICE_NAME` | `OTEL_SERVICE_NAME` | `pkg/otel/tracer`, `pkg/otel/logger`, `pkg/otel/meter`, `pkg/otel/echo` |
| `OTEL_SERVICE_VERSION` | `OTEL_SERVICE_VERSION` | `pkg/otel/meter` |
| `ENV` | `ENV` | `pkg/otel/meter` (`deployment.environment`, default `dev`) |

## Fluxos principais

### 1. Requisição HTTP instrumentada

```text
Echo -> otel/tracer.Interceptor (extrai traceparent, popula internal/request)
     -> otel/echo.Interceptor (contadores) e/ou logger.Interceptor (logs)
     -> handler da aplicação
     -> NewSpanFromContext -> TraceSpan.AddAttributes/SetError/End
```

### 2. Publicação SNS

```text
Config(TopicARN) -> NewSNSClient -> Publisher.Emit(Event.ToMessage) -> SNS.Publish
```

### 3. Consumo SQS

```text
NewConsumer(Config, MessageHandler, opts...)
  -> Start() lança N workers
  -> ReceiveMessage (long polling, atributos "All")
  -> ApproximateReceiveCount >= limite e DLQ configurada? -> SendMessage(DLQ) -> DeleteMessage
  -> senão handler -> sucesso: DeleteMessage | erro: apenas logar (visibilidade devolve a mensagem)
```

### 4. Avaliação de expressão

```text
Calculate(expr, amounts, fees) -> expr.Compile (Env + operadores decimais) -> expr.Run -> decimal.Decimal
```

### 5. Ciclo de vida OTel

```text
Start(ctx) -> InitTracer -> SetTracerProvider -> InitMeter -> SetMeterProvider -> runtime.Start(15s)
Shutdown(ctx) -> TracerProvider.Shutdown -> MeterProvider.Shutdown
```

## Restrições para quem altera o código

- `Start`/`Shutdown` e `InitLogger` lidam com providers globais: mudanças de ordem ou tipo podem quebrar consumidores.
- Adicionar um `init()` com efeito global é uma mudança de comportamento público — documente na spec afetada.
- `internal/request` não pode ser promovido a `pkg/` sem quebrar a fronteira descrita aqui.
- `go test ./...` é a única verificação automática; mudanças fora de `pkg/expression` precisam de critérios `[P]` ou `[I]` explícitos.
