# SPEC-008 — Observabilidade e instrumentação HTTP

**Escopo:** `pkg/otel/**`
**Verificação geral:** `[I]` / `[P]` — sem testes automatizados neste domínio.

## 1. Contexto

Este domínio inicializa os providers globais de tracing e métrica, expõe helpers de span, instrumenta Echo (servidor) e cliente HTTP (saída) e fornece um middleware de log baseado em slog. Todas as configurações de endpoint e serviço vêm de variáveis de ambiente lidas no init.

## 2. Ciclo de vida

### REQ-OTL-001 — API de inicialização

**Requisito:** O sistema SHALL expor `Start(ctx context.Context)` sem retorno e `Shutdown(ctx context.Context) error`.

**Origem:** `pkg/otel/otel.go` — `Start`, `Shutdown`.

**Critérios de aceite:**
- [ ] DADO o pacote importado, QUANDO `Start` e `Shutdown` forem chamados, ENTÃO a compilação SHALL terminar sem erros.

**Verificação:** `[I]`.

### REQ-OTL-002 — Providers globais

**Requisito:** WHEN `Start` é chamado, o sistema SHALL inicializar o tracer provider via `tracer.InitTracer`, registrá-lo como provider global, inicializar o meter provider via `meter.InitMeter` e registrá-lo como provider global.

**Origem:** `pkg/otel/otel.go` — `Start`.

**Critérios de aceite:**
- [ ] DADO `Start(ctx)` executado, QUANDO `otel.GetTracerProvider()` for lido, ENTÃO o resultado SHALL ser o provider do SDK.

**Verificação:** `[I]`.

### REQ-OTL-003 — Métricas de runtime

**Requisito:** WHEN `Start` é chamado, o sistema SHALL iniciar instrumentação de runtime com o meter provider criado e intervalo mínimo de leitura de memória de 15 segundos; IF falhar, THEN SHALL registrar erro e SHALL NOT abortar.

**Origem:** `pkg/otel/otel.go` — chamada a `runtime.Start` com `runtime.WithMinimumReadMemStatsInterval(15*time.Second)`.

**Critérios de aceite:**
- [ ] DADO `Start` executado, QUANDO a instrumentação falhar, ENTÃO o log SHALL conter `Erro ao iniciar runtime metrics` e `Start` SHALL retornar normalmente.

**Verificação:** `[I]`.

### REQ-OTL-004 — Desligamento

**Requisito:** WHEN `Shutdown` é chamado, o sistema SHALL desligar o tracer provider e depois o meter provider, retornando o primeiro erro encontrado e registrando falhas em log.

**Origem:** `pkg/otel/otel.go` — `Shutdown`.

**Critérios de aceite:**
- [ ] DADO providers ativos, QUANDO `Shutdown` for chamado, ENTÃO ambos SHALL ser desligados e o resultado SHALL ser `nil`.
- [ ] DADO falha no shutdown do tracer, QUANDO `Shutdown` for chamado, ENTÃO o erro SHALL ser retornado e o meter SHALL NOT ser desligado.

**Verificação:** `[I]`. Comportamento de pânico registrado como lacuna.

### REQ-OTL-005 — Endpoint OTLP no init

**Requisito:** WHEN o pacote `otel` é importado, o sistema SHALL preencher `OtlpUrl` com `OTEL_EXPORTER_OTLP_ENDPOINT`, usando string vazia como padrão.

**Origem:** `pkg/otel/otel.go` — `init`.

**Critérios de aceite:**
- [ ] DADO `OTEL_EXPORTER_OTLP_ENDPOINT=localhost:4317` antes da importação, QUANDO `OtlpUrl` for lido, ENTÃO o valor SHALL ser `localhost:4317`.

**Verificação:** `[I]`.

## 3. Tracing

### REQ-OTL-006 — Provider de traces

**Requisito:** WHEN `InitTracer` é chamado, o sistema SHALL criar exportador OTLP/gRPC inseguro para o endpoint informado com timeout de 2 segundos, provider com `AlwaysSample` e processamento em lote, registrar esse provider globalmente e instalar propagador composto `TraceContext` + `Baggage`.

**Origem:** `pkg/otel/tracer/tracer.go` — `InitTracer`.

**Critérios de aceite:**
- [ ] DADO um endpoint válido, QUANDO `InitTracer` for chamado, ENTÃO `otel.GetTextMapPropagator()` SHALL ser um `propagation.CompositeTextMapPropagator`.

**Verificação:** `[I]`.

### REQ-OTL-007 — Nome obrigatório do span

**Requisito:** O sistema SHALL exigir `spanName` não vazio em `NewSpanFromContext`; IF estiver vazio, THEN SHALL entrar em pânico com `spanName is required`.

**Origem:** `pkg/otel/tracer/span.go` — `NewSpanFromContext`.

**Critérios de aceite:**
- [ ] DADO `spanName = ""`, QUANDO `NewSpanFromContext` for chamado, ENTÃO o sistema SHALL entrar em pânico com a mensagem exata.

**Verificação:** `[P]`.

### REQ-OTL-008 — Correlação no span

**Requisito:** WHEN o contexto da requisição contém `OrgID` e `Cid` não vazios, o sistema SHALL inserir `cid` e `org_id` no mapa de atributos recebido e nos atributos do span iniciado.

**Origem:** `pkg/otel/tracer/span.go` — `NewSpanFromContext` (escrita em `attributes[Cid]` e `attributes[OrgID]`).

**Critérios de aceite:**
- [ ] DADO um contexto com `Cid=abc` e `OrgID=org1`, QUANDO `NewSpanFromContext` for chamado com mapa vazio, ENTÃO o mapa SHALL conter `cid=abc` e `org_id=org1`.
- [ ] DADO um contexto sem esses valores, QUANDO `NewSpanFromContext` for chamado, ENTÃO o mapa SHALL permanecer inalterado.

**Verificação:** `[P]`. Mutação do input registrada como lacuna.

### REQ-OTL-009 — API do span

**Requisito:** O sistema SHALL expor em `TraceSpan` os métodos `AddAttributes(map[string]any)`, `AddEvent(string, map[string]any)`, `SetError(error)`, `SpanID()`, `TraceID()` e `End()`, além de devolver o contexto filho em `NewSpanFromContext`.

**Origem:** `pkg/otel/tracer/span.go`.

**Critérios de aceite:**
- [ ] DADO um span ativo, QUANDO `AddEvent` for chamado, ENTÃO o evento SHALL ser registrado com atributos convertidos.
- [ ] DADO um span ativo, QUANDO `SpanID()` e `TraceID()` forem chamados, ENTÃO os IDs SHALL ser strings não vazias.

**Verificação:** `[I]`.

### REQ-OTL-010 — Status do span

**Requisito:** WHEN `SetError` é chamado, o sistema SHALL gravar o erro, definir status `Error` com a mensagem do erro e marcar `hasErr`; WHEN `End` é chamado sem erro, o sistema SHALL definir status `Ok` com a descrição `span finished without errors`.

**Origem:** `pkg/otel/tracer/span.go` — `SetError`, `End`.

**Critérios de aceite:**
- [ ] DADO um erro, QUANDO `SetError` for chamado e depois `End`, ENTÃO o status final SHALL ser `Error`.
- [ ] DADO nenhum erro, QUANDO `End` for chamado, ENTÃO o status final SHALL ser `Ok`.

**Verificação:** `[I]`.

### REQ-OTL-011 — Conversão de atributos

**Requisito:** WHEN atributos são convertidos, o sistema SHALL mapear `string`, `int`, `int64` e `bool` para atributos OTel nativos e SHALL serializar outros tipos como JSON em string; IF a serialização falha, THEN SHALL ignorar o atributo.

**Origem:** `pkg/otel/tracer/span.go` — `buildKeyValue`.

**Critérios de aceite:**
- [ ] DADO `map[string]any{"n": 3, "ok": true}`, QUANDO `buildKeyValue` for chamado, ENTÃO SHALL haver atributos `n` (int) e `ok` (bool).
- [ ] DADO um valor não serializável, QUANDO `buildKeyValue` for chamado, ENTÃO ele SHALL ser omitido.

**Verificação:** `[I]`.

### REQ-OTL-012 — Middleware de extração

**Requisito:** WHEN `tracer.Interceptor` processa uma requisição, o sistema SHALL extrair o contexto de propagação dos headers, popular o contexto de requisição interna via `request.NewContext` e substituir o request do Echo antes de chamar o próximo handler.

**Origem:** `pkg/otel/tracer/interceptor.go` — `Interceptor`.

**Critérios de aceite:**
- [ ] DADO um header `traceparent` válido, QUANDO o middleware executar, ENTÃO o span criado posteriormente SHALL ser filho do trace recebido.
- [ ] DADO headers `x-cid` e `x-tenant`, QUANDO o middleware executar, ENTÃO `request.GetRequestContext` no handler SHALL conter `Cid` e `OrgID`.

**Verificação:** `[P]`.

## 4. Métricas

### REQ-OTL-013 — Resource do meter

**Requisito:** WHEN `InitMeter` é chamado, o sistema SHALL construir resource com detecção por ambiente, SDK, host, OS, processo e container, e SHALL aplicar explicitamente `service.name`, `service.version` e `deployment.environment` vindos de `OTEL_SERVICE_NAME`, `OTEL_SERVICE_VERSION` e `ENV`, com padrões `unknown-service`, `0.0.0` e `dev`.

**Origem:** `pkg/otel/meter/meter.go` — `InitMeter`.

**Critérios de aceite:**
- [ ] DADO nenhuma variável definida, QUANDO `InitMeter` for chamado, ENTÃO o resource SHALL conter `unknown-service`, `0.0.0` e `dev`.

**Verificação:** `[I]`.

### REQ-OTL-014 — Exportação periódica

**Requisito:** WHEN `InitMeter` é chamado, o sistema SHALL configurar `PeriodicReader` com intervalo de 15 segundos e timeout de 5 segundos sobre exportador OTLP/gRPC inseguro.

**Origem:** `pkg/otel/meter/meter.go` — `metric.NewPeriodicReader`.

**Critérios de aceite:**
- [ ] DADO `InitMeter` executado, QUANDO o reader for inspecionado, ENTÃO o intervalo SHALL ser 15s e o timeout 5s.

**Verificação:** `[I]`.

### REQ-OTL-015 — Contadores HTTP do servidor

**Requisito:** WHEN o middleware de Echo de métricas é aplicado, o sistema SHALL criar os contadores `http.server.requests.total` e `http.server.responses.total` com atributos `http.request.method` e `url.path`.

**Origem:** `pkg/otel/echo/interceptor.go` — `InterceptorWithConfig`.

**Critérios de aceite:**
- [ ] DADO o middleware registrado, QUANDO uma requisição ocorrer, ENTÃO os dois contadores SHALL existir no meter provider global.

**Verificação:** `[I]`.

### REQ-OTL-016 — Caminhos ignorados nas métricas

**Requisito:** WHERE o caminho da requisição está em `SkipPaths` (padrão `/health/live` e `/health/ready`), o sistema SHALL NOT contabilizar métricas e SHALL chamar o próximo handler normalmente.

**Origem:** `pkg/otel/echo/interceptor.go` — `shouldSkipPath`, `defaultConfig`.

**Critérios de aceite:**
- [ ] DADO `GET /health/live`, QUANDO o middleware executar, ENTÃO nenhum contador SHALL ser incrementado e o handler SHALL ser chamado.

**Verificação:** `[P]`.

### REQ-OTL-017 — Controle de contagem de requisições

**Requisito:** WHERE `CountRequests = false`, o sistema SHALL NOT incrementar `http.server.requests.total`.

**Origem:** `pkg/otel/echo/interceptor.go` — `if config.CountRequests`.

**Critérios de aceite:**
- [ ] DADO `CountRequests = false`, QUANDO uma requisição ocorrer, ENTÃO o contador de requisições SHALL permanecer inalterado.

**Verificação:** `[P]`.

### REQ-OTL-018 — Contagem da resposta

**Requisito:** WHEN uma requisição não ignorada termina, o sistema SHALL incrementar `http.server.responses.total` com o atributo `http.response.status_code`.

**Origem:** `pkg/otel/echo/interceptor.go` — bloco final do middleware.

**Critérios de aceite:**
- [ ] DADO uma resposta `201`, QUANDO a requisição terminar, ENTÃO o contador SHALL ser incrementado com `http.response.status_code = 201`.

**Verificação:** `[P]`. Uso de `CountResponses` diverge desta spec — ver lacunas.

## 5. Propagação em cliente HTTP

### REQ-OTL-019 — Cliente padrão

**Requisito:** WHEN `httpclient.Client()` é chamado, o sistema SHALL retornar `*http.Client` cujo `Transport` é `*Transport` com `Base = http.DefaultTransport`.

**Origem:** `pkg/otel/httpclient/http.go` — `Client`.

**Critérios de aceite:**
- [ ] DADO `Client()` chamado, QUANDO `Transport` for inspecionado, ENTÃO `Base` SHALL ser `http.DefaultTransport`.

**Verificação:** `[I]`.

### REQ-OTL-020 — Injeção do trace context

**Requisito:** WHEN `Transport.RoundTrip` é chamado, o sistema SHALL injetar o propagador global nos headers da requisição antes de delegar ao transporte base; IF `Base` é nil, THEN SHALL usar `http.DefaultTransport`.

**Origem:** `pkg/otel/httpclient/transport.go` — `RoundTrip`.

**Critérios de aceite:**
- [ ] DADO um contexto com span ativo, QUANDO `RoundTrip` for chamado, ENTÃO o header `traceparent` SHALL ser adicionado.
- [ ] DADO `Transport{}` sem Base, QUANDO `RoundTrip` for chamado, ENTÃO a requisição SHALL ser delegada a `http.DefaultTransport`.

**Verificação:** `[P]`.

## 6. Lacunas do domínio

- `otel.Shutdown` faz type assertion não protegida para `*trace.TracerProvider` e `*metric.MeterProvider`; providers substituídos causam pânico em vez de erro.
- `InitTracer` e `InitMeter` fazem `panic` em falha de criação do exportador, e `InitMeter` não trata erro de `otlpmetricgrpc.New` antes de usar `metricExporter`.
- Em `pkg/otel/echo`, `CountResponses = false` ainda incrementa o contador de respostas ao final da requisição, e `true` faz dois incrementos (um condicional e um final).
- `meterName` é calculado no init; alterar `OTEL_SERVICE_NAME` depois da importação não muda o nome do meter.
- `otel.Start` não inicializa o logger OTel — ver SPEC-009.
