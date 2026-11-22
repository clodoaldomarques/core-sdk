# SPEC-004 — Configuração AWS

**Escopo:** `pkg/aws/config.go`, `pkg/aws/interfaces.go`
**Verificação geral:** `[I]` / `[P]`.

## 1. Contexto

Define o contrato de configuração compartilhado por SNS e SQS e constrói a `aws.Config` com endpoint e credenciais estáticas. É a camada que permite apontar os clientes para LocalStack ou outro serviço compatível.

## 2. Requisitos EARS

### REQ-AWS-001 — Contrato mínimo de configuração

**Requisito:** O sistema SHALL exigir que uma configuração exponha `Region()`, `Address()`, `AccessKeyID()` e `SecretAccessKey()`, todos retornando `string`.

**Origem:** `pkg/aws/interfaces.go` — `type Config interface`.

**Critérios de aceite:**
- [ ] DADO um tipo que implementa os quatro métodos, QUANDO usado como `aws.Config`, ENTÃO o tipo SHALL ser aceito pelo compilador.

**Verificação:** `[I]`.

### REQ-AWS-002 — Carregamento da configuração

**Requisito:** WHEN `NewCustomConfig` é chamado, o sistema SHALL carregar configuração padrão com região `c.Region()`, endpoint base `c.Address()` e provedor de credenciais customizado.

**Origem:** `pkg/aws/config.go` — `NewCustomConfig`.

**Critérios de aceite:**
- [ ] DADO `Region=us-east-1`, `Address=http://localhost:4566`, QUANDO `NewCustomConfig` for chamado, ENTÃO `cfg.Region` SHALL ser `us-east-1` e `cfg.BaseEndpoint` SHALL apontar para o endereço informado.

**Verificação:** `[P]`.

### REQ-AWS-003 — Falha no carregamento

**Requisito:** IF `config.LoadDefaultConfig` retorna erro, THEN o sistema SHALL retornar erro com o prefixo `fail on loading AWS configurations:` e a causa encadeada.

**Origem:** `pkg/aws/config.go` — `fmt.Errorf("fail on loading AWS configurations: %w", err)`.

**Critérios de aceite:**
- [ ] DADO uma configuração que faça o carregamento falhar, QUANDO `NewCustomConfig` for chamado, ENTÃO o erro SHALL conter `fail on loading AWS configurations` e SHALL permitir `errors.Unwrap`.

**Verificação:** `[P]` — difícil de provocar sem injetar dependência; pode ser verificado por inspeção `[I]`.

### REQ-AWS-004 — Provedor de credenciais cacheado

**Requisito:** WHEN `NewCustomCredentials` é chamado, o sistema SHALL retornar um `aws.CredentialsProvider` cacheado que produz `AccessKeyID` e `SecretAccessKey` informados, com `Source = "Environment"`.

**Origem:** `pkg/aws/config.go` — `NewCustomCredentials`.

**Critérios de aceite:**
- [ ] DADO chaves `KEY` e `SECRET`, QUANDO `Retrieve` for chamado no provedor, ENTÃO as credenciais SHALL conter `KEY`, `SECRET` e `Source = "Environment"`.

**Verificação:** `[P]`.

### REQ-AWS-005 — Credenciais ausentes

**Requisito:** IF `AccessKeyID` ou `SecretAccessKey` está vazio, THEN o provedor SHALL retornar erro com a mensagem `credenciais AWS ausentes nas variáveis de ambiente`.

**Origem:** `pkg/aws/config.go` — validação dentro de `CredentialsProviderFunc`.

**Racional:** A mensagem está em português e é literal; consumidores que a comparam dependem dela.

**Critérios de aceite:**
- [ ] DADO `AccessKeyID = ""`, QUANDO `Retrieve` for chamado, ENTÃO o erro SHALL ser `credenciais AWS ausentes nas variáveis de ambiente`.
- [ ] DADO `SecretAccessKey = ""`, QUANDO `Retrieve` for chamado, ENTÃO o erro SHALL ser o mesmo.

**Verificação:** `[P]`.

### REQ-AWS-006 — Helper de ponteiro de string

**Requisito:** WHEN `ParseAWSString` é chamado com uma string, o sistema SHALL retornar um ponteiro para uma cópia dessa string.

**Origem:** `pkg/aws/config.go` — `ParseAWSString`.

**Critérios de aceite:**
- [ ] DADO `s = "fila"`, QUANDO `ParseAWSString(s)` for chamado, ENTÃO `*resultado` SHALL ser `fila`.

**Verificação:** `[P]`.

## 3. Lacunas do domínio

- A validação de credenciais acontece no provedor, não na construção da config. Um cliente SNS/SQS pode ser criado com chaves vazias e só falhar na primeira chamada à AWS.
- A mensagem de erro em português é inconsistente com o restante das mensagens em inglês; foi mantida por ser o comportamento atual.
