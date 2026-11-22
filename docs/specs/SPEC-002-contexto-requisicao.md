# SPEC-002 — Contexto de requisição

**Escopo:** `internal/request/service.go`
**Verificação geral:** `[I]` / `[P]` — pacote privado, sem testes automatizados.

## 1. Contexto

Este pacote guarda os metadados de uma requisição HTTP (organização, correlação, chamador e headers customizados) no `context.Context`. É privado ao módulo e consumido pelo middleware de tracing para enriquecer spans.

## 2. Requisitos EARS

### REQ-RQT-001 — Vocabulário fixo de headers

**Requisito:** O sistema SHALL expor `HeaderXCid = "x-cid"`, `HeaderXTenant = "x-tenant"`, `HeaderXCaller = "x-caller"`, `ContextName = "requestContext"` e `CustomHeaders = []string{"x-version"}`.

**Origem:** `internal/request/service.go` — blocos `const` e `var`.

**Racional:** Nomes usados tanto na extração quanto na criação de spans; mudanças são quebra de contrato entre pacotes.

**Critérios de aceite:**
- [ ] DADO o pacote importado, QUANDO `HeaderXTenant` for lido, ENTÃO o valor SHALL ser `x-tenant`.

**Verificação:** `[I]`.

### REQ-RQT-002 — Estrutura do contexto

**Requisito:** O sistema SHALL definir `Context` com os campos `OrgID`, `Cid`, `Caller` (string) e `CustomHeaders` (`map[string]any`).

**Origem:** `internal/request/service.go` — `type Context struct`.

**Critérios de aceite:**
- [ ] DADO um `Context{}` zero, QUANDO todos os campos forem lidos, ENTÃO todos SHALL estar com valores zero (`""` e `nil`).

**Verificação:** `[I]`.

### REQ-RQT-003 — Criação a partir de headers HTTP

**Requisito:** WHEN `NewContext` é chamado com um `http.Header`, o sistema SHALL armazenar um `Context` com `OrgID` vindo de `x-tenant`, `Cid` de `x-cid` e `Caller` de `x-caller`.

**Origem:** `internal/request/service.go` — `NewContext`.

**Racional:** Mapeamento direto entre headers e atributos de tracing.

**Critérios de aceite:**
- [ ] DADO headers `x-tenant: org1`, `x-cid: abc`, `x-caller: api`, QUANDO `NewContext` for chamado, ENTÃO `GetRequestContext` SHALL retornar `OrgID=org1`, `Cid=abc`, `Caller=api`.

**Verificação:** `[P]` — teste com `http.Header` e `context.Background()`.

### REQ-RQT-004 — Headers customizados

**Requisito:** WHEN `NewContext` recebe um mapa de headers customizados, o sistema SHALL armazená-lo em `CustomHeaders`; WHEN o mapa é `nil`, o sistema SHALL armazenar `nil`.

**Origem:** `internal/request/service.go` — `NewContext` (parâmetro `customHeaders` copiado diretamente).

**Racional:** O middleware de tracing hoje passa `nil`; o campo existe para extensão futura.

**Critérios de aceite:**
- [ ] DADO `customHeaders = map[string]any{"x-version": "2"}`, QUANDO `NewContext` for chamado, ENTÃO `Context.CustomHeaders` SHALL conter `x-version: 2`.

**Verificação:** `[P]`.

### REQ-RQT-005 — Recuperação do contexto

**Requisito:** WHEN `GetRequestContext` é chamado com um contexto populado por `NewContext`, o sistema SHALL retornar o `Context` armazenado.

**Origem:** `internal/request/service.go` — `GetRequestContext`.

**Critérios de aceite:**
- [ ] DADO `ctx = NewContext(...)`, QUANDO `GetRequestContext(ctx)` for chamado, ENTÃO o resultado SHALL ser igual ao `Context` original.

**Verificação:** `[P]`.

### REQ-RQT-006 — Contexto ausente ou tipo inesperado

**Requisito:** IF o contexto não contém valor sob `ContextName` ou o valor não é do tipo `Context`, THEN o sistema SHALL retornar `Context{}`.

**Origem:** `internal/request/service.go` — `GetRequestContext` (`if requestContext, ok := ...; ok`).

**Racional:** Evita pânico em handlers que ainda não passaram pelo middleware.

**Critérios de aceite:**
- [ ] DADO `context.Background()`, QUANDO `GetRequestContext` for chamado, ENTÃO o resultado SHALL ser `Context{}`.
- [ ] DADO um contexto com valor de outro tipo sob a mesma chave, QUANDO `GetRequestContext` for chamado, ENTÃO o resultado SHALL ser `Context{}`.

**Verificação:** `[P]`.

### REQ-RQT-007 — Fronteira de pacote

**Requisito:** O sistema SHALL manter este pacote sob `internal/`, impedindo importação direta por módulos consumidores.

**Origem:** caminho `internal/request/service.go`; regra do Go para diretórios `internal`.

**Critérios de aceite:**
- [ ] DADO um módulo externo, QUANDO tentar importar `github.com/clodoaldomarques/core-sdk/internal/request`, ENTÃO a compilação SHALL falhar.

**Verificação:** `[I]` — inspecionar o caminho do pacote.

## 3. Lacunas do domínio

- `CustomHeaders` é preenchido com `nil` pelo middleware de tracing (`pkg/otel/tracer/interceptor.go`), então `CustomHeaders` e a constante `CustomHeaders` ainda não têm efeito observável em produção.
- Chave de contexto é uma string (`"requestContext"`) em vez de tipo dedicado; colisão com outra dependência é possível.
