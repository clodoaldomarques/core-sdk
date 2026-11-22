# SPEC-007 — Avaliação de expressões

**Escopo:** `pkg/expression/{expression,errors}.go`
**Verificação geral:** `[A]` — `go test ./pkg/expression/`.

## 1. Contexto

Avalia expressões definidas em configuração usando a biblioteca `expr`, com literais convertidos para `decimal.Decimal` para evitar erro de ponto flutuante. É o único domínio com testes automatizados.

## 2. Requisitos EARS

### REQ-EXP-001 — Compilação com ambiente tipado

**Requisito:** WHEN `Calculate` é chamado, o sistema SHALL compilar a expressão com `expr.Env(Env{})` e com os operadores `+`, `-`, `*` e `/` associados respectivamente a `Add`, `Sub`, `Mul` e `Div`.

**Origem:** `pkg/expression/expression.go` — `Calculate` (`options`).

**Critérios de aceite:**
- [ ] DADO a expressão `10.5 * 2`, QUANDO `Calculate` for chamado, ENTÃO o resultado SHALL ser `21.0` como decimal.

**Verificação:** `[A]` — `TestCalculate`.

### REQ-EXP-002 — Variáveis disponíveis

**Requisito:** WHILE a expressão é avaliada, o sistema SHALL expor `Amounts` e `Fees` como `map[string]decimal.Decimal` e a função `Sum(map)` que soma todos os valores do mapa.

**Origem:** `pkg/expression/expression.go` — `Env`, `Calculate` (construção do `env`).

**Critérios de aceite:**
- [ ] DADO `Amounts.a = 10` e `Amounts.b = 20`, QUANDO a expressão `Amounts.a + Amounts.b` for avaliada, ENTÃO o resultado SHALL ser `30`.
- [ ] DADO `Fees` com três valores, QUANDO a expressão `Sum(Fees)` for avaliada, ENTÃO o resultado SHALL ser a soma dos três.
- [ ] DADO mapas vazios, QUANDO `Sum(Amounts) + Sum(Fees)` for avaliado, ENTÃO o resultado SHALL ser `decimal.Zero`.

**Verificação:** `[A]` — casos em `TestCalculate`.

### REQ-EXP-003 — Conversão de literais

**Requisito:** WHEN um operador decimal recebe argumento `int`, `int64`, `float64`, `float32` ou `decimal.Decimal`, o sistema SHALL convertê-lo para `decimal.Decimal` antes de operar.

**Origem:** `pkg/expression/expression.go` — `toDecimal`.

**Critérios de aceite:**
- [ ] DADO a expressão `100 / 4`, QUANDO `Calculate` for chamado, ENTÃO o resultado SHALL ser `25` exato.
- [ ] DADO a expressão `(Sum(Amounts) + 5) * (Fees.tax - 2)`, QUANDO `Calculate` for chamado com valores 10 e 10, ENTÃO o resultado SHALL ser `120`.

**Verificação:** `[A]` — casos em `TestCalculate`.

### REQ-EXP-004 — Tipo não suportado

**Requisito:** IF `toDecimal` recebe um tipo fora da lista suportada, THEN o sistema SHALL retornar `decimal.Zero`.

**Origem:** `pkg/expression/expression.go` — `toDecimal` (`default`).

**Critérios de aceite:**
- [ ] DADO um valor string, QUANDO `toDecimal` for chamado, ENTÃO o resultado SHALL ser `decimal.Zero`.

**Verificação:** `[I]` — comportamento não exercitado diretamente pelos testes atuais.

### REQ-EXP-005 — Expressão inválida

**Requisito:** IF `expr.Compile` falha, THEN o sistema SHALL retornar `ErrInvalidExpression` contendo a expressão original.

**Origem:** `pkg/expression/expression.go` — `if err != nil` após `Compile`; `pkg/expression/errors.go` — `ErrInvalidExpression`.

**Critérios de aceite:**
- [ ] DADO `Amounts.a +`, QUANDO `Calculate` for chamado, ENTÃO o erro SHALL ser do tipo `ErrInvalidExpression`.
- [ ] DADO `Unknown(Amounts)`, QUANDO `Calculate` for chamado, ENTÃO o erro SHALL ser do tipo `ErrInvalidExpression`.
- [ ] DADO `Sum(10)` ou `Sum("hello")`, QUANDO `Calculate` for chamado, ENTÃO o erro SHALL ser do tipo `ErrInvalidExpression`.

**Verificação:** `[A]` — casos em `TestCalculate`.

### REQ-EXP-006 — Falha na execução

**Requisito:** IF `expr.Run` falha, THEN o sistema SHALL retornar `ErrCalculateExpression` com a mensagem do erro de runtime.

**Origem:** `pkg/expression/expression.go` — `if err != nil` após `Run`; `pkg/expression/errors.go` — `ErrCalculateExpression`.

**Critérios de aceite:**
- [ ] DADO uma falha de runtime, QUANDO `Calculate` for chamado, ENTÃO o erro SHALL ser do tipo `ErrCalculateExpression`.

**Verificação:** `[I]` — nenhum caso atual atinge esse ramo de forma confirmada.

### REQ-EXP-007 — Resultado bem-sucedido

**Requisito:** WHEN a avaliação termina sem erro, o sistema SHALL retornar o resultado como `decimal.Decimal`.

**Origem:** `pkg/expression/expression.go` — `return output.(decimal.Decimal), nil`.

**Critérios de aceite:**
- [ ] DADO qualquer expressão válida, QUANDO `Calculate` for chamado, ENTÃO o valor retornado SHALL ser comparável via `decimal.Decimal.Equal`.

**Verificação:** `[A]` — `require.NoError` + `assert.True(want.Equal(got))` em `TestCalculate`.

### REQ-EXP-008 — Mensagens dos erros

**Requisito:** O sistema SHALL produzir `invalid expression: <expr>` em `ErrInvalidExpression.Error()` e `error on calculate: <msg>` em `ErrCalculateExpression.Error()`.

**Origem:** `pkg/expression/errors.go`.

**Critérios de aceite:**
- [ ] DADO `ErrInvalidExpression{"x +"}`, QUANDO `Error()` for chamado, ENTÃO o texto SHALL ser `invalid expression: x +`.
- [ ] DADO `ErrCalculateExpression{"boom"}`, QUANDO `Error()` for chamado, ENTÃO o texto SHALL ser `error on calculate: boom`.

**Verificação:** `[I]` — conferir implementação e a divergência registrada abaixo.

## 3. Lacunas do domínio

- `expression_test.go:248` espera o texto `calculate error: ...` e `assert.Contains(..., "calculate error")`, mas a implementação produz `error on calculate`. O teste passa porque o caso `Sum(10)` cai em `ErrInvalidExpression`, não em `ErrCalculateExpression`.
- `toDecimal` não implementa a conversão por string sugerida no comentário do código.
- `output.(decimal.Decimal)` é uma type assertion sem checagem; um bug do compilador de expressão poderia causar pânico.
