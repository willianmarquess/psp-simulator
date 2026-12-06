# Análise inicial — 05/12/2026

## Estado encontrado

O repositório tem uma base pequena e aproveitável: `cmd` inicializa a aplicação; `internal/app` faz composição; `httpserver` adapta HTTP; `cob` concentra operações; `postgres` persiste; `pixspec` guarda contrato, tipos gerados e validação. Há logs estruturados, métricas, readiness, shutdown, pool configurável, migrations e imagem com usuário sem privilégios.

As cinco operações de cobrança estão registradas em `internal/httpserver/cob.go:41`: `PUT /cob/{txid}`, `POST /cob`, `GET /cob/{txid}`, `PATCH /cob/{txid}` e `GET /cob`. Nenhuma operação `/pix` está registrada. Não há geração funcional de BR Code, endpoint de payload dinâmico, assinatura JWS ou mecanismo de recebimento simulado.

Há proteções úteis: SQL parametrizado, txid aleatório com `crypto/rand`, locks transacionais por txid, criação e histórico na mesma transação, paginação e índices. Preservá-las na evolução. A base de dados atual é PostgreSQL 17, e não MySQL.

## Correções necessárias antes de afirmar fidelidade

| Prioridade | Evidência | Consequência / encaminhamento |
|---|---|---|
| P1 | `internal/cob/service.go:355`, `normalizeAndValidate` | Valida formato de valor e modalidade, sem relacionar valor original, retirada e modalidade. Cobrança fixa comum zerada foi aceita por HTTP com 201. Implementar invariantes de negócio compartilhadas por criação e revisão. |
| P1 | `internal/pixspec/validator.go`, `VisitJSON`; `api/openapi/bacen/pix-2.10.0.yaml:5815` | Exemplos válidos de saque e troco foram rejeitados com 400. A leitura do `oneOf` indica a causa provável: os ramos declaram properties sem exigir a presença de `saque` ou `troco` no nível do ramo; um objeto com apenas um grupo válido satisfaz ambos e viola o oneOf. Registrar incompatibilidade entre schema e intenção descrita, preservar o original e estudar adaptação explícita em memória com regressões positivas/negativas. |
| P1 | `internal/cob/service.go:240` e `:289` | PATCH valida campos isolados e faz merge sem validar o agregado resultante. Uma revisão pode invalidar relações entre campos; CPF e CNPJ podem sobreviver juntos após mudança parcial de devedor. Validar o estado completo após aplicar a semântica de patch definida pelo contrato. |
| P1 | `internal/cob/service.go:379`; `integration/cob_test.go:139` | `loc.id` é aceito sem verificar existência, dono, tipo e associação exclusiva; teste espera sucesso para id 42 sem prepará-lo. Criar persistência de locations e fixtures válidas; não perpetuar esse teste como regra de negócio. |
| P1 | `internal/httpserver/server.go:69`; rotas em `cob.go:41`; PK em `002_cob.up.sql` | Não há autenticação, scopes nem identidade do recebedor nas operações e consultas. Acesso e txid são globais. Introduzir identidade autenticada e isolamento consistente no banco, nas chaves, nos locks e no histórico. |
| P1 | `internal/httpserver/cob.go:121`, `:169`, `:176` | POST/PUT retornam tipo genérico `RequisicaoInvalida` para erros de cobrança; os exemplos oficiais dessas operações usam `CobOperacaoInvalida`. Alinhar tipo, status, media type e detalhes por operação; os testes atuais esperam o tipo genérico. |
| P1 | `internal/cob/service.go:379`; ausência de módulo QR | Cobrança pode ser salva sem prover um QR utilizável. Modelar location, representação do payload e BR Code; cumprir o perfil de segurança do payload dinâmico. |

Fontes dos requisitos: B2, B4 e B5 em [fontes-bacen.md](fontes-bacen.md). Os achados foram conferidos no código e alguns reproduzidos por HTTP conforme abaixo; ainda precisam virar testes de regressão específicos. Validação OpenAPI não substitui validação semântica.

## Melhorias recomendadas

| Prioridade | Evidência | Proposta de engenharia |
|---|---|---|
| P2 | `internal/postgres/cob.go:28` | Repetir PUT igual devolve o documento atual; PUT diferente com mesmo txid é sempre conflito. Definir a semântica de repetição após PATCH/liquidação e conferir as descrições oficiais antes de congelar os testes. Evitar confundir idempotência com simples igualdade do hash inicial. |
| P2 | `internal/postgres/cob.go:163` | Listagem combina contagem, JSONB e OFFSET. É risco a medir, não gargalo demonstrado. Executar EXPLAIN ANALYZE com volume representativo e filtros compostos por recebedor antes de acrescentar índices ou cache. |
| P2 | `internal/httpserver/server.go:120` | Erros são registrados em nível Error inclusive para 4xx e o caminho inclui identificadores. Definir sanitização, correlação e trilha de auditoria separada; proteger `/metrics`, docs e especificação em perfil restrito. |
| P2 | handlers usam `c.Context()`; `internal/postgres/cob.go` | Conferir propagação e cancelamento no Fiber/fasthttp; timeout HTTP não garante deadline de banco. Definir prazo por operação e teste de lock/cancelamento; evitar cleanup ilimitado com `context.Background()`. |
| P2 | `internal/app/app.go:31`; `internal/postgres/migrate.go` | Migrations rodam no startup com papel da aplicação. Separar papel de migration e papel de runtime no perfil realista; manter rotina local simples. |
| P2 | `integration/cob_test.go:64` e `:260` | Sem URL, integração é pulada. CI deve falhar quando a etapa de integração foi solicitada e a infraestrutura não estiver pronta. |

## Arquitetura proposta para discussão

Manter um **monólito modular**, com um binário e um banco. Organizar por responsabilidade de negócio, preservando a estrutura existente. Seguir as skills `go-packages` e `go-code-review`: pacotes coesos, interfaces pequenas no consumidor, inicialização explícita e retorno de erros até a composição.

| Área | Responsabilidade e fronteira |
|---|---|
| `cob` | Regras de cobrança, revisões, transições e vínculo com recebimentos |
| `pix` (novo) | Recebimentos imutáveis, consultas e devoluções, com dinheiro em representação exata |
| `qrcode` / `location` (novos, separar só se necessário) | BR Code, CRC, location e payload dinâmico; chaves de assinatura por perfil |
| identidade (nova) | Client, recebedor, chaves Pix sintéticas, scopes e autorização |
| `postgres` | Transações, constraints, índices e implementações das interfaces consumidas pelos módulos |
| controle de simulação (novo) | Comandos determinísticos de recebimento, falha e conclusão de devolução; acesso administrativo separado |
| `httpserver` / `pixspec` | HTTP, erros e validação do contrato; regras de negócio continuam nos módulos |

Evitar proliferar pacotes ou interfaces só para espelhar camadas. Tipos gerados continuam na borda; introduzir tipos de domínio onde impedirem estados inválidos. Valores monetários devem ser strings decimais na API e centavos inteiros ou NUMERIC exato no domínio/banco; não usar float64 para cálculos. Relógio e geração de IDs controláveis tornam cenários repetíveis.

O comando de simulação representa um evento externo de liquidação. Não inventar `POST /pix` como se fosse rota Bacen. Confirmar transacionalmente recebimento, vínculo com cobrança e estado resultante. Devolução deve reservar saldo antes de processamento assíncrono e impedir ultrapassagem do saldo em concorrência.

Começar sem fila externa, cache ou microsserviços. Caso processamento assíncrono seja necessário, usar outbox transacional e worker com retomada e deduplicação. O desenho deve permitir mais de uma réplica sem estado de negócio em memória. Metas de latência/vazão serão definidas com carga e hardware conhecidos, não presumidas por framework.

## Limites e decisões abertas

- Manter PostgreSQL foi confirmado pelo usuário em 05/12/2026.
- Consultas e solicitação/consulta de devoluções sob `/pix` foram confirmadas pelo usuário em 05/12/2026.
- A API pública `/loc` pode ficar para depois, mas o recurso location interno e o endpoint de payload são dependências do QR dinâmico funcional.
- Pix Saque/Troco deve começar pelo QR dinâmico de cobrança imediata. QR estático pode ser fase posterior se for necessário ao consumidor.
- Não há integração real com SPI ou DICT no escopo inicial; a simulação deve declarar essa fronteira em seus comandos administrativos.
- `RTK.md`, referenciado nas instruções, não foi localizado no projeto, nos diretórios pais verificados ou nas raízes `.codex`/`.agents` pesquisadas. Não foram inventadas instruções substitutas.

## Verificação da baseline

| Verificação | Resultado em 05/12/2026 |
|---|---|
| `go test -mod=readonly -count=1 ./...` | Passou; testes de integração locais foram pulados por ausência de URL |
| `go test -mod=readonly -count=1 -v ./integration` | Confirmou explicitamente os dois testes pulados sem `PSP_INTEGRATION_BASE_URL` |
| `go vet ./...` | Concluiu sem apontamentos |
| `gofmt -l cmd internal integration` | Nenhum arquivo listado |
| Docker Compose, projeto `psp-simulator-audit` | Build concluído, PostgreSQL real e aplicação iniciados; `TestCobAPIIntegration` e `TestIntegrationConfiguration` passaram; container de integração saiu com código 0 |

A execução Docker usou portas 18080/15432 e volume próprio, sem alterar dados da stack de desenvolvimento. A suíte passou com seus oito subcenários atuais. Isso demonstra regressão do comportamento atual; não demonstra cobertura de Saque/Troco ou conformidade integral. Containers e rede da auditoria foram removidos ao final; o volume isolado foi preservado.

### Reprodução exploratória por HTTP

Após a suíte, a aplicação foi reiniciada na mesma stack isolada para os seguintes casos. São observações da baseline, não novos testes automatizados. Em todos os POSTs: `calendario={}` e chave sintética `123e4567-e12b-12d1-a456-426655440000`. Retiradas usam `modalidadeAgente=AGTEC` e `prestadorDoServicoDeSaque=12345678`.

| Requisição | Valor / alteração | Observado | Esperado pela regra descrita |
|---|---|---|---|
| POST /cob comum | `original=0.00`, modalidade omitida (fixa) | 201, ATIVA | Rejeição de cobrança comum fixa zerada |
| POST /cob saque | `original=0.00`, `saque.valor=20.00`, modalidades omitidas | 400, erro de schema | Aceitação da combinação monetária válida |
| POST /cob troco | `original=10.00`, `troco.valor=5.00`, modalidades omitidas | 400, erro de schema | Aceitação da combinação monetária válida |
| PATCH /cob/{txid} | Cobrança comum com devedor CPF; patch de devedor com apenas CNPJ e nome | 200, devedor resultante contém CPF e CNPJ | Não persistir agregado inválido; definir substituição/rejeição conforme contrato |

Também houve 400 para saque com original positivo e troco com compra zerada. Esses dois resultados **não** demonstram validação de negócio correta, pois o mesmo bloqueio de schema rejeita os exemplos válidos. A análise de causa do oneOf é inferência do código/especificação, ainda a isolar por teste do validador.
