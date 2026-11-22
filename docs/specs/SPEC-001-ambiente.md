# SPEC-001 — Configuração de ambiente

**Escopo:** `pkg/env/service.go`
**Verificação geral:** `[I]` — não há testes automatizados neste pacote.

## 1. Contexto

O pacote centraliza os nomes das variáveis de ambiente usadas pela telemetria e fornece getters com valor padrão. Ele não carrega arquivos: o consumidor é responsável por popular o ambiente do processo.

## 2. Requisitos EARS

### REQ-AMB-001 — Nomes canônicos das variáveis

**Requisito:** O sistema SHALL expor constantes com os nomes `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`, `OTEL_SERVICE_VERSION` e `ENV`, respectivamente em `OTEL_EXPORTER_ENDPOINT`, `OTEL_SERVICE_NAME`, `OTEL_SERVICE_VERSION` e `ENV`.

**Origem:** `pkg/env/service.go` — bloco `const`.

**Racional:** Evita que cada pacote repita strings de variáveis e permite renaming centralizado.

**Critérios de aceite:**
- [ ] DADO o pacote `env` importado, QUANDO `env.OTEL_EXPORTER_ENDPOINT` for lido, ENTÃO o valor SHALL ser `OTEL_EXPORTER_OTLP_ENDPOINT`.
- [ ] DADO o pacote `env` importado, QUANDO `env.ENV` for lido, ENTÃO o valor SHALL ser `ENV`.

**Verificação:** `[I]` — inspecionar `pkg/env/service.go:8-13`.

### REQ-AMB-002 — `GetString` com valor presente

**Requisito:** WHEN `GetString` é chamado para uma variável com valor não vazio, o sistema SHALL retornar esse valor.

**Origem:** `pkg/env/service.go` — `GetString`.

**Racional:** Comportamento básico de leitura.

**Critérios de aceite:**
- [ ] DADO `OTEL_SERVICE_NAME=payments`, QUANDO `GetString(OTEL_SERVICE_NAME, "default")` for chamado, ENTÃO o resultado SHALL ser `payments`.

**Verificação:** `[P]` — teste com `t.Setenv`.

### REQ-AMB-003 — `GetString` com valor ausente

**Requisito:** WHEN `GetString` é chamado para uma variável ausente ou vazia, o sistema SHALL retornar o valor padrão informado.

**Origem:** `pkg/env/service.go` — `GetString` (`if e := os.Getenv(env); e != ""`).

**Racional:** String vazia é tratada como ausente, não como valor válido.

**Critérios de aceite:**
- [ ] DADO a variável não definida, QUANDO `GetString(name, "fallback")` for chamado, ENTÃO o resultado SHALL ser `fallback`.
- [ ] DADO a variável definida como string vazia, QUANDO `GetString(name, "fallback")` for chamado, ENTÃO o resultado SHALL ser `fallback`.

**Verificação:** `[P]` — teste com `t.Setenv(name, "")`.

### REQ-AMB-004 — `GetInt` com valor válido

**Requisito:** WHEN `GetInt` é chamado para uma variável contendo inteiro válido, o sistema SHALL retornar o valor convertido.

**Origem:** `pkg/env/service.go` — `GetInt`.

**Critérios de aceite:**
- [ ] DADO a variável com valor `"42"`, QUANDO `GetInt(name, 7)` for chamado, ENTÃO o resultado SHALL ser `42`.

**Verificação:** `[P]`.

### REQ-AMB-005 — `GetInt` com valor inválido

**Requisito:** IF o valor da variável não é conversível para inteiro, THEN o sistema SHALL retornar o valor padrão informado.

**Origem:** `pkg/env/service.go` — `GetInt` (`if err != nil`).

**Racional:** Falha de parse é silenciosa por design.

**Critérios de aceite:**
- [ ] DADO a variável com valor `"abc"`, QUANDO `GetInt(name, 7)` for chamado, ENTÃO o resultado SHALL ser `7`.
- [ ] DADO a variável ausente, QUANDO `GetInt(name, 7)` for chamado, ENTÃO o resultado SHALL ser `7`.

**Verificação:** `[P]`.

### REQ-AMB-006 — Sem carregamento automático de `.env`

**Requisito:** O sistema SHALL NOT carregar arquivos `.env` automaticamente.

**Origem:** `go.mod` (ausência de dependência de dotenv) e `.gitignore` (`.env` ignorado).

**Racional:** Configuração é responsabilidade do processo consumidor.

**Critérios de aceite:**
- [ ] DADO um arquivo `.env` no diretório de trabalho, QUANDO qualquer pacote do SDK for importado, ENTÃO nenhuma variável dele SHALL ser lida.

**Verificação:** `[I]` — conferir dependências em `go.mod`.

## 3. Lacunas do domínio

- Nenhuma lacuna funcional. Cobertura automatizada ausente (vide `docs/README.md`).
