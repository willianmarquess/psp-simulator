# Fontes oficiais e controle de versões

Consulta: **05/12/2026**. Apenas Bacen/BCB e o repositório oficial `bacen/pix-api` fundamentam os requisitos externos deste levantamento. Uma edição mais recente publicada não implica que todas as suas regras já sejam exigíveis: registrar também a data de eficácia de cada alteração.

## Catálogo consultado

| ID | Fonte oficial | Estado observado / aplicação |
|---|---|---|
| B1 | [Release atual da API Pix](https://github.com/bacen/pix-api/releases/latest) | Redirecionou para **2.10.0**; contrato HTTP de referência |
| B2 | [OpenAPI fixado na tag 2.10.0](https://raw.githubusercontent.com/bacen/pix-api/2.10.0/openapi.yaml) | Modelos, operações, escopos, erros, exemplos e descrições de negócio; cópia existente em `api/openapi/bacen/pix-2.10.0.yaml` |
| B3 | [Changelog oficial](https://github.com/bacen/pix-api/blob/master/changelog.md) | Histórico para revisão de upgrades; `master` é mutável |
| B4 | [Manual de Padrões para Iniciação do Pix](https://www.bcb.gov.br/content/estabilidadefinanceira/pix/Regulamento_Pix/II_ManualdePadroesparaIniciacaodoPix.pdf) | Capa consultada: **2.10.0**, 123 páginas; aponta **2.11.0-rc1**, candidata que deve ser acompanhada separadamente |
| B5 | [Manual de Segurança do SFN — Volume II: Segurança do Pix 6.01](https://www.bcb.gov.br/content/estabilidadefinanceira/cedsfn/Manual%20de%20Seguran%C3%A7a%20do%20SFN%20-%20Vol.II%20-%20v6.01.pdf) | Edição de **09/11/2026**, 43 páginas; referência atual localizada para segurança do Pix |
| B6 | [Comunicação eletrônica de dados no SFN](https://www.bcb.gov.br/estabilidadefinanceira/comunicacaodados) | Catálogo oficial para acompanhar manuais e mensagens; página depende de JavaScript, identificação da edição confirmada também no PDF B5 |
| B7 | [Comunicado 45.351/2026](https://www.bcb.gov.br/estabilidadefinanceira/exibenormativo?numero=45351&tipo=Comunicado) | Publicação da versão 6.00 e incorporação do antigo manual de segurança do Pix ao Volume II |
| B8 | [Comunicado 46.256/2026](https://www.bcb.gov.br/estabilidadefinanceira/exibenormativo?numero=46256&tipo=Comunicado) | Publicação da versão 6.01 do Manual de Segurança do SFN |
| B9 | [Regulamentação Pix](https://www.bcb.gov.br/estabilidadefinanceira/pix?modalAberto=regulamentacao_pix) | Portal para revalidar normas e manuais antes de cada entrega; página depende de JavaScript |

As versões da API e do manual de iniciação são independentes, mesmo quando os números coincidem. A existência da RC não autoriza adotá-la como baseline vigente.

## Mapa de leitura

| Tema | Referência para consulta |
|---|---|
| Contrato de cobrança | B2: `/cob`, `/cob/{txid}`, `CobSolicitada`, `CobRevisada`, `CobGerada`, `CobCompleta`, erros da tag Cob |
| Valores e retirada | B2: descrições de `CobValor` e `CobPayloadValor`; procurar `retirada`, exemplos válidos e inválidos |
| Pix e devoluções | B2: `/pix`, `/pix/{e2eid}`, `/pix/{e2eid}/devolucao/{id}`, `Pix`, `Devolucao`, `natureza` |
| QR e ciclo de vida | B4: seções 2.5–2.7; Anexo I, entidades, cardinalidade, ciclo de vida do txid e casos de uso |
| Autenticação da API | B4: Anexo II, seção 3.1; TLS, OAuth e mTLS |
| QR dinâmico e assinatura | B5: seção 4, especialmente 4.1–4.3 |
| Certificados e auditoria | B5: seções 5, 6 e 7; detalhar aplicabilidade ao simulador e prazos antes da fase de segurança |

## Integridade local e limites da consulta

O SHA-256 do OpenAPI local é `5c39d711674551c2ce2ced9263724d58237ea84cf9594950a5c479a96e354310`, igual ao fixado em `internal/pixspec/spec.go`. Isso verifica consistência **local**, não prova que o arquivo é byte a byte idêntico ao artefato remoto da tag. A tentativa de comparação pelo shell falhou por resolução de DNS; o contrato remoto foi consultado pela ferramenta web.

Este levantamento salva links e síntese no repositório. Não foram baixadas cópias dos PDFs. O levantamento não esgota o regulamento, os calendários de eficácia ou a homologação de um participante real. SPI, DICT e obrigações operacionais devem ter aplicabilidade analisada quando saírem da simulação local.

## Política proposta de atualização

1. Conferir release oficial, changelog, edição dos manuais e atos com datas de eficácia.
2. Baixar artefatos para diretório versionado, registrar URL, data, tag/commit e SHA-256 real. Preservar a edição anterior.
3. Comparar contrato e descrições, não apenas tipos. Registrar conflitos entre exemplos, texto e schema.
4. Para cada regra afetada, atualizar a matriz de cenários e só depois os modelos gerados e a implementação.
5. Rodar contrato, integração e regressão. Identificar explicitamente baseline, candidata e regra futura nos resultados.

Em ambiguidades, registrar a decisão e sua fonte; não transformar conveniência do simulador em requisito atribuído ao Bacen.
