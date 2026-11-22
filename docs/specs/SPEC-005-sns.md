# SPEC-005 — Publicação SNS

**Escopo:** `pkg/aws/sns/{config,interfaces,publisher,type}.go`
**Verificação geral:** `[I]` / `[P]` — sem testes automatizados neste domínio.

## 1. Contexto

Publica eventos da aplicação em um tópico SNS usando o cliente AWS SDK v2. O contrato de configuração extende `pkg/aws.Config` com o ARN do tópico.

## 2. Requisitos EARS

### REQ-SNS-001 — Configuração do tópico

**Requisito:** O sistema SHALL exigir que a configuração exponha `TopicARN()` além de `Region()`, `Address()`, `AccessKeyID()` e `SecretAccessKey()`.

**Origem:** `pkg/aws/sns/interfaces.go` — `type Config interface`.

**Critérios de aceite:**
- [ ] DADO um tipo sem `TopicARN()`, QUANDO usado como `sns.Config`, ENTÃO a compilação SHALL falhar.

**Verificação:** `[I]`.

### REQ-SNS-002 — Construção do cliente

**Requisito:** WHEN `NewSNSClient` é chamado, o sistema SHALL construir um `*sns.Client` a partir de `aws.NewCustomConfig`.

**Origem:** `pkg/aws/sns/config.go` — `NewSNSClient`.

**Critérios de aceite:**
- [ ] DADO uma config válida, QUANDO `NewSNSClient` for chamado, ENTÃO o cliente retornado SHALL estar associado à região e ao endpoint configurados.

**Verificação:** `[I]`.

### REQ-SNS-003 — Falha na configuração AWS

**Requisito:** IF `aws.NewCustomConfig` retorna erro, THEN o sistema SHALL registrar log fatal com os campos `error`, `AwsRegion` e `AwsAddress` e encerrar o processo.

**Origem:** `pkg/aws/sns/config.go` — chamada a `logger.Fatal` do `pkg/zap/logger`.

**Racional:** `zap.Logger.Fatal` chama `os.Exit(1)`; o comportamento é terminal, não retornável.

**Critérios de aceite:**
- [ ] DADO uma config que gera erro, QUANDO `NewSNSClient` for chamado, ENTÃO o log SHALL conter `fail on loading settings` e o processo SHALL terminar com código não zero.

**Verificação:** `[I]` — não é seguro testar `os.Exit` em processo de teste.

### REQ-SNS-004 — Evento e serialização

**Requisito:** O sistema SHALL definir `Event` com `EventID` (uuid.UUID), `EventType` (string), `EventData` (any) e `EventDate` (time.Time), e `ToMessage()` SHALL retornar ponteiro para o JSON serializado.

**Origem:** `pkg/aws/sns/type.go` — `type Event struct`, `ToMessage`.

**Critérios de aceite:**
- [ ] DADO um evento com `EventType = "created"`, QUANDO `ToMessage()` for chamado, ENTÃO o JSON SHALL conter a chave `event_type` com valor `created`.

**Verificação:** `[P]`.

### REQ-SNS-005 — Publicação

**Requisito:** WHEN `Publisher.Emit` é chamado com um `Event`, o sistema SHALL publicar `e.ToMessage()` no tópico `TopicARN` e registrar log de sucesso com `message_id` e `event`.

**Origem:** `pkg/aws/sns/publisher.go` — `Emit`.

**Critérios de aceite:**
- [ ] DADO um publisher com tópico configurado, QUANDO `Emit` for chamado, ENTÃO `sns.PublishInput.MessageBody` SHALL conter o JSON do evento e `TopicArn` SHALL ser o ARN configurado.

**Verificação:** `[P]` — exige abstração do cliente (atualmente `*sns.Client` concreto).

### REQ-SNS-006 — Falha na publicação

**Requisito:** IF `Publish` retorna erro, THEN `Publisher.Emit` SHALL retornar esse erro sem registrar log de sucesso.

**Origem:** `pkg/aws/sns/publisher.go` — `if err != nil { return err }`.

**Critérios de aceite:**
- [ ] DADO um cliente que falha, QUANDO `Emit` for chamado, ENTÃO o erro retornado SHALL ser o erro do SDK.

**Verificação:** `[P]`.

### REQ-SNS-007 — Verificação de saúde

**Requisito:** WHEN `Publisher.Health` é chamado, o sistema SHALL consultar `GetTopicAttributes` para o ARN configurado e retornar o erro resultante.

**Origem:** `pkg/aws/sns/publisher.go` — `Health`.

**Critérios de aceite:**
- [ ] DADO um tópico existente, QUANDO `Health` for chamado, ENTÃO o resultado SHALL ser `nil`.
- [ ] DADO um ARN inválido, QUANDO `Health` for chamado, ENTÃO o resultado SHALL ser um erro.

**Verificação:** `[P]`.

## 3. Lacunas do domínio

- `ToMessage` ignora o erro de `json.Marshal` (`evt, _ := ...`). Um evento com `EventData` não serializável produz mensagem vazia sem aviso.
- `Publisher.svc` é `*sns.Client` concreto; não há injeção de interface para testes unitários.
- `NewPublisher` recebe `ctx` e o guarda apenas para `Health`; `Emit` usa o contexto recebido na chamada.
