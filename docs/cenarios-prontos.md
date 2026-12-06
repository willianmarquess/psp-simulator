# Catálogo de cenários prontos

O arquivo [scenarios/basicos.json](../scenarios/basicos.json) contém **20 cenários válidos**, com configuração, modelo de cobrança e sugestões de devolução. O script [apply-scenarios.ps1](../tools/apply-scenarios.ps1) aplica esse catálogo pela API. Exige **PowerShell 7** (`pwsh`). Não altera o arquivo oficial do Bacen.

## Aplicar e verificar seu webhook

Com seu gateway ouvindo, por exemplo, na porta 9000 da máquina host:

```powershell
./tools/apply-scenarios.ps1 -StartDocker -WebhookUrl 'http://host.docker.internal:9000/psp' -VerifyWebhook
```

Esse comando sobe/recria a aplicação no Compose, permite o hostname informado para callbacks, cadastra o webhook, aplica os cenários e cria **uma cobrança de teste** para confirmar o recebimento HTTP 2xx do callback. O gateway precisa aceitar **POST `/psp/pix`** e responder 2xx. O PSP acrescenta `/pix` ao `webhookUrl` cadastrado.

Se a aplicação já estiver rodando e o host do gateway já estiver permitido:

```powershell
./tools/apply-scenarios.ps1 -WebhookUrl 'http://host.docker.internal:9000/psp' -VerifyWebhook
```

Se o webhook já estiver cadastrado, basta `./tools/apply-scenarios.ps1`; o script consulta o cadastro existente. Para apenas carregar cenários antes de ter um gateway, use `-AllowNoWebhook`. Essa opção não declara entrega de webhook como verificada.

`-StartDocker` configura o hostname permitido durante a invocação do Compose e preserva as variáveis do seu terminal. Coloque `PSP_WEBHOOK_ALLOWED_HOSTS` e `PSP_WEBHOOK_ALLOW_HTTP` no seu `.env` se quiser manter essas opções nas próximas recriações. O banco usa `PSP_POSTGRES_PORT`, com padrão 5432; ajuste essa variável se a porta já estiver ocupada. A aplicação fica na porta de `-BaseUrl`, padrão 8080.

## Tabela de valores

O valor que seleciona o cenário é o **total sugerido da cobrança**: compra + saque/troco. Para saque, `valor.original` deve ser zero. Para troco, a compra é positiva e fixa. Copie o modelo `cobranca` do catálogo e acrescente sua chave Pix; apenas informar o total como `valor.original` não transforma um Pix comum em Saque/Troco.

| ID | Total para selecionar | Compra / retirada | Comportamento | Devolução sugerida |
|---|---:|---|---|---|
| `cob-ativa` | 10.01 | Comum | Sem pagamento automático; validade 24h | Pagamento manual disponível |
| `cob-expira` | 10.02 | Comum | Validade 8s; não paga nem emite webhook de expiração | Não se aplica |
| `cob-remocao` | 10.03 | Comum | Aguarda PATCH de remoção pelo gateway | Não se aplica |
| `cob-automatica` | 10.04 | Comum | Paga após 3s e envia webhook de recebimento | Manual, se solicitada |
| `cob-antes-expirar` | 10.05 | Comum | Validade 12s; paga cerca de 3s antes de expirar | Manual, se solicitada |
| `cob-validade-patch` | 10.06 | Comum | Aguarda PATCH que encurta a validade para 1s desde a criação | Não se aplica |
| `dev-sincrona` | 10.11 | Comum | Paga em 3s | Solicitar 2.00 ORIGINAL → DEVOLVIDO na resposta + webhook |
| `dev-assincrona` | 10.12 | Comum | Paga em 3s | Solicitar 2.00 ORIGINAL → EM_PROCESSAMENTO; DEVOLVIDO após 3s + webhook |
| `dev-manual` | 10.13 | Comum | Paga em 3s | Solicitar 2.00 ORIGINAL → pendente até ação administrativa |
| `dev-nao-realizada` | 10.14 | Comum | Paga em 3s | Solicitar 2.00 ORIGINAL → pendente; NAO_REALIZADO após 3s + webhook |
| `dev-espontanea` | 10.15 | Comum | Paga em 3s | Após mais 3s, devolve 2.00 ORIGINAL sem pedido do gateway + webhook |
| `saque-sincrono` | 20.11 | 0.00 / saque 20.11 | Paga em 3s | 5.00 RETIRADA, síncrona + webhook |
| `saque-assincrono` | 20.12 | 0.00 / saque 20.12 | Paga em 3s | 5.00 RETIRADA, conclui após 3s + webhook |
| `saque-alteravel` | 20.13 | 0.00 / saque sugerido 20.13 | Manual; exemplo altera saque para 25.13 | 5.00 RETIRADA, síncrona + webhook |
| `saque-espontaneo` | 20.14 | 0.00 / saque 20.14 | Paga em 3s | Devolve 5.00 RETIRADA após mais 3s, sem pedido + webhook |
| `troco-sincrono` | 30.11 | Compra 20.00 / troco 10.11 | Paga em 3s | 5.00 ORIGINAL e 5.00 RETIRADA, em pedidos separados, síncronos |
| `troco-assincrono` | 30.12 | Compra 20.00 / troco 10.12 | Paga em 3s | 5.00 ORIGINAL e 5.00 RETIRADA; cada pedido conclui após 3s + webhook |
| `troco-alteravel` | 30.13 | Compra fixa 20.00 / troco sugerido 10.13 | Manual; exemplo muda troco para 12.13, pagando 32.13 | 5.00 ORIGINAL e 5.00 RETIRADA, síncronas |
| `troco-espontaneo-retirada` | 30.14 | Compra 20.00 / troco 10.14 | Paga em 3s | Devolve 5.00 RETIRADA após mais 3s, sem pedido + webhook |
| `troco-espontaneo-compra` | 30.15 | Compra 20.00 / troco 10.15 | Paga em 3s | Devolve 5.00 ORIGINAL após mais 3s, sem pedido + webhook |

Os tempos contam a partir da criação da cobrança ou da operação indicada. Jobs podem sofrer atraso de processamento; não são garantias de tempo real. Nos casos automáticos, todas as cobranças do catálogo têm validade de 300s, exceto `cob-antes-expirar`. A configuração aplicada contém o comportamento, mas o prazo de validade e a estrutura de saque/troco devem estar **na requisição `/cob`**. Os modelos fornecidos já incluem isso.

## Expirar, remover e concluir

O contrato diferencia status do registro e validade: uma cobrança pode permanecer `ATIVA` mesmo depois de vencer `criacao + expiracao`. O PSP deve impedir o pagamento depois desse prazo. Neste simulador, o payload passa a responder 410; nenhum status `EXPIRADA` é inventado para `/cob`. [Fonte: CobStatus e CobPayload no OpenAPI oficial](https://github.com/bacen/pix-api/blob/2.10.0/openapi.yaml).

O gateway pode alterar a validade de uma cobrança ativa:

```json
PATCH /cob/SEU_TXID
{"calendario":{"expiracao":1}}
```

Esse 1 segundo é contado desde a **criação**, não desde o PATCH. O valor precisa ser positivo. Para remover explicitamente:

```json
PATCH /cob/SEU_TXID
{"status":"REMOVIDA_PELO_USUARIO_RECEBEDOR"}
```

O recebimento conclui a cobrança no PSP. O webhook comunica esse recebimento ao gateway, que atualiza sua própria transação. Expiração e remoção não geram callback de Pix recebido. Callbacks de devolução ocorrem nos estados finais DEVOLVIDO e NAO_REALIZADO. [Fonte: callback da tag Webhook](https://github.com/bacen/pix-api/blob/2.10.0/openapi.yaml).

## Gerar exemplos sem precisar montar os corpos

Aplicar apenas um cenário e criar uma cobrança real de exemplo:

```powershell
./tools/apply-scenarios.ps1 -ScenarioId troco-assincrono -CreateCharges -OutputPath ./.artifacts/troco.json
```

O relatório contém `txid`, location e `pixCopiaECola`. O webhook existente é consultado. Criar todos os exemplos: acrescente `-CreateCharges` ao comando de aplicação do catálogo. Isso gera cobranças novas, inclusive pagamentos e devoluções espontâneas; executar novamente gera novas cobranças.

O script **não solicita as devoluções sugeridas, não executa PATCH do gateway e não paga os casos manuais**. Essas ações ficam disponíveis para sua aplicação testar. O campo `patchGateway`, quando presente no catálogo, é o corpo pronto para enviar por PATCH. `pagamentoManual` é o corpo para POST `/simulator/cob/{txid}/pagar`. Cada item de `devolucoes` contém o id e corpo para PUT `/pix/{e2eid}/devolucao/{id}`; `conclusaoManual` é o PATCH administrativo de conclusão.

Ver a seleção sem Docker, rede ou arquivos de saída:

```powershell
./tools/apply-scenarios.ps1 -DryRun
./tools/apply-scenarios.ps1 -ScenarioId saque-alteravel,troco-alteravel -DryRun
```

Para outros endpoints/credenciais, use `-BaseUrl`, `-Token` e `-PixKey`. O script registra/consulta o webhook dessa chave e os cenários pertencem ao recebedor desse token. Os comandos são executados com o mesmo cliente; ele precisa dos scopes de cobrança, Pix, webhook e simulação usados.

## Cenários personalizados e reaplicação

Os valores deste catálogo são uma convenção local, não valores especiais do Bacen nem códigos fixos no servidor. Continue criando configurações por `POST /simulator/scenarios` conforme o [guia de uso](uso.md). Outra opção é copiar o JSON e passar `-CatalogPath` com seu arquivo.

Reaplicar o catálogo faz upsert dos 20 valores para o recebedor autenticado. Não apaga cenários de outros valores, não cria cobranças sem `-CreateCharges`/`-VerifyWebhook` e não muda snapshots das cobranças já existentes. Configurações personalizadas nos mesmos valores serão substituídas para cobranças futuras.

Webhooks usam entrega pelo menos uma vez. O gateway deve deduplicar `X-PSP-Simulator-Event-ID`. `-VerifyWebhook` confirma o HTTP 2xx da entrega, não que o gateway tenha concluído seu processamento interno.
