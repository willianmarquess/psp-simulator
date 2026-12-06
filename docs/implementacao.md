# Implementação do simulador

Escopo implementado nesta evolução: cobrança imediata com regras de Saque/Troco, consulta de Pix recebidos, devoluções, QR dinâmico de teste, cadastro de webhooks e controle de cenários.

## Rotas

| Família | Operações |
|---|---|
| Cobrança | PUT/GET/PATCH `/cob/{txid}`; POST/GET `/cob` |
| Pix | GET `/pix/{e2eid}`; GET `/pix` |
| Devolução | PUT/GET `/pix/{e2eid}/devolucao/{id}` |
| Webhook | PUT/GET/DELETE `/webhook/{chave}`; GET `/webhook` |
| QR | GET `/qr/{token}`; GET `/qr-jwks` |
| Cenários | POST/GET `/simulator/scenarios`; DELETE `/simulator/scenarios/{id}` |
| Ações manuais | POST `/simulator/cob/{txid}/pagar`; POST `/simulator/pix`; PATCH `/simulator/pix/{e2eid}/devolucao/{id}` |
| Jobs | GET `/simulator/jobs` |

As rotas auxiliares não são atribuídas ao Bacen. O [guia de uso](uso.md) contém exemplos e os campos aceitos.

## Decisões de implementação

- Monólito modular: domínio de cobrança/Pix, adaptação HTTP e persistência separados. Pacotes novos: `identity`, `money`, `pix`, `qrcode`, `simulator`.
- Dinheiro calculado em centavos inteiros, com decimal textual na API. Não há float64 em cálculos de saldo, compra ou retirada.
- Identidade e scopes locais são propagados por contexto autenticado. Txid é único por recebedor. Locations, revisões, filtros, chaves, Pix e devoluções respeitam essa fronteira.
- Criação usa lock por recebedor/txid e transação com histórico e location. Repetição do mesmo PUT retorna o documento atual; conteúdo diferente no mesmo txid é rejeitado. PATCH substitui devedor e grupo de retirada, preservando demais campos parciais, e valida o agregado final.
- A criação gera location automaticamente. Referências explícitas precisam existir, pertencer ao recebedor e estar disponíveis. A API pública `/loc` continua fora do escopo.
- Recebimento tem unicidade global por e2eid e hash do comando para deduplicação. Conclusão da cobrança, Pix e jobs são atômicos. Cobranças concluídas recusam novo pagamento distinto.
- Devoluções serializam reservas por linha de Pix no PostgreSQL. EM_PROCESSAMENTO e DEVOLVIDO consomem saldo; NAO_REALIZADO libera a reserva. Compra e retirada têm saldos separados.
- Alterações de cobrança por liquidação/devolução também incrementam revisão e geram histórico. Alteração apenas de location não incrementa.
- Cenários usam um snapshot por cobrança. Pagamento agendado é cancelado quando já houve pagamento manual ou remoção. Alterar/excluir cenário afeta apenas associações futuras.
- Jobs e outbox são persistidos junto à alteração de negócio. Claim com lease e SKIP LOCKED permite múltiplas réplicas. Workers de negócio e callbacks são separados; shutdown cancela e aguarda ambos antes de fechar o pool.
- Callbacks são snapshots, entregues pelo menos uma vez, com ID estável entre retries. Pix sem txid não gera notificação. O gateway precisa deduplicar entregas.
- Corpos HTTP são limitados a 64 KiB. Operações autenticadas têm deadline de cinco segundos. Logs de requisição usam o padrão da rota, evitando registrar IDs em caminhos.

## Adaptações do contrato carregado

O YAML oficial e seus tipos gerados foram preservados. O validador já normalizava regexes com delimitadores de JavaScript. Foram adicionadas adaptações explícitas em memória:

1. `retirada.oneOf`: exigir a presença de cada grupo em seu ramo e proibir o grupo oposto; o schema original permite que ambos os ramos correspondam a um único grupo válido.
2. `PayloadLocationCob`: manter id obrigatório e tornar tipoCob opcional, limitado a cob quando informado. O original exige tipoCob sem declará-lo nas propriedades, e o modelo gerado de requisição só representa id.

As regras semânticas do domínio continuam obrigatórias. As adaptações são compatibilidade local documentada; não constituem alteração publicada pelo Bacen.

## Limitações explícitas

Este perfil atende integração de gateways em ambiente local. Não implementa participação real no SPI/DICT, OAuth client credentials, mTLS, certificados registrados no Pix, MED completo ou webhooks de Pix Automático. O transporte HTTP e o certificado autoassinado efêmero do QR são de teste. A chave QR fica em memória e muda no restart; payloads novos usam a chave corrente. CNPJ de retorno do webhook é sintético.

Não há garantia de execução em tempo real, de exactly-once ou de SLO de performance. Filas indisponíveis são retomadas; eventos já aceitos podem ser repetidos após crash. Uma cobrança que expira durante a indisponibilidade não é paga retroativamente. Não há reprocessamento manual de jobs FAILED nem gerenciamento público de locations livres. O perfil QR atual usa uma réplica HTTP: o compartilhamento/rotação da chave entre réplicas é parte da gestão persistente de certificados pendente. Locks e leases no banco já coordenam os demais recursos entre processos.

Volumes com cobranças anteriores à migration 005 preservam os dados no recebedor default. Cobranças antigas sem location precisam de revisão para receber location; não foi feita geração em massa de QR para dados históricos. As credenciais locais padrão e o papel PostgreSQL do Compose destinam-se apenas ao simulador. Os perfis production/staging são recusados para evitar uso acidental como PSP real.

Próximas etapas: perfil OAuth/mTLS, gestão persistente de certificados, CI automatizado, validação aprofundada de versões/vigência, testes de falhas de infraestrutura e medição de carga/planos SQL. Não foram atribuídos números de latência/vazão sem medição.

## Verificação em 05/12/2026

| Checagem | Resultado |
|---|---|
| `go test -mod=readonly -count=1 ./...` | Aprovado; integração local pula quando não há URL configurada |
| `go vet ./...` | Sem apontamentos |
| `gofmt -l cmd internal integration` | Nenhum arquivo fora do formato |
| Docker Compose com PostgreSQL e receptor HTTP real | Aprovado: 12 testes principais e 54 subcenários, incluindo definição do catálogo e fluxo dos 20 presets; container de integração terminou com código 0 |
| `tools/test-restart.ps1` | Aprovado: job pendente sobreviveu à parada/inicialização da aplicação e gerou um único Pix depois do restart |
| SHA-256 do OpenAPI Bacen | Preservado: `5c39d711674551c2ce2ced9263724d58237ea84cf9594950a5c479a96e354310` |

O detector de corrida não foi executado neste host: CGO está desabilitado e não há compilador C local disponível. A concorrência de devoluções foi verificada contra PostgreSQL real. Não foram feitos benchmarks ou testes formais de homologação.

As stacks de teste usam nomes e volumes próprios. Containers e redes podem ser removidos com `docker compose -p NOME down`; os volumes são preservados. A suíte Docker exige suas URLs e não permite apresentar integração pulada como sucesso.

O script `tools/apply-scenarios.ps1` foi executado com cadastro de URL e verificação de callback HTTP 2xx em um receptor temporário real. Também foram verificados dry-run sem rede, filtro por ID, geração de cobrança de troco alterável (pagamento de 32.13), devoluções ORIGINAL/RETIRADA e reaplicação sem duplicar os 20 cenários nem mudar seus IDs. Veja [a tabela e os comandos](cenarios-prontos.md).
