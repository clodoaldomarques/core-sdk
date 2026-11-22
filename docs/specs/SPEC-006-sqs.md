# SPEC-006 — Mensageria SQS

**Escopo:** `pkg/aws/sqs/{config,interface,type,publisher,consumer}.go`
**Verificação geral:** `[I]` / `[P]` — sem testes automatizados neste domínio.

## 1. Contexto

Fornece produtor e consumidor de filas SQS. O consumidor usa long polling, workers concorrentes e contagem de recebimentos para decidir entre deletar, retentar ou mover para DLQ. É o domínio mais complexo do SDK.

## 2. Configuração e tipos

### REQ-SQS-001 — Configuração da fila

**Requisito:** O sistema SHALL exigir que a configuração exponha `QueueURL()`, `DeadLetterQueueURL()` e `MaxReceiveCount()` além das quatro credenciais/endpoint de `pkg/aws.Config`.

**Origem:** `pkg/aws/sqs/interface.go` — `type Config interface`.

**Critérios de aceite:**
- [ ] DADO uma config sem `DeadLetterQueueURL()`, QUANDO usada como `sqs.Config`, ENTÃO a compilação SHALL falhar.

**Verificação:** `[I]`.

### REQ-SQS-002 — Handler de mensagem

**Requisito:** O sistema SHALL definir `MessageHandler` como `func(ctx context.Context, msg *Message) error`, em que `nil` significa sucesso.

**Origem:** `pkg/aws/sqs/interface.go` — `MessageHandler`.

**Critérios de aceite:**
- [ ] DADO um handler que retorna erro, QUANDO o consumidor o invocar, ENTÃO a mensagem SHALL ser tratada como falha.

**Verificação:** `[I]`.

### REQ-SQS-003 — Representação da mensagem

**Requisito:** O sistema SHALL representar a mensagem com `MessageID`, `ReceiptHandle`, `Body`, `Attributes` (sistema) e `MessageAttributes` (customizados), e `NewMessageFromAWS` SHALL preenchê-la a partir de `types.Message`.

**Origem:** `pkg/aws/sqs/type.go` — `Message`, `NewMessageFromAWS`.

**Critérios de aceite:**
- [ ] DADO uma `types.Message` com `Body = "payload"`, QUANDO `NewMessageFromAWS` for chamado, ENTÃO `Message.Body` SHALL ser `payload`.

**Verificação:** `[P]`.

### REQ-SQS-004 — Conversão para evento

**Requisito:** WHEN `Message.ToEvent` é chamado, o sistema SHALL desserializar `Body` em `Event` com `EventID`, `EventType`, `EventData` e `EventDate`.

**Origem:** `pkg/aws/sqs/type.go` — `Event`, `ToEvent`.

**Critérios de aceite:**
- [ ] DADO um Body com JSON de evento válido, QUANDO `ToEvent` for chamado, ENTÃO o evento SHALL conter os campos desserializados.
- [ ] DADO um Body inválido, QUANDO `ToEvent` for chamado, ENTÃO o sistema SHALL retornar erro de JSON.

**Verificação:** `[P]`.

## 3. Produtor

### REQ-SQS-005 — Construção do produtor

**Requisito:** WHEN `NewPublisher` é chamado, o sistema SHALL criar o cliente SQS e armazenar `QueueURL()` da configuração.

**Origem:** `pkg/aws/sqs/publisher.go` — `NewPublisher`.

**Critérios de aceite:**
- [ ] DADO uma config com `QueueURL = "http://fila"`, QUANDO `NewPublisher` for chamado, ENTÃO o publisher SHALL usar essa URL em todas as chamadas.

**Verificação:** `[I]`.

### REQ-SQS-006 — Envio individual

**Requisito:** WHEN `Send` é chamado com corpo e atributos, o sistema SHALL enviar `SendMessage` e retornar o `MessageId` recebido.

**Origem:** `pkg/aws/sqs/publisher.go` — `Send`.

**Critérios de aceite:**
- [ ] DADO um corpo `"payload"`, QUANDO `Send` for chamado, ENTÃO o input SHALL conter `MessageBody = "payload"` e `MessageAttributes` igual ao mapa informado.
- [ ] DADO um envio bem-sucedido, QUANDO `Send` retornar, ENTÃO a string retornada SHALL ser o ID da mensagem.

**Verificação:** `[P]`.

### REQ-SQS-007 — Lote vazio

**Requisito:** WHEN `SendBatch` é chamado com slice vazia, o sistema SHALL retornar `(nil, nil)` sem chamar a AWS.

**Origem:** `pkg/aws/sqs/publisher.go` — `if len(entries) == 0`.

**Critérios de aceite:**
- [ ] DADO `entries = []`, QUANDO `SendBatch` for chamado, ENTÃO o resultado SHALL ser `nil, nil`.

**Verificação:** `[P]`.

### REQ-SQS-008 — Limite de lote

**Requisito:** WHEN `SendBatch` é chamado com mais de 10 entradas, o sistema SHALL enviar apenas as 10 primeiras.

**Origem:** `pkg/aws/sqs/publisher.go` — `if len(entries) > 10 { entries = entries[:10] }`.

**Critérios de aceite:**
- [ ] DADO 15 entradas, QUANDO `SendBatch` for chamado, ENTÃO `SendMessageBatchInput.Entries` SHALL ter 10 elementos.

**Verificação:** `[P]`. Comportamento indesejado registrado como lacuna.

### REQ-SQS-009 — Resultado do lote

**Requisito:** WHEN `SendBatch` retorna, o sistema SHALL devolver apenas `result.Successful`, descartando `result.Failed`.

**Origem:** `pkg/aws/sqs/publisher.go` — `return result.Successful, nil`.

**Critérios de aceite:**
- [ ] DADO um lote com 1 sucesso e 1 falha, QUANDO `SendBatch` for chamado, ENTÃO a slice retornada SHALL conter apenas o sucesso e o erro SHALL ser `nil`.

**Verificação:** `[P]`. Comportamento indesejado registrado como lacuna.

### REQ-SQS-010 — Saúde do produtor

**Requisito:** WHEN `Publisher.Health` é chamado, o sistema SHALL consultar `GetQueueAttributes` com `QueueArn` e retornar o erro resultante.

**Origem:** `pkg/aws/sqs/publisher.go` — `Health`.

**Critérios de aceite:**
- [ ] DADO uma fila existente, QUANDO `Health` for chamado, ENTÃO o resultado SHALL ser `nil`.

**Verificação:** `[P]`.

## 4. Consumidor

### REQ-SQS-011 — Valores padrão e opções

**Requisito:** WHEN `NewConsumer` é chamado, o sistema SHALL iniciar com `maxMessages = 10`, `waitTime = 20`, `visibility = 30`, `workerCount = 5`, `queueURL` e `maxReceiveCount` vindos da config, e SHALL aplicar as opções recebidas em ordem ao final.

**Origem:** `pkg/aws/sqs/consumer.go` — `NewConsumer`.

**Critérios de aceite:**
- [ ] DADO nenhuma opção, QUANDO `NewConsumer` for chamado, ENTÃO os defaults SHALL valer 10/20/30/5.
- [ ] DADO `WithWorkers(2)` e `WithMaxMessages(3)`, QUANDO `NewConsumer` for chamado, ENTÃO `workerCount` SHALL ser 2 e `maxMessages` SHALL ser 3.
- [ ] DADO `WithDLQ("url", 4)`, QUANDO `NewConsumer` for chamado, ENTÃO `dlqURL` SHALL ser `url` e `maxReceiveCount` SHALL ser 4, sobrescrevendo a config.

**Verificação:** `[P]` — os campos são privados; use testes no próprio pacote ou observe o comportamento via `Start`.

### REQ-SQS-012 — Início e parada

**Requisito:** WHEN `Start` é chamado, o sistema SHALL lançar `workerCount` goroutines e SHALL bloquear até o contexto do consumidor ser cancelado, retornando `nil`.

**Origem:** `pkg/aws/sqs/consumer.go` — `Start`.

**Critérios de aceite:**
- [ ] DADO `workerCount = 3`, QUANDO `Start` for chamado, ENTÃO três workers SHALL iniciar (verificável pelos logs `SQS consumer worker started`).
- [ ] DADO o contexto cancelado, QUANDO os workers terminarem, ENTÃO `Start` SHALL retornar `nil`.

**Verificação:** `[P]`.

### REQ-SQS-013 — Long polling

**Requisito:** WHILE um worker está ativo, o sistema SHALL chamar `ReceiveMessage` com `MaxNumberOfMessages`, `WaitTimeSeconds`, `VisibilityTimeout`, `MessageAttributeNames = ["All"]` e `AttributeNames = ["All"]`.

**Origem:** `pkg/aws/sqs/consumer.go` — `pollAndProcess`.

**Racional:** `AttributeNames = All` é necessário para obter `ApproximateReceiveCount`.

**Critérios de aceite:**
- [ ] DADO `waitTime = 20`, QUANDO `pollAndProcess` for chamado, ENTÃO `ReceiveMessageInput.WaitTimeSeconds` SHALL ser 20.

**Verificação:** `[P]`.

### REQ-SQS-014 — Processamento das mensagens recebidas

**Requisito:** WHEN `ReceiveMessage` retorna mensagens, o sistema SHALL chamar `processMessage` para cada uma, na ordem retornada.

**Origem:** `pkg/aws/sqs/consumer.go` — loop em `pollAndProcess`.

**Critérios de aceite:**
- [ ] DADO três mensagens, QUANDO o polling retornar, ENTÃO o handler SHALL ser chamado três vezes (salvo DLQ, conforme REQ-SQS-016).

**Verificação:** `[P]`.

### REQ-SQS-015 — Falha no recebimento

**Requisito:** IF `ReceiveMessage` retorna erro, THEN o sistema SHALL registrar log de erro com `error` e `worker_id` e SHALL continuar o loop.

**Origem:** `pkg/aws/sqs/consumer.go` — tratamento de erro em `pollAndProcess`.

**Critérios de aceite:**
- [ ] DADO uma falha transitória da AWS, QUANDO o polling falhar, ENTÃO o worker SHALL NOT terminar e SHALL tentar novamente.

**Verificação:** `[I]`.

### REQ-SQS-016 — Encaminhamento para DLQ

**Requisito:** WHERE DLQ está configurada (`dlqURL != ""` e `maxReceiveCount > 0`), WHEN `ApproximateReceiveCount >= maxReceiveCount`, THEN o sistema SHALL mover a mensagem para a DLQ sem executar o handler.

**Origem:** `pkg/aws/sqs/consumer.go` — `shouldMoveToDLQ`, `processMessage`, `getReceiveCount`.

**Critérios de aceite:**
- [ ] DADO `maxReceiveCount = 3` e contagem `3`, QUANDO a mensagem for processada, ENTÃO `SendMessage` SHALL ser chamado com `QueueUrl = dlqURL` e o handler SHALL NOT ser chamado.
- [ ] DADO contagem `2`, QUANDO a mensagem for processada, ENTÃO o handler SHALL ser chamado.

**Verificação:** `[P]`.

### REQ-SQS-017 — Contagem inválida

**Requisito:** IF `ApproximateReceiveCount` está ausente ou não é inteiro, THEN o sistema SHALL usar `0` como contagem; se inválido, SHALL registrar aviso `invalid ApproximateReceiveCount`.

**Origem:** `pkg/aws/sqs/consumer.go` — `getReceiveCount`.

**Critérios de aceite:**
- [ ] DADO `Attributes = nil`, QUANDO `getReceiveCount` for chamado, ENTÃO o resultado SHALL ser `0` e nenhum aviso SHALL ser emitido.
- [ ] DADO `ApproximateReceiveCount = "abc"`, QUANDO `getReceiveCount` for chamado, ENTÃO o resultado SHALL ser `0` e um aviso SHALL ser registrado.

**Verificação:** `[P]`.

### REQ-SQS-018 — Falha do handler

**Requisito:** IF o handler retorna erro, THEN o sistema SHALL registrar log de erro com `message_id`, `error`, `worker_id` e `receive_count`, e SHALL NOT deletar nem mover a mensagem para DLQ nesta iteração.

**Origem:** `pkg/aws/sqs/consumer.go` — `processMessage` (comentário sobre visibility timeout).

**Racional:** A nova tentativa depende do visibility timeout e do incremento de `ApproximateReceiveCount` pela SQS.

**Critérios de aceite:**
- [ ] DADO um handler que falha, QUANDO a mensagem for processada, ENTÃO `DeleteMessage` SHALL NOT ser chamado.

**Verificação:** `[P]`.

### REQ-SQS-019 — Sucesso do handler

**Requisito:** WHEN o handler retorna `nil`, o sistema SHALL chamar `DeleteMessage` com o `ReceiptHandle` da mensagem e registrar sucesso.

**Origem:** `pkg/aws/sqs/consumer.go` — `processMessage`, `deleteMessage`.

**Critérios de aceite:**
- [ ] DADO um handler bem-sucedido, QUANDO a mensagem for processada, ENTÃO `DeleteMessageInput.ReceiptHandle` SHALL ser o handle recebido.

**Verificação:** `[P]`.

### REQ-SQS-020 — Falha na exclusão

**Requisito:** IF `DeleteMessage` falha, THEN o sistema SHALL registrar erro com `message_id`, `error` e `worker_id`, sem retry explícito.

**Origem:** `pkg/aws/sqs/consumer.go` — `processMessage`.

**Critérios de aceite:**
- [ ] DADO uma falha de delete, QUANDO o processamento terminar, ENTÃO o log SHALL conter `failed to delete message`.

**Verificação:** `[I]`.

### REQ-SQS-021 — Movimento para DLQ em duas etapas

**Requisito:** WHEN uma mensagem é movida para DLQ, o sistema SHALL primeiro chamar `SendMessage` na DLQ preservando corpo e atributos, e somente após sucesso SHALL chamar `DeleteMessage` na fila original.

**Origem:** `pkg/aws/sqs/consumer.go` — `moveToDLQ`.

**Critérios de aceite:**
- [ ] DADO envio bem-sucedido, QUANDO a mensagem for movida, ENTÃO `DeleteMessage` SHALL ser chamado em seguida.
- [ ] DADO falha no envio, QUANDO a mensagem for movida, ENTÃO `DeleteMessage` SHALL NOT ser chamado e um erro SHALL ser registrado.

**Verificação:** `[P]`.

### REQ-SQS-022 — Saúde do consumidor

**Requisito:** WHEN `Consumer.Health` é chamado, o sistema SHALL consultar `GetQueueAttributes` com `QueueArn` usando o contexto do consumidor e retornar o erro resultante.

**Origem:** `pkg/aws/sqs/consumer.go` — `Health`.

**Critérios de aceite:**
- [ ] DADO uma fila existente, QUANDO `Health` for chamado, ENTÃO o resultado SHALL ser `nil`.

**Verificação:** `[P]`.

## 5. Lacunas do domínio

- `SendBatch` trunca e descarta falhas silenciosamente (REQ-SQS-008/009).
- O movimento para DLQ não é atômico; se o delete falhar após o envio, a mensagem pode ser processada duas vezes (trade-off documentado no README).
- `Consumer.svc` e `Publisher.svc` são clientes concretos, impedindo mocks sem refatoração.
- Variáveis de log e comentários neste domínio estão em português, diferente do restante do README.
