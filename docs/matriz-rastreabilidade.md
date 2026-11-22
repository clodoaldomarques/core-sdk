# Matriz de rastreabilidade

Relação entre cada requisito EARS, seu arquivo de origem e a forma de verificação. `[A]` = automatizado, `[P]` = proposto, `[I]` = inspeção. Critérios detalhados estão nas specs linkadas.

## SPEC-001 — Ambiente

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-AMB-001 | Nomes canônicos das variáveis | `pkg/env/service.go` | `[I]` |
| REQ-AMB-002 | `GetString` com valor presente | `pkg/env/service.go` | `[P]` |
| REQ-AMB-003 | `GetString` ausente/vazio → default | `pkg/env/service.go` | `[P]` |
| REQ-AMB-004 | `GetInt` com valor válido | `pkg/env/service.go` | `[P]` |
| REQ-AMB-005 | `GetInt` inválido → default | `pkg/env/service.go` | `[P]` |
| REQ-AMB-006 | Sem carregamento de `.env` | `go.mod`, `.gitignore` | `[I]` |

## SPEC-002 — Contexto de requisição

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-RQT-001 | Vocabulário fixo de headers | `internal/request/service.go` | `[I]` |
| REQ-RQT-002 | Estrutura de `Context` | `internal/request/service.go` | `[I]` |
| REQ-RQT-003 | Criação a partir de headers | `internal/request/service.go` | `[P]` |
| REQ-RQT-004 | Headers customizados | `internal/request/service.go` | `[P]` |
| REQ-RQT-005 | Recuperação do contexto | `internal/request/service.go` | `[P]` |
| REQ-RQT-006 | Contexto ausente/tipo inesperado | `internal/request/service.go` | `[P]` |
| REQ-RQT-007 | Fronteira `internal/` | caminho do pacote | `[I]` |

## SPEC-003 — Decimal

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-DEC-001 | `DecimalMap.Value` como JSON | `pkg/commons/service.go` | `[P]` |
| REQ-DEC-002 | `Scan` de `[]byte`/`string` | `pkg/commons/service.go` | `[P]` |
| REQ-DEC-003 | `Scan` de tipo inválido | `pkg/commons/service.go` | `[P]` |
| REQ-DEC-004 | Efeito global no JSON decimal | `pkg/commons/service.go` | `[P]` |

## SPEC-004 — Configuração AWS

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-AWS-001 | Contrato mínimo de `Config` | `pkg/aws/interfaces.go` | `[I]` |
| REQ-AWS-002 | Carregamento da configuração | `pkg/aws/config.go` | `[P]` |
| REQ-AWS-003 | Falha no carregamento | `pkg/aws/config.go` | `[I]` |
| REQ-AWS-004 | Provedor cacheado | `pkg/aws/config.go` | `[P]` |
| REQ-AWS-005 | Credenciais ausentes | `pkg/aws/config.go` | `[P]` |
| REQ-AWS-006 | Helper de ponteiro | `pkg/aws/config.go` | `[P]` |

## SPEC-005 — SNS

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-SNS-001 | Configuração do tópico | `pkg/aws/sns/interfaces.go` | `[I]` |
| REQ-SNS-002 | Construção do cliente | `pkg/aws/sns/config.go` | `[I]` |
| REQ-SNS-003 | Falha fatal na config | `pkg/aws/sns/config.go` | `[I]` |
| REQ-SNS-004 | `Event.ToMessage` | `pkg/aws/sns/type.go` | `[P]` |
| REQ-SNS-005 | Publicação | `pkg/aws/sns/publisher.go` | `[P]` |
| REQ-SNS-006 | Falha na publicação | `pkg/aws/sns/publisher.go` | `[P]` |
| REQ-SNS-007 | Health check | `pkg/aws/sns/publisher.go` | `[P]` |

## SPEC-006 — SQS

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-SQS-001 | Configuração da fila | `pkg/aws/sqs/interface.go` | `[I]` |
| REQ-SQS-002 | `MessageHandler` | `pkg/aws/sqs/interface.go` | `[I]` |
| REQ-SQS-003 | Representação da mensagem | `pkg/aws/sqs/type.go` | `[P]` |
| REQ-SQS-004 | Conversão para evento | `pkg/aws/sqs/type.go` | `[P]` |
| REQ-SQS-005 | Construção do produtor | `pkg/aws/sqs/publisher.go` | `[I]` |
| REQ-SQS-006 | Envio individual | `pkg/aws/sqs/publisher.go` | `[P]` |
| REQ-SQS-007 | Lote vazio | `pkg/aws/sqs/publisher.go` | `[P]` |
| REQ-SQS-008 | Limite de 10 entradas | `pkg/aws/sqs/publisher.go` | `[P]` |
| REQ-SQS-009 | Resultado do lote | `pkg/aws/sqs/publisher.go` | `[P]` |
| REQ-SQS-010 | Saúde do produtor | `pkg/aws/sqs/publisher.go` | `[P]` |
| REQ-SQS-011 | Defaults e opções | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-012 | Início e parada | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-013 | Long polling | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-014 | Processamento das mensagens | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-015 | Falha no recebimento | `pkg/aws/sqs/consumer.go` | `[I]` |
| REQ-SQS-016 | Encaminhamento para DLQ | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-017 | Contagem inválida | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-018 | Falha do handler | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-019 | Sucesso do handler | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-020 | Falha na exclusão | `pkg/aws/sqs/consumer.go` | `[I]` |
| REQ-SQS-021 | DLQ em duas etapas | `pkg/aws/sqs/consumer.go` | `[P]` |
| REQ-SQS-022 | Saúde do consumidor | `pkg/aws/sqs/consumer.go` | `[P]` |

## SPEC-007 — Expressões

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-EXP-001 | Compilação com ambiente tipado | `pkg/expression/expression.go` | `[A]` |
| REQ-EXP-002 | Variáveis disponíveis | `pkg/expression/expression.go` | `[A]` |
| REQ-EXP-003 | Conversão de literais | `pkg/expression/expression.go` | `[A]` |
| REQ-EXP-004 | Tipo não suportado | `pkg/expression/expression.go` | `[I]` |
| REQ-EXP-005 | Expressão inválida | `pkg/expression/expression.go` | `[A]` |
| REQ-EXP-006 | Falha na execução | `pkg/expression/expression.go` | `[I]` |
| REQ-EXP-007 | Resultado bem-sucedido | `pkg/expression/expression.go` | `[A]` |
| REQ-EXP-008 | Mensagens dos erros | `pkg/expression/errors.go` | `[I]` |

## SPEC-008 — Observabilidade

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-OTL-001 | API de inicialização | `pkg/otel/otel.go` | `[I]` |
| REQ-OTL-002 | Providers globais | `pkg/otel/otel.go` | `[I]` |
| REQ-OTL-003 | Métricas de runtime | `pkg/otel/otel.go` | `[I]` |
| REQ-OTL-004 | Desligamento | `pkg/otel/otel.go` | `[I]` |
| REQ-OTL-005 | Endpoint OTLP no init | `pkg/otel/otel.go` | `[I]` |
| REQ-OTL-006 | Provider de traces | `pkg/otel/tracer/tracer.go` | `[I]` |
| REQ-OTL-007 | Nome obrigatório do span | `pkg/otel/tracer/span.go` | `[P]` |
| REQ-OTL-008 | Correlação no span | `pkg/otel/tracer/span.go` | `[P]` |
| REQ-OTL-009 | API do span | `pkg/otel/tracer/span.go` | `[I]` |
| REQ-OTL-010 | Status do span | `pkg/otel/tracer/span.go` | `[I]` |
| REQ-OTL-011 | Conversão de atributos | `pkg/otel/tracer/span.go` | `[I]` |
| REQ-OTL-012 | Middleware de extração | `pkg/otel/tracer/interceptor.go` | `[P]` |
| REQ-OTL-013 | Resource do meter | `pkg/otel/meter/meter.go` | `[I]` |
| REQ-OTL-014 | Exportação periódica | `pkg/otel/meter/meter.go` | `[I]` |
| REQ-OTL-015 | Contadores HTTP do servidor | `pkg/otel/echo/interceptor.go` | `[I]` |
| REQ-OTL-016 | Caminhos ignorados | `pkg/otel/echo/interceptor.go` | `[P]` |
| REQ-OTL-017 | Controle de requisições | `pkg/otel/echo/interceptor.go` | `[P]` |
| REQ-OTL-018 | Contagem da resposta | `pkg/otel/echo/interceptor.go` | `[P]` |
| REQ-OTL-019 | Cliente padrão | `pkg/otel/httpclient/http.go` | `[I]` |
| REQ-OTL-020 | Injeção do trace context | `pkg/otel/httpclient/transport.go` | `[P]` |

## SPEC-009 — Logging

| ID | Resumo | Origem | Verif. |
|---|---|---|---|
| REQ-LOG-001 | Logger global Zap | `pkg/zap/logger/logger.go` | `[I]` |
| REQ-LOG-002 | Formato de saída | `pkg/zap/logger/logger.go` | `[P]` |
| REQ-LOG-003 | Funções de log Zap | `pkg/zap/logger/logger.go` | `[I]` |
| REQ-LOG-004 | Agrupamento de campos | `pkg/zap/logger/logger.go` | `[P]` |
| REQ-LOG-005 | Config padrão do middleware Zap | `pkg/zap/logger/interceptor.go` | `[I]` |
| REQ-LOG-006 | Captura e restauração do corpo | `pkg/zap/logger/interceptor.go` | `[P]` |
| REQ-LOG-007 | Caminhos ignorados | `pkg/zap/logger/interceptor.go` | `[P]` |
| REQ-LOG-008 | Resultado da requisição | `pkg/zap/logger/interceptor.go` | `[P]` |
| REQ-LOG-009 | Nome do serviço no init | `pkg/otel/logger/logger.go` | `[I]` |
| REQ-LOG-010 | Inicialização do logger OTel | `pkg/otel/logger/logger.go` | `[I]` |
| REQ-LOG-011 | Funções de log via slog | `pkg/otel/logger/logger.go` | `[I]` |
| REQ-LOG-012 | Fatal não terminal | `pkg/otel/logger/logger.go` | `[I]` |
| REQ-LOG-013 | Middleware de log OTel | `pkg/otel/logger/interceptor.go` | `[P]` |

## Resumo

| Domínio | Requisitos | Automatizados |
|---|---:|---:|
| Ambiente | 6 | 0 |
| Contexto de requisição | 7 | 0 |
| Decimal | 4 | 0 |
| Configuração AWS | 6 | 0 |
| SNS | 7 | 0 |
| SQS | 22 | 0 |
| Expressões | 8 | 6 |
| Observabilidade | 20 | 0 |
| Logging | 13 | 0 |
| **Total** | **93** | **6** |

Atualize esta matriz no mesmo commit em que alterar uma spec.
