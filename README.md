# PSP Simulator

Simulador local de PSP em Go, Fiber e PostgreSQL 17. Implementa cobrança imediata, Pix recebidos, devoluções, QR dinâmico, webhooks e cenários por valor. Contrato de referência: API Pix Bacen 2.10.0.

```powershell
docker compose up --build -d app
```

API: `http://localhost:8080`. Credencial local padrão: `Authorization: Bearer simulator-dev-token`. Chave sintética: `123e4567-e12b-12d1-a456-426655440000`.

Veja o [guia de uso e cenários](docs/uso.md) para configurar pagamento automático, devolução síncrona/assíncrona e devolução espontânea com webhook. [Arquitetura e limitações](docs/implementacao.md), [fontes oficiais](docs/fontes-bacen.md) e [roadmap](docs/roadmap.md) registram o estado e os próximos passos.

Para integrar com exemplos prontos, veja a [tabela dos 20 cenários](docs/cenarios-prontos.md). Aplicar o catálogo, cadastrar o destino e verificar uma entrega real:

```powershell
./tools/apply-scenarios.ps1 -StartDocker -WebhookUrl http://host.docker.internal:9000/psp -VerifyWebhook
```

## Verificações

Performance com PSP limitado a 2 CPUs/1 GiB e PostgreSQL a 4 CPUs/4 GiB: `./tools/run-performance.ps1`. Consulte o [guia de performance](docs/performance.md) para métricas, cenários, critérios e resultados gerados.

```powershell
go test -mod=readonly -count=1 ./...
go vet ./...
$env:PSP_HTTP_PORT='18080'
$env:PSP_POSTGRES_PORT='15432'
docker compose -p psp-simulator-test --profile test up --build --abort-on-container-exit --exit-code-from integration
./tools/test-restart.ps1 -ProjectName psp-simulator-test -BaseUrl http://localhost:18080
docker compose -p psp-simulator-test down
```

O teste local pula integração sem URL. A etapa Docker exige as URLs e executa HTTP real contra aplicação, PostgreSQL e receptor de webhook. O `down` preserva o volume.

Este é um ambiente de simulação: credenciais estáticas, certificado QR de teste e HTTP local não equivalem a OAuth/mTLS ou homologação Bacen. Perfis fora de `development`, `docker` e `test` são recusados.
