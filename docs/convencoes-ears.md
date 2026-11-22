# Convenções EARS adotadas

As specs usam EARS (*Easy Approach to Requirements Syntax*) adaptado para português. O objetivo é que cada requisito seja atômico, observável e rastreável até o código.

## Templates

| Tipo | Formato | Uso |
|---|---|---|
| Ubíquo | O sistema SHALL `<comportamento>`. | Verdadeiro em todo momento, sem gatilho. |
| Orientado a evento | WHEN `<evento>`, o sistema SHALL `<resposta>`. | Uma chamada ou estímulo dispara a ação. |
| Orientado a estado | WHILE `<estado>`, o sistema SHALL `<comportamento>`. | Comportamento válido enquanto uma condição persiste. |
| Indesejado | IF `<condição>`, THEN o sistema SHALL `<resposta>`. | Tratamento de erro, ausência ou entrada inválida. |
| Opcional | WHERE `<opção incluída>`, o sistema SHALL `<comportamento>`. | Feature habilitada por parâmetro ou configuração. |
| Complexo | Combinação dos anteriores. | Use com moderação; prefira dividir em dois requisitos. |

`SHALL` indica obrigatoriedade. `SHALL NOT` indica proibição. `NÃO SHALL` não é usado.

## Estrutura de cada requisito

```markdown
### REQ-XXX-001 — Título curto

**Requisito:** WHEN ..., o sistema SHALL ...

**Origem:** `caminho/arquivo.go` — `Simbolo` (ou linha aproximada).

**Racional:** por que esse requisito existe no código atual.

**Critérios de aceite:**
- [ ] DADO ..., QUANDO ..., ENTÃO ...
- [ ] DADO ..., QUANDO ..., ENTÃO ...

**Verificação:** `[A]` / `[P]` / `[I]` — comando ou método.
```

## Critérios de aceite

- Escritos em DADO / QUANDO / ENTÃO.
- Observáveis de fora: resultado, erro, efeito em log, estado global ou chamada a dependency.
- Um critério por comportamento; nada de "e também...".
- Quando o comportamento só pode ser confirmado lendo o código, marque `[I]` e diga qual arquivo inspecionar.

## Níveis de verificação

| Marca | Significado |
|---|---|
| `[A]` | Automatizado: existe teste executável no repositório. |
| `[P]` | Proposto: critério claro, teste ainda a escrever. |
| `[I]` | Inspeção: verificado por leitura de código, sem teste. |

Um requisito nunca é marcado `[A]` por causa de teste de outro domínio.

## Regras para esta engenharia reversa

1. Todo requisito precisa de uma origem em código. Se não houver, vai para "Lacunas", não para requisito.
2. Não inventar comportamento "correto" que o código não implementa. Comportamento indesejado vira lacuna.
3. Constantes, nomes de métricas, headers e mensagens de erro são literais: copiá-los exatamente evita ambiguidade.
4. Efeitos de `init()` e globals são requisitos de primeiro nível nesta biblioteca, porque afetam todo processo que a importa.
5. Ao alterar o código, atualize a spec e a matriz no mesmo commit.
