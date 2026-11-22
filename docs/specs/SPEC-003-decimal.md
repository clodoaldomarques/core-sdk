# SPEC-003 — Utilitários decimal

**Escopo:** `pkg/commons/service.go`
**Verificação geral:** `[I]` / `[P]`.

## 1. Contexto

`DecimalMap` é um `map[string]decimal.Decimal` persistível como JSON em colunas SQL. O pacote também altera globalmente a serialização de decimais do `shopspring/decimal` ao ser importado.

## 2. Requisitos EARS

### REQ-DEC-001 — Serialização para SQL

**Requisito:** O sistema SHALL implementar `driver.Valuer` em `DecimalMap`, retornando o JSON do mapa como `driver.Value`.

**Origem:** `pkg/commons/service.go` — `func (d DecimalMap) Value()`.

**Critérios de aceite:**
- [ ] DADO `DecimalMap{"a": decimal.NewFromInt(10)}`, QUANDO `Value()` for chamado, ENTÃO o resultado SHALL ser `[]byte` contendo JSON com o campo `a`.

**Verificação:** `[P]`.

### REQ-DEC-002 — Desserialização de SQL

**Requisito:** WHEN `Scan` recebe `[]byte` ou `string`, o sistema SHALL desserializar o JSON para o mapa receptor.

**Origem:** `pkg/commons/service.go` — `Scan` (`case []byte` e `case string`).

**Critérios de aceite:**
- [ ] DADO `src = []byte(\`{"a":"10"}\`)`, QUANDO `Scan(src)` for chamado, ENTÃO o mapa SHALL conter `a = 10`.
- [ ] DADO `src = "{\"a\":\"10\"}"`, QUANDO `Scan(src)` for chamado, ENTÃO o mapa SHALL conter `a = 10`.

**Verificação:** `[P]`.

### REQ-DEC-003 — Tipo de origem não suportado

**Requisito:** IF `Scan` recebe um tipo diferente de `[]byte` ou `string`, THEN o sistema SHALL retornar erro com o texto `unsupported type: %T`.

**Origem:** `pkg/commons/service.go` — `Scan` (`default`).

**Critérios de aceite:**
- [ ] DADO `src = 42`, QUANDO `Scan(src)` for chamado, ENTÃO o erro SHALL conter `unsupported type: int`.

**Verificação:** `[P]`.

### REQ-DEC-004 — Efeito global na serialização decimal

**Requisito:** WHEN o pacote `commons` é importado, o sistema SHALL definir `decimal.MarshalJSONWithoutQuotes = true` para todo o processo.

**Origem:** `pkg/commons/service.go` — `init()`.

**Racional:** Faz com que valores decimais sejam emitidos como números JSON em vez de strings — relevante para o formato das mensagens SNS/SQS e respostas HTTP.

**Critérios de aceite:**
- [ ] DADO um binário que importa `pkg/commons`, QUANDO `json.Marshal(decimal.NewFromInt(10))` for chamado, ENTÃO o resultado SHALL ser `10` (sem aspas).

**Verificação:** `[P]` — teste no pacote `commons` verificando `decimal.MarshalJSONWithoutQuotes == true`.

## 3. Lacunas do domínio

- O efeito de `init()` é implícito: basta importar o pacote, sem chamar nada, para mudar o JSON de todo decimal do processo. Qualquer novo pacote que dependa de formato numérico precisa declarar essa dependência explicitamente na spec.
