# Especificações do Core SDK (SDD)

Este diretório contém especificações **reconstruídas a partir do código** (*as-built*) do Core SDK no estado atual do `main`. Elas descrevem o comportamento implementado hoje — não um comportamento futuro desejado. Onde o código tem falhas conhecidas, elas são registradas como **lacunas**, não disfarçadas de requisito.

## Como usar

1. Leia [`convencoes-ears.md`](convencoes-ears.md) para entender IDs, templates EARS, critérios de aceite e os níveis de verificação `[A]`, `[P]` e `[I]`.
2. Leia [`arquitetura.md`](arquitetura.md) para o mapa de pacotes, fronteiras, fluxos e efeitos de inicialização.
3. Consulte a spec do domínio desejado na tabela abaixo.
4. Use [`matriz-rastreabilidade.md`](matriz-rastreabilidade.md) para ir de um requisito ao arquivo de código e à forma de verificação.

## Índice

| Spec | Domínio | Código coberto |
|---|---|---|
| [SPEC-001](specs/SPEC-001-ambiente.md) | Configuração de ambiente | `pkg/env` |
| [SPEC-002](specs/SPEC-002-contexto-requisicao.md) | Contexto de requisição | `internal/request` |
| [SPEC-003](specs/SPEC-003-decimal.md) | Utilitários decimal | `pkg/commons` |
| [SPEC-004](specs/SPEC-004-config-aws.md) | Configuração AWS | `pkg/aws` |
| [SPEC-005](specs/SPEC-005-sns.md) | Publicação SNS | `pkg/aws/sns` |
| [SPEC-006](specs/SPEC-006-sqs.md) | Mensageria SQS | `pkg/aws/sqs` |
| [SPEC-007](specs/SPEC-007-expressoes.md) | Avaliação de expressões | `pkg/expression` |
| [SPEC-008](specs/SPEC-008-observabilidade.md) | Rastreamento, métricas e instrumentação HTTP | `pkg/otel`, `pkg/otel/tracer`, `pkg/otel/meter`, `pkg/otel/echo`, `pkg/otel/httpclient` |
| [SPEC-009](specs/SPEC-009-logging.md) | Logging e middlewares de log | `pkg/zap/logger`, `pkg/otel/logger` |

## Estado da verificação

- **Automatizado (`[A]`)**: somente `pkg/expression` (`go test ./pkg/expression/`).
- **Proposto (`[P]`)**: critérios escritos, mas sem teste implementado. É o estado da maioria dos domínios.
- **Inspeção (`[I]`)**: verificado por leitura de código/build, sem execução automatizada.

Para verificar o que existe hoje:

```bash
go test ./...
go test ./pkg/expression/ -run TestCalculate
go build ./...
```

## Lacunas encontradas

Pontos em que o comportamento atual diverge do que uma especificação "limpa" exigiria. Servem como backlog de SDD — cada item pode virar uma issue e, depois, um requisito revisado.

1. `pkg/otel/logger` exige `InitLogger` antes de usar `Info/Warn/Error`; `otel.Start` não inicializa esse logger, e os helpers referenciam um `slog.Logger` nil.
2. `otel/logger.Fatal` apenas registra o erro — não encerra o processo, ao contrário de `zap/logger.Fatal`.
3. `otel.Shutdown` faz type assertion direta para `*trace.TracerProvider` e `*metric.MeterProvider`; se os providers globais forem trocados, entra em pânico.
4. No middleware de Echo de métricas, `CountResponses: false` ainda incrementa `http.server.responses.total`, e `true` incrementa duas vezes por requisição.
5. `redactSensitive` é um stub nos dois middlewares de log: retorna o corpo inalterado. `RedactFields` não protege dados sensíveis.
6. `sqs.Publisher.SendBatch` trunca silenciosamente para 10 entradas e descarta `result.Failed`.
7. `sns.Event.ToMessage` ignora o erro de `json.Marshal`.
8. `tracer.NewSpanFromContext` muta o mapa `attributes` recebido e faz `panic` quando `spanName` é vazio.
9. `expression.toDecimal` retorna `decimal.Zero` para tipos não suportados em vez de tentar a conversão por string comentada no código.
10. `expression_test.go` espera o texto `calculate error`, mas `ErrCalculateExpression.Error()` produz `error on calculate`. O caso atual passa porque cai em `ErrInvalidExpression`.
11. `sqs.Consumer` guarda um `*sqs.Client` concreto: não é possível injetar um mock sem refatorar.
12. Cobertura automatizada restrita a `pkg/expression`; os demais domínios têm critérios `[P]`/`[I]`.

## Convenção de nomenclatura dos requisitos

`REQ-<DOMÍNIO>-<NNN>`, por exemplo `REQ-SQS-014`. Prefixos: `AMB`, `RQT`, `DEC`, `AWS`, `SNS`, `SQS`, `EXP`, `OTL`, `LOG`. IDs são estáveis: uma vez publicado, um requisito não muda de número; comportamento novo ganha outro ID.
