# Roadmap proposto

Data-base: **05/12/2026**. A implementação foi autorizada após a análise. O [guia de uso](uso.md) e o [registro da implementação](implementacao.md) descrevem o comportamento entregue. As fases abaixo mantêm os critérios de evolução, incluindo itens ainda pendentes.

## Estado da implementação

| Área | Estado |
|---|---|
| Cobrança, regras de Saque/Troco e isolamento | Implementados com credenciais locais e persistência por recebedor |
| QR dinâmico | BR Code, CRC, payload JWS e JWKS de teste implementados; TLS/certificados reais pendentes |
| Pix e devoluções | Operações públicas e comandos administrativos implementados, incluindo reserva concorrente |
| Cenários e webhooks | Adicionados ao escopo pelo usuário e implementados com jobs/outbox persistentes |
| OAuth/mTLS | Pendente; Bearer local é explicitamente um perfil de simulação |
| Performance | Medição de carga, planos SQL e SLO continuam pendentes |

## 0 — Baseline e contrato rastreável

Entregas: inventário do código, catálogo oficial, matriz de cenários e comandos de reprodução. Verificar integridade remota do OpenAPI, fixar artefatos e registrar vigência dos manuais; não misturar RC com baseline. Classificar inconsistências entre texto, exemplos e schema, em especial valores zerados em retirada e o oneOf que hoje rejeita saque/troco válidos. A análise e execução da suíte existente estão concluídas; comparação remota de bytes e análise completa de eficácia permanecem pendentes.

Aceite: cada família de regra tem fonte e cenários; resultados existentes distinguem teste executado, pulado e impedimento de ambiente. PostgreSQL e consultas/devoluções sob `/pix` foram confirmados pelo usuário em 05/12/2026. Definir apenas se QR estático também entra na primeira versão.

## 1 — Identidade, integridade e cobrança imediata

Entregas: cadastro sintético de recebedor/chaves, isolamento no banco e nos serviços, constraints de ownership e locations internas; corrigir erros oficiais, invariantes monetárias, criação, revisão e histórico. Projetar desde aqui o contrato de autorização; o perfil OAuth/mTLS completo chega na fase 5.

Aceite: C01–C10, S01–S07 e A01 da matriz passam por HTTP com PostgreSQL real; PATCH valida o estado final; concorrência não perde revisão nem permite vincular a mesma location a cobranças distintas. Repetição de PUT documentada com exemplos antes/depois de revisão.

## 2 — QR dinâmico, Saque e Troco

Entregas: location com token opaco, BR Code/CRC, Pix Copia e Cola e serviço de payload, incluindo assinatura conforme perfil oficial e certificados de teste. Reusar o mesmo agregado para resposta de cobrança e payload. Tratar acesso ao payload com seu perfil próprio, sem assumir OAuth de gestão para o aplicativo pagador.

Aceite: Q01–Q04 e S01–S07 passam; um leitor independente decodifica o BR Code e a assinatura é verificada com a chave pública de teste. Regras de expiração e cobranças removidas/concluídas têm política documentada quando o manual dá liberdade ao PSP.

## 3 — Recebimento simulado e `/pix`

Entregas: controle administrativo isolado para injetar recebimento, e2eid, persistência atômica, `GET /pix/{e2eid}` e `GET /pix` com filtros oficiais, inclusive `finalidadeMED` da 2.10.0. Estado de cobrança e lista de Pix devem ser consistentes; não pressupor cardinalidade sem revisar regra oficial e casos de uso.

Aceite: P01–P05 passam; reinício e entrega repetida do mesmo evento não duplicam recebimento. Recebedor não consulta Pix de outro. Não há criação de Pix por uma operação pública inexistente no contrato.

## 4 — Devoluções sob `/pix` (escopo confirmado)

Entregas: PUT/GET de devolução, valores parciais, naturezas e estados oficiais, reserva transacional de saldo e processamento determinístico de sucesso/falha. Distinguir devolução ordinária de MED; o filtro `finalidadeMED` não exige implementar o MED completo nesta fase.

Aceite: D01–D05 passam; concorrência não excede principal nem componente de compra/retirada; erro e retomada do worker não duplicam devolução. Revalidar janela temporal e regras por natureza na edição fixada, sem números presumidos.

## 5 — Perfil de acesso realista

Entregas: TLS, OAuth client credentials, mTLS, token vinculado ao certificado, scopes e rotação de certificados de teste. Definir auditoria, retenção e sanitização conforme aplicabilidade dos manuais. Distinguir CA local de teste de certificados aceitos por um PSP real; não distribuir chaves privadas reais.

Aceite: A01–A03 passam, incluindo certificado/token incompatíveis e scopes insuficientes. Perfil restrito não inicia acidentalmente com bypass; interfaces operacionais e de simulação são protegidas. O ambiente usa dados sintéticos.

## 6 — Concorrência, performance e operação

Entregas: CI com integração obrigatória, corrida quando suportada pelo ambiente, testes concorrentes e de reinício; carga com distribuição realista, EXPLAIN ANALYZE, perfil CPU/memória, limites e backpressure. Separar migration/runtime, medir pool e locks, revisar imagens/dependências e publicar guia de execução.

Aceite: R01–R03 passam; p50/p95/p99, throughput, erros, saturação do pool e tempo de lock são reportados com hardware, volume e cenário. Só definir SLO depois dessa medição. Gates não podem apresentar integração pulada como aprovação.

## Fora da implementação inicial

`/cobv`, `/lotecobv`, `/rec`, `/solicrec`, `/cobr`, Pix Automático e gestão pública de `/loc`. O OpenAPI completo já serve de referência para essas famílias. Webhooks de Pix comum passaram a compor o escopo e estão implementados com retries, deduplicação por evento e restrição de destinos. Webhooks de recorrência e Pix Automático permanecem fora.

## Sequência sugerida para a próxima conversa

1. Integrar o gateway usando os exemplos de cenários e callbacks do guia de uso.
2. Evoluir OAuth/mTLS e compartilhar/rotacionar certificados para um perfil com várias réplicas HTTP.
3. Medir carga/consultas e definir necessidade de reprocessamento manual de jobs e novas famílias da API.
