# Base de trabalho do simulador PSP

Análise inicial e evolução em **05/12/2026**. O estado histórico está na análise; o funcionamento atual está no guia de uso e na implementação. Este material não declara homologação no Pix.

| Documento | Uso |
|---|---|
| [Guia de uso](uso.md) | Configuração, cenários, ações manuais e callbacks |
| [Cenários prontos](cenarios-prontos.md) | Tabela de 20 valores e comando para aplicar o catálogo |
| [Implementação](implementacao.md) | Rotas entregues, decisões e limitações |
| [Análise inicial](analise-inicial.md) | Evidências do código, lacunas e arquitetura proposta |
| [Fontes oficiais](fontes-bacen.md) | Versões, URLs, seções e política de atualização |
| [Roadmap](roadmap.md) | Entregas em ordem de dependência e critérios de aceite |
| [Matriz de integração](matriz-integracao.md) | Cenários a implementar e vínculo com regras oficiais |

Escopo confirmado em 05/12/2026: cobrança imediata (`/cob`), consulta de Pix recebidos (`/pix`), solicitação/consulta de devoluções sob `/pix`, QR dinâmico com Pix Saque/Troco, cadastro de webhooks e cenários administrativos. As demais famílias permanecem apenas como referência no OpenAPI completo.

O projeto usa Go, Fiber e **PostgreSQL 17**, com Docker Compose. A manutenção do PostgreSQL foi confirmada pelo usuário em 05/12/2026.

Antes de implementar, consultar as fontes e a matriz. Alterações de regras devem atualizar o cenário correspondente, a origem normativa e o resultado da verificação. Código gerado e especificação oficial não devem receber correções manuais para fazer testes passarem.
