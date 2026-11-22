# SPEC-009 — Logging e middlewares de log

**Escopo:** `pkg/zap/logger/**`, `pkg/otel/logger/**`
**Verificação geral:** `[I]` / `[P]` — sem testes automatizados neste domínio.

## 1. Contexto

Existem dois stacks que expõem a mesma API (`Info`, `Warn`, `Error`, `Fatal`, `Fields`), mas com comportamentos diferentes. `pkg/zap/logger` instala um logger global no init; `pkg/otel/logger` depende de inicialização explícita via `InitLogger`. Ambos oferecem middleware para Echo.

## 2. Stack Zap

### REQ-LOG-001 — Logger global

**Requisito:** WHEN o pacote `pkg/zap/logger` é importado, o sistema SHALL construir logger Zap com `zap.AddCallerSkip(1)` e substituir o logger global via `zap.ReplaceGlobals`.

**Origem:** `pkg/zap/logger/logger.go` — `init`.

**Racional:** Todo `zap.L()` do processo passa a usar a configuração do SDK, inclusive em pacotes que não importam diretamente este módulo.

**Critérios de aceite:**
- [ ] DADO o pacote importado, QUANDO `zap.L()` for obtido, ENTÃO ele SHALL ser o logger instalado pelo SDK.

**Verificação:** `[I]`.

### REQ-LOG-002 — Formato de saída

**Requisito:** O sistema SHALL configurar logs Zap em JSON para `stderr`, com nível atômico, sampling (100 inicial, 100 thereafter) e chaves `Message`, `Level`, `Timestamp`, `Logger`, `Caller` e `Stacktrace`, usando `RFC3339Nano` para tempo.

**Origem:** `pkg/zap/logger/logger.go` — `loggerConfig`, `loggerEncoder`.

**Critérios de aceite:**
- [ ] DADO `logger.Info(ctx, "oi", Fields{})`, QUANDO o log for emitido, ENTÃO o JSON SHALL conter as chaves `Message`, `Level`, `Timestamp` e `Caller`.

**Verificação:** `[P]`.

### REQ-LOG-003 — Funções de log

**Requisito:** O sistema SHALL implementar `Info`, `Warn`, `Error` via `zap.L()`, e `Fatal` via `zap.L().Fatal`, que encerra o processo.

**Origem:** `pkg/zap/logger/logger.go` — funções de log.

**Critérios de aceite:**
- [ ] DADO `Fatal` chamado, QUANDO o log for gravado, ENTÃO o processo SHALL terminar com código não zero.

**Verificação:** `[I]` — `os.Exit` não é seguro em testes.

### REQ-LOG-004 — Agrupamento de campos

**Requisito:** WHEN `Fields` é passado a qualquer função de log, o sistema SHALL agrupá-lo em um único campo Zap `Attributes`.

**Origem:** `pkg/zap/logger/logger.go` — `buildFields`.

**Critérios de aceite:**
- [ ] DADO `Fields{"step": 1}`, QUANDO `Info` for chamado, ENTÃO o JSON SHALL conter `Attributes.step = 1`.

**Verificação:** `[P]`.

### REQ-LOG-005 — Configuração padrão do middleware Zap

**Requisito:** O sistema SHALL usar como padrão do middleware `MaxBodySize = 10240`, `LogRequestBody = true`, `LogResponseBody = false`, `LogHeaders = false`, `RedactFields = ["password", "token", "credit_card"]` e `SkipPaths = ["/health/live", "/health/ready"]`.

**Origem:** `pkg/zap/logger/interceptor.go` — `defaultConfig`.

**Critérios de aceite:**
- [ ] DADO `Interceptor()` aplicado, QUANDO sua config for inspecionada, ENTÃO os valores SHALL ser os listados.

**Verificação:** `[I]`.

### REQ-LOG-006 — Captura e restauração do corpo

**Requisito:** WHEN o middleware processa POST, PUT ou PATCH com `LogRequestBody = true`, o sistema SHALL ler no máximo `MaxBodySize` bytes e SHALL restaurar `req.Body` com um `io.NopCloser` sobre os bytes lidos.

**Origem:** `pkg/zap/logger/interceptor.go` — leitura e restauração do body.

**Critérios de aceite:**
- [ ] DADO um corpo de 20KB e limite de 10KB, QUANDO o middleware executar, ENTÃO o log SHALL conter no máximo 10KB e o handler SHALL receber um corpo legível.

**Verificação:** `[P]`.

### REQ-LOG-007 — Caminhos ignorados pelo middleware Zap

**Requisito:** WHERE o caminho está em `SkipPaths`, o sistema SHALL NOT registrar logs e SHALL chamar o próximo handler.

**Origem:** `pkg/zap/logger/interceptor.go` — `shouldSkipPath`.

**Critérios de aceite:**
- [ ] DADO `GET /health/ready`, QUANDO o middleware executar, ENTÃO nenhum log de request SHALL ser emitido e o handler SHALL ser chamado.

**Verificação:** `[P]`.

### REQ-LOG-008 — Resultado da requisição

**Requisito:** WHEN o handler retorna erro, o sistema SHALL registrar `request failed` com nível Error; WHEN o status é >= 400 sem erro, SHALL registrar `request completed with client error` com nível Warn; caso contrário, SHALL registrar `request completed successfully`.

**Origem:** `pkg/zap/logger/interceptor.go` — bloco final.

**Critérios de aceite:**
- [ ] DADO status `404`, QUANDO a requisição terminar, ENTÃO o log SHALL ter nível `Warn`.

**Verificação:** `[P]`.

## 3. Stack OTel/slog

### REQ-LOG-009 — Nome do serviço no init

**Requisito:** WHEN o pacote `pkg/otel/logger` é importado, o sistema SHALL preencher `OtlService` com `OTEL_SERVICE_NAME`, usando string vazia como padrão.

**Origem:** `pkg/otel/logger/logger.go` — `init`.

**Critérios de aceite:**
- [ ] DADO `OTEL_SERVICE_NAME=payments` antes da importação, QUANDO `OtlService` for lido, ENTÃO o valor SHALL ser `payments`.

**Verificação:** `[I]`.

### REQ-LOG-010 — Inicialização do logger OTel

**Requisito:** WHEN `InitLogger` é chamado, o sistema SHALL criar exportador OTLP/gRPC inseguro para o endpoint informado, processador em lote e provider, instalar o logger slog global exatamente uma vez via `sync.Once` com nome `<OtlService>/logs`, e retornar o provider e um `logr.Logger`.

**Origem:** `pkg/otel/logger/logger.go` — `InitLogger`.

**Critérios de aceite:**
- [ ] DADO duas chamadas a `InitLogger`, QUANDO a segunda executar, ENTÃO `slog.SetDefault` SHALL ter sido chamado apenas uma vez.
- [ ] DADO `OtlService = "payments"`, QUANDO `InitLogger` for chamado, ENTÃO o logger SHALL ser criado com nome `payments/logs`.

**Verificação:** `[I]`.

### REQ-LOG-011 — Funções de log via slog

**Requisito:** O sistema SHALL implementar `Info`, `Warn`, `Error` e `Fatal` em `pkg/otel/logger` chamando respectivamente `InfoContext`, `WarnContext`, `ErrorContext` e `ErrorContext` do `slogLogger`, convertendo `Fields` em atributos.

**Origem:** `pkg/otel/logger/logger.go` — funções de log, `toAttrs`.

**Critérios de aceite:**
- [ ] DADO `InitLogger` executado, QUANDO `Info(ctx, "oi", Fields{"step": 1})` for chamado, ENTÃO o log SHALL conter o atributo `step=1`.

**Verificação:** `[I]`.

### REQ-LOG-012 — Fatal não terminal

**Requisito:** WHEN `Fatal` de `pkg/otel/logger` é chamado, o sistema SHALL registrar o erro e SHALL NOT encerrar o processo.

**Origem:** `pkg/otel/logger/logger.go` — `Fatal` (comentário indicando que slog não tem Fatal nativo).

**Critérios de aceite:**
- [ ] DADO `Fatal` chamado, QUANDO o log for emitido, ENTÃO o processo SHALL continuar em execução.

**Verificação:** `[I]`. Divergência com `zap/logger.Fatal` registrada como lacuna.

### REQ-LOG-013 — Middleware de log OTel

**Requisito:** O sistema SHALL fornecer `Interceptor` e `InterceptorWithConfig` com `MaxBodySize = 10KB` por padrão, `LogRequestBody = true`, `LogResponseBody = false`, `LogHeaders = false`, e SHALL registrar duração, status e erro da requisição sem pular caminhos de health.

**Origem:** `pkg/otel/logger/interceptor.go` — `defaultConfig`, `InterceptorWithConfig`.

**Critérios de aceite:**
- [ ] DADO `GET /health/live`, QUANDO o middleware executar, ENTÃO logs de request SHALL ser emitidos.
- [ ] DADO `LogHeaders = true` e header `Authorization`, QUANDO o log for emitido, ENTÃO o valor SHALL ser `REDACTED`.

**Verificação:** `[P]`.

## 4. Lacunas do domínio

- `pkg/otel/logger` não pode ser usado antes de `InitLogger`: `slogLogger` permanece nil e `Info/Warn/Error/Fatal` desreferenciam nil. `otel.Start` não chama `InitLogger`.
- `Fatal` dos dois stacks tem semântica diferente (encerra vs. apenas loga). Código que troca o import pode mudar o comportamento do processo.
- `redactSensitive` é stub nos dois middlewares: retorna o corpo inalterado. `RedactFields` não redige nada em request/response body.
- O middleware OTel não tem `SkipPaths`, ao contrário do middleware Zap; health checks geram log.
- `filterHeaders` considera apenas a chave `Authorization` com capitalização exata; `authorization` em minúsculas não é mascarado.
- `InitLogger` faz `panic` se a criação do exportador falhar.
