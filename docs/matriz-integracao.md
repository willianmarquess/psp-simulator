# Matriz de integração proposta

**Planejamento em 05/12/2026.** Os IDs abaixo são critérios de aceite futuros, não testes já implementados. B2/B4/B5 referenciam [fontes oficiais](fontes-bacen.md). Regras de desenho do simulador aparecem como decisões de engenharia.

## Estratégia

Usar cliente HTTP real, aplicação real e PostgreSQL em Docker. Banco/volume de teste isolado, fixtures sintéticas por recebedor, relógio controlável e validação de resposta por schema e semântica. Testar reinício com a mesma base. Não depender de sleeps, mocks de persistência ou ordem entre cenários independentes.

Fixtures de CPF/CNPJ devem ser determinísticas e coerentes com a validação adotada; os atuais números aleatórios não garantem dígitos verificadores. Não impor validação adicional como se fosse Bacen sem fonte. Gerar IDs distintos por cenário e incluir testes de CNPJ alfanumérico admitido pelo contrato local.

Cada teste deve registrar ID, operação, pré-condição, entrada, resultado HTTP, invariantes persistidas e fonte/seção. Para rejeições, conferir corpo de problema e ausência de mutação, não apenas status. Para exemplos contraditórios da especificação, registrar a interpretação antes da implementação.

## Cobrança e retirada

| ID | Cenário / resultado esperado | Fonte |
|---|---|---|
| C01 | PUT com txid válido cria cobrança; POST gera txid; defaults e revisão inicial aderem ao contrato | B2 Cob |
| C02 | Repetição de PUT e tentativa com conteúdo diferente, antes/depois de PATCH e conclusão: semântica documentada, sem duplicação nem perda de histórico | B2 Cob + decisão sobre replay |
| C03 | txid nos limites 26/35; caracteres inválidos, corpo malformado, limites de campos e expiração não positiva rejeitados | B2 schemas/erros |
| C04 | Cobrança comum fixa com valor positivo aceita; zero fixo rejeitado; zero com alteração permitida aceito | B2 CobValor |
| C05 | PATCH parcial preserva campos e valida agregado final; mudança de CPF para CNPJ não produz devedor com ambos | B2 CobRevisada/devedor |
| C06 | Remover cobrança ativa; rejeitar remoção acompanhada de outras alterações e alteração de cobrança não ativa | B2 CobOperacaoInvalida |
| C07 | Buscar revisão existente/inexistente; mudança significativa incrementa revisão; simples vínculo de location segue regra específica | B2 Cob/revisao |
| C08 | Listar por período, CPF/CNPJ, status, presença de location e paginação; incluir vazio, limites e filtros incompatíveis | B2 GET /cob |
| C09 | Location inexistente, de outro recebedor, tipo cobv ou já vinculada: rejeição sem mutação | B2 CobOperacaoInvalida + isolamento |
| C10 | Duas revisões/criações simultâneas do mesmo recurso preservam unicidade, estado e histórico; locations não são compartilhadas indevidamente | B2 + decisão de integridade |
| S01 | Saque fixo: original zero, modalidade original zero/omitida, retirada positiva; resposta e persistência consistentes | B2 CobValor |
| S02 | Saque alterável: retirada zero ou sugestão positiva, modalidade retirada 1; original continua zero e inalterável | B2 CobValor |
| S03 | Troco fixo: compra positiva e inalterável, retirada positiva; conferir componentes separadamente | B2 CobValor |
| S04 | Troco alterável: compra positiva inalterável e retirada zero/sugestão com modalidade 1 | B2 CobValor |
| S05 | Rejeitar saque e troco juntos, saque com compra positiva, troco com compra zero e modalidade original 1 em retirada | B2 CobValor |
| S06 | Rejeitar retirada fixa zerada, valores fora de formato e ausência de agente/prestador; validar domínios de agente e ISPB | B2 schemas/descrições |
| S07 | Repetir S01–S06 por PATCH, inclusive troca de modalidade e estrutura; testar AGFSS e compatibilidade/depreciação de AGPSS sem excluir domínio ainda previsto | B2 schemas/changelog |

## QR, recebimento e devolução

| ID | Cenário / resultado esperado | Fonte |
|---|---|---|
| Q01 | Decodificar BR Code gerado por parser independente; conferir TLV, tamanhos, URL e CRC; corrupção detectada | B4 seção 2.5–2.7 |
| Q02 | Resolver location e conferir identidade da cobrança, valores, retirada, revisão, JWS e certificado de teste | B4/B5 seção 4 |
| Q03 | Cobrança expirada, removida e concluída: testar política escolhida para servir/negar payload; não criar status de cobrança fora do enum | B2 CobPayload, B4 ciclo de vida |
| Q04 | Token de location inválido/desvinculado; assinatura adulterada, certificado expirado e URL inválida falham conforme componente responsável | B2 CobPayload, B5 |
| P01 | Comando administrativo injeta recebimento e torna Pix consultável por e2eid e listado por período | B2 Pix + comando interno proposto |
| P02 | Correlacionar cobrança e Pix de forma atômica; definir pagamentos com valor alterável e componentes de saque/troco; impedir total efetivo zero | B2, B4 |
| P03 | Evento repetido por e2eid não duplica; payload divergente do mesmo evento é rejeitado/segregado com rastreabilidade | Decisão de engenharia |
| P04 | Filtros txid, txIdPresente, devolucaoPresente, finalidadeMED, CPF/CNPJ e paginação; conferir combinação e limites do contrato | B2 GET /pix |
| P05 | Pix inexistente e de outro recebedor não expõem dados; recebimento persiste após reinício | B2 + isolamento proposto |
| D01 | Solicitar/consultar devolução integral e parcial, repetição do mesmo id e conteúdo conflitante | B2 Devolucao |
| D02 | Soma de devoluções e reservas não supera saldo disponível; dois pedidos concorrentes não ultrapassam saldo | B2 + reserva proposta |
| D03 | Natureza ORIGINAL/RETIRADA e limite por componente de compra, saque e troco conforme schema/descrição | B2 Devolucao.natureza |
| D04 | Processamento percorre estados oficiais, falha libera reserva conforme decisão documentada; retry/reinício não duplica efeito | B2 + worker proposto |
| D05 | Valor inválido, id/e2eid inválidos, janela temporal não permitida e Pix de outro recebedor são rejeitados sem mutação | B2 Devolucao/erros |

## Segurança e operação

| ID | Cenário / resultado esperado | Fonte |
|---|---|---|
| A01 | Dois clientes/recebedores: isolamento em cobrança, Pix, revisão, listagem, chaves e devoluções | B4 autorização + desenho do simulador |
| A02 | Token ausente/expirado, scope inadequado, mTLS ausente e token vinculado a outro certificado recusados | B4 Anexo II 3.1 |
| A03 | Controle administrativo e métricas protegidos; limite de corpo, rate limit e auditoria não vazam segredos | B5 + decisões de engenharia |
| R01 | Indisponibilidade do banco produz resposta controlada; readiness falha; recuperação restaura serviço | Contrato de erros + operação |
| R02 | Deadline e espera de lock têm limite; carga não causa fila ilimitada; concorrência mantém invariantes | Decisão de engenharia |
| R03 | Processo reinicia sem perder dados; duas réplicas compartilham consistência; migration concorrente é segura | Decisão de engenharia |

## Suíte existente na análise inicial

`integration/cob_test.go` cobre endpoints operacionais, criação com/sem txid, replay básico, leitura/revisão, filtros e remoção. Não cobre Saque/Troco, QR, `/pix`, devoluções, autorização ou concorrência. Alguns asserts reproduzem desvios identificados na análise; devem ser corrigidos com base no contrato.

## Cobertura adicionada na implementação

Os asserts antigos de tipo de erro e location inexistente foram corrigidos. A matriz acima continua sendo uma lista de evolução; não se afirma que todas as variantes e limites já estão cobertos.

| Teste | Cobertura efetiva |
|---|---|
| `TestCobBusinessRulesIntegration` | 17 combinações de cobrança comum, saque/troco fixo/alterável e rejeições monetárias/estruturais |
| `TestPatchAggregateIntegration` | Troca de devedor sem acumular CPF/CNPJ, rejeição sem mutação e revisão de retirada |
| `TestReceiverIsolationIntegration` | Txid por recebedor, chave de terceiro, location de terceiro/em uso e acesso sem credencial |
| `TestPixLifecycleIntegration` | 5 fluxos de recebimento, correlação, replay, consultas e devolução por componente |
| `TestRefundConcurrencyIntegration` | Dez pedidos simultâneos de R$ 2,00 para Pix de R$ 10,00: cinco aceitos e cinco recusados |
| `TestRefundFailureAndWindowIntegration` | Reserva, liberação por falha, conflito de id e janela de 90 dias |
| `TestDynamicQRIntegration` | Parser TLV independente, CRC, verificação ES256/JWKS e payload removido |
| `TestScenariosAndWebhooksIntegration` | Pagamento por prazo/antes de expirar, devolução síncrona/assíncrona/espontânea, callback real e retry com mesmo ID |
| `TestBasicCatalogDefinition` | Os 20 presets têm IDs/valores únicos, totais consistentes, configuração válida e cobranças aderentes ao schema |
| `TestBasicCatalogIntegration` | Aplica os 20 presets reais, valida expiração/remoção, pagamento, alteração de retirada, devoluções por natureza e callbacks no destino cadastrado |
| `tools/test-restart.ps1` | Pagamento automático pendente persiste e conclui exatamente uma vez após parar/iniciar a aplicação |

Os testes de unidade complementam validação de schema, dinheiro exato, timing de liquidação, autorização/scopes, política de destino e resultado de devolução espontânea. [Resultados e limites](implementacao.md) e [uso](uso.md) documentam o perfil local.

## Reprodução isolada em PowerShell

```powershell
go test -mod=readonly -count=1 ./...
go vet ./...
gofmt -l cmd internal integration

$env:PSP_HTTP_PORT = '18080'
$env:PSP_POSTGRES_PORT = '15432'
docker compose -p psp-simulator-audit --profile test up --build --abort-on-container-exit --exit-code-from integration
docker compose -p psp-simulator-audit down
```

O primeiro comando pode passar com integração **pulada** se `PSP_INTEGRATION_BASE_URL` não estiver definido; a etapa Compose é a execução ponta a ponta. O `down` acima preserva o volume; uma suíte futura deve preparar uma base limpa e isolada explicitamente para não depender de resíduos. Não executar limpeza de volumes de desenvolvimento como parte implícita do teste.
