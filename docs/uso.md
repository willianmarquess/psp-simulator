# Uso do simulador e cenários

## Acesso local

Subir com `docker compose up --build -d app`. Exemplos abaixo usam curl; no PowerShell use `curl.exe`. Todos os corpos são JSON. Para simplificar a leitura, os exemplos usam shell POSIX; os mesmos JSONs podem ser enviados por Postman ou pelo seu gateway.

| Cliente sintético | Bearer token | Chave Pix |
|---|---|---|
| default | `simulator-dev-token` | `123e4567-e12b-12d1-a456-426655440000` |
| second | `simulator-second-token` | `123e4567-e12b-12d1-a456-426655440001` |

`PSP_CLIENTS` aceita um array JSON de `{receiver, token, keys, scopes}` para substituir esses clientes. Tokens precisam ter pelo menos 16 caracteres, ser únicos e ter os scopes necessários: `cob.read`, `cob.write`, `pix.read`, `pix.write`, `webhook.read`, `webhook.write`, `simulator.write`. Chaves não podem ser compartilhadas entre recebedores distintos. O identificador `receiver` representa um único usuário recebedor; clientes do mesmo usuário devem usar o mesmo identificador.

Os recursos de gestão exigem Bearer. QR/payload e JWKS são públicos mediante token opaco da location. `/healthz`, `/readyz`, `/metrics`, `/docs` e `/openapi/pix.yaml` são operacionais e permanecem acessíveis no perfil local. As portas publicadas pelo Compose ficam em `127.0.0.1`.

## 1. Cadastrar o destino do gateway

O destino precisa estar em `PSP_WEBHOOK_ALLOWED_HOSTS`. Para um gateway rodando na máquina host e o PSP no Docker:

```text
PSP_WEBHOOK_ALLOWED_HOSTS=host.docker.internal
PSP_WEBHOOK_ALLOW_HTTP=true
```

Configure essas variáveis antes de subir/recriar o serviço. HTTP só é aceito quando explicitamente habilitado; por padrão do binário, HTTPS é exigido. O Compose habilita HTTP para a rede de testes local. Não são aceitos redirects ou hosts fora da lista; proxies e endereços link-local são bloqueados no envio.

```sh
curl -X PUT http://localhost:8080/webhook/123e4567-e12b-12d1-a456-426655440000 \
  -H 'Authorization: Bearer simulator-dev-token' -H 'Content-Type: application/json' \
  -d '{"webhookUrl":"http://host.docker.internal:9000/psp"}'
```

O callback será `POST http://host.docker.internal:9000/psp/pix`, com `{"pix":[...]}`. Ele ocorre após recebimento vinculado a txid e quando devoluções desses Pix atingem `DEVOLVIDO` ou `NAO_REALIZADO`. Pix sem txid não gera callback, conforme a especificação.

Consulta: `GET /webhook/{chave}`. Listagem: `GET /webhook`, com período opcional e paginação. Exclusão: `DELETE /webhook/{chave}`. O campo CNPJ de retorno é sintético no perfil local.

## 2. Criar um cenário por valor

Para começar com valores já definidos, use o [catálogo de 20 cenários prontos](cenarios-prontos.md), com script de aplicação, modelos de cobrança e verificação de entrega do webhook. A configuração personalizada continua disponível pela rota abaixo.

```sh
curl -X POST http://localhost:8080/simulator/scenarios \
  -H 'Authorization: Bearer simulator-dev-token' -H 'Content-Type: application/json' \
  -d '{"nome":"Pagamento e devolução automáticos","valor":"10.01","pagamentoAposSegundos":3,"devolucaoModo":"ASSINCRONO","devolucaoAposSegundos":2}'
```

Depois, qualquer cobrança nova desse recebedor com total sugerido de **10.01** recebe uma cópia desse cenário. O total é compra + saque/troco, quando houver. A associação é por valor exato em centavos, sem códigos mágicos pré-reservados. POST novamente com o mesmo valor substitui a configuração para cobranças futuras; as anteriores mantêm seu snapshot.

| Campo | Efeito |
|---|---|
| `nome`, `valor` | Identificação e valor total que dispara o cenário |
| `pagamentoAposSegundos` | Paga automaticamente após o prazo; zero permite processamento imediato pelo worker |
| `pagamentoAntesExpirarSegundos` | Alternativa ao anterior: paga N segundos antes da expiração original |
| `devolucaoModo` | `MANUAL` (padrão), `SINCRONO` ou `ASSINCRONO` |
| `devolucaoAposSegundos` | Prazo para concluir a devolução no modo assíncrono |
| `devolucaoResultado` | `DEVOLVIDO` (padrão) ou `NAO_REALIZADO` |
| `devolucaoEspontanea` | `{aposSegundos, valor, natureza}`: origina devolução depois do pagamento, sem requisição do gateway |

Não combine os dois prazos de pagamento. Um pagamento agendado fora da validade da cobrança é rejeitado na criação. Prazos são limitados a sete dias. O agendamento usa a expiração na criação; editar depois a expiração não recalcula o job. Não há garantia de tempo real: com a aplicação indisponível, o job é retomado; se a cobrança tiver expirado, ele falha e não cria pagamento inválido.

Exemplo próximo da expiração:

```json
{"nome":"Pagar antes de expirar","valor":"10.02","pagamentoAntesExpirarSegundos":2,"devolucaoModo":"SINCRONO"}
```

Exemplo de devolução espontânea:

```json
{"nome":"Devolução externa","valor":"10.03","pagamentoAposSegundos":1,"devolucaoEspontanea":{"aposSegundos":5,"valor":"1.00","natureza":"ORIGINAL"}}
```

O gateway recebe primeiro o Pix e depois a devolução finalizada pelo webhook. A devolução também passa a existir em `GET /pix/{e2eid}/devolucao/spontaneous`. `RETIRADA` é a natureza para devolver saque ou troco. Os limites por componente continuam sendo aplicados.

Listar cenários: `GET /simulator/scenarios` (até 1.000). Excluir: `DELETE /simulator/scenarios/{id}`. Excluir não altera cobranças nem jobs já associados. Acompanhar execução: `GET /simulator/jobs` (100 mais recentes), com status `PENDING`, `DONE` ou `FAILED`, tipo, prazo, tentativas e último erro. Todas essas rotas exigem `simulator.write` e respeitam o recebedor autenticado.

## 3. Criar a cobrança no contrato Bacen

```sh
curl -X POST http://localhost:8080/cob \
  -H 'Authorization: Bearer simulator-dev-token' -H 'Content-Type: application/json' \
  -d '{"calendario":{"expiracao":60},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.01"}}'
```

A resposta inclui txid, location e `pixCopiaECola`. O payload da location é JWS compacto `application/jose`; a chave pública está em `/qr-jwks`. O certificado é temporário e de teste, não aceito pelo Pix real.

Para Pix Saque, use original `0.00`, modalidade original fixa e `retirada.saque`. Para Troco, use compra positiva fixa e `retirada.troco`. O valor da retirada pode ser fixo ou alterável. Os grupos são mutuamente exclusivos. Consulte os exemplos em `integration/business_test.go`.

## 4. Acionar manualmente

Sem cenário, pagamento e conclusão de devolução são manuais.

```sh
curl -X POST http://localhost:8080/simulator/cob/SEU_TXID/pagar \
  -H 'Authorization: Bearer simulator-dev-token'
```

Essa conveniência usa valores da cobrança e gera um e2eid. Para pagamento alterável, envie `{"valor":"12.00"}`. Para retirada alterável, pode enviar `{"retirada":"5.00"}`; o simulador soma à compra. Para retries determinísticos, forneça `endToEndId` de 32 caracteres alfanuméricos. Um segundo pagamento distinto para uma cobrança concluída é rejeitado.

Para controle completo ou Pix sem cobrança:

```json
POST /simulator/pix
{"endToEndId":"0123456789abcdef0123456789abcdef","txid":"SEU_TXID","valor":"10.01"}
```

`chave` é opcional e assume a primeira chave do cliente. `cpf`/`cnpj` representam o pagador para filtros. `horario` permite um instante passado para testar, por exemplo, a janela de devolução; para cobranças, precisa respeitar criação e validade. Repetir o mesmo evento e2eid com o mesmo conteúdo não duplica o recebimento.

## 5. Solicitar devolução

```sh
curl -X PUT http://localhost:8080/pix/SEU_E2EID/devolucao/minhaDevolucao \
  -H 'Authorization: Bearer simulator-dev-token' -H 'Content-Type: application/json' \
  -d '{"valor":"1.00","natureza":"ORIGINAL"}'
```

Sem cenário ou com modo `MANUAL`, retorna `EM_PROCESSAMENTO` e reserva saldo. Com `SINCRONO`, já retorna o estado final configurado. Com `ASSINCRONO`, retorna `EM_PROCESSAMENTO`; o worker conclui e cria o callback depois do prazo.

Conclusão manual:

```json
PATCH /simulator/pix/SEU_E2EID/devolucao/minhaDevolucao
{"status":"DEVOLVIDO"}
```

Também aceita `NAO_REALIZADO`, liberando a reserva. Estado final não pode ser trocado por outro. Repetir uma solicitação igual recupera o resultado atual; reusar o id com conteúdo diferente falha. São aplicados saldo por natureza, concorrência e janela de 90 dias desde o recebimento, conforme o contrato fixado.

## Entrega dos callbacks

Evento e alteração de negócio são gravados na mesma transação. Jobs usam lease de 30 segundos e tentativas com deadline de 10 segundos. Há workers separados para ações de negócio e callbacks, impedindo que a espera de um webhook bloqueie o agendamento de pagamentos. Réplicas podem executar jobs distintos com SKIP LOCKED. Webhook tem timeout de quatro segundos, até oito tentativas e espera exponencial limitada a 64 segundos.

A entrega é **pelo menos uma vez**: o gateway deve deduplicar por `X-PSP-Simulator-Event-ID`, que permanece igual no retry. Um crash após o gateway aceitar, antes do acknowledgement do job, pode repetir a entrega. A URL e o corpo são snapshots do evento; remover ou trocar o cadastro só afeta eventos futuros. Jobs `FAILED` ficam visíveis; ainda não existe rota de reprocessamento manual.
