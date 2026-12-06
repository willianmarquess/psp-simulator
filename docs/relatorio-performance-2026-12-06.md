# Relatório de performance — 6 de dezembro de 2026

Foram executadas 18 etapas medidas, além de aquecimentos e validação curta, com k6 e HTTP real em Docker. O controle de 60 segundos aprovou os alvos de **500 criações/s** e **25 fluxos completos/s**. A faixa de 50 fluxos/s não se confirmou: houve acúmulo e atraso dos webhooks. O pico observado de 2.195,31 TPS de criação foi estresse e não atendeu ao critério de estabilidade.

## Ambiente e metodologia

PSP Go: limite efetivamente inspecionado de 2 CPUs e 1 GiB, GOMAXPROCS=2, GOMEMLIMIT=850 MiB, pool PostgreSQL 64/16 e log warn. PostgreSQL 17: 4 CPUs, 4 GiB, shared_buffers=1 GiB, effective_cache_size=3 GiB, fsync e synchronous_commit habilitados. k6 1.0.0: 4 CPUs/1,5 GiB, até 512 VUs; receptor local: 1 CPU/128 MiB. Docker Desktop/WSL2: 20 CPUs lógicas e 7,57 GiB disponíveis na VM. Outros containers do usuário permaneceram em execução.

Cada bateria usou uma base nova e acumulou dados entre suas etapas. A bateria inicial emitiu carga por 30 s por etapa; confirmação e controle, por 60 s. A criação corresponde a POST /cob. O fluxo completo faz seis chamadas: criação, pagamento simulado, consulta Pix, solicitação de devolução, conclusão simulada e consulta da cobrança. Cada fluxo completo gera dois callbacks reais, recebidos pelo sink do teste.

Critério exploratório: iniciar pelo menos 99% da carga oferecida, erros até 0,1%, P99 HTTP até 500 ms e nenhum OOM. No fluxo: P99 completo até 1.500 ms, P99 callback até 5.000 ms, entrega dos eventos, nenhum novo job falho e fila drenada em até 60 s. Isso não é um SLA. TPS abaixo é a taxa de transações concluídas sobre o tempo total medido pelo k6, incluindo inicialização e término; não é apenas concluídas dividido pela janela de emissão. Carga descartada não entra no percentual de erros HTTP.

## Todas as etapas

Percentis desta tabela são de requisições HTTP, em milissegundos. O CSV de cada bateria também contém P10, P25, P75, P90, P99,9, máximo, fila, recursos e percentis do fluxo. O JSON k6 contém os percentis separados por operação.

| Bateria | Fase | Emissão s | Alvo TPS | TPS completos | HTTP req/s | Carga iniciada % | Descartadas | Erros % | P50 ms | P95 ms | P99 ms | Critério |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| main | create-100 | 30 | 100 | 95.13 | 95.13 | 100.03 | 0 | 0.00 | 3.48 | 4.46 | 6.24 | Passou |
| main | create-250 | 30 | 250 | 237.55 | 237.55 | 100.00 | 0 | 0.00 | 2.67 | 52.40 | 91.18 | Passou |
| main | create-500 | 30 | 500 | 473.33 | 473.33 | 99.42 | 88 | 0.00 | 2.22 | 85.92 | 329.95 | Passou |
| main | create-1000 | 30 | 1000 | 936.86 | 936.86 | 98.81 | 359 | 0.00 | 22.78 | 249.59 | 400.82 | Fora |
| main | create-1500 | 30 | 1500 | 1420.53 | 1420.53 | 99.51 | 220 | 0.00 | 3.06 | 89.59 | 149.83 | Passou |
| main | lifecycle-10 | 30 | 10 | 9.51 | 57.09 | 100.00 | 0 | 0.00 | 3.80 | 6.36 | 8.80 | Passou |
| main | lifecycle-25 | 30 | 25 | 23.80 | 142.80 | 100.13 | 0 | 0.00 | 3.18 | 5.59 | 6.57 | Passou |
| main | lifecycle-50 | 30 | 50 | 47.55 | 285.29 | 100.07 | 0 | 0.00 | 2.82 | 4.48 | 6.17 | Passou |
| main | lifecycle-100 | 30 | 100 | 94.86 | 569.15 | 100.03 | 0 | 0.00 | 3.02 | 59.35 | 73.21 | Fora |
| main | lifecycle-200 | 30 | 200 | 185.66 | 1113.95 | 97.57 | 147 | 0.00 | 14.74 | 197.13 | 365.76 | Fora |
| confirm | create-1500 | 60 | 1500 | 1057.46 | 1057.46 | 74.57 | 22884 | 0.00 | 3.25 | 1192.02 | 1845.79 | Fora |
| confirm | create-3000 | 60 | 3000 | 2195.31 | 2195.31 | 77.33 | 40797 | 0.00 | 54.42 | 500.13 | 805.34 | Fora |
| confirm | create-5000 | 60 | 5000 | 1056.76 | 1056.76 | 22.35 | 232962 | 0.00 | 378.32 | 1105.41 | 1925.22 | Fora |
| confirm | lifecycle-50 | 60 | 50 | 47.56 | 285.39 | 100.03 | 0 | 0.00 | 4.29 | 64.91 | 201.96 | Fora |
| confirm | lifecycle-75 | 60 | 75 | 71.27 | 427.60 | 100.00 | 0 | 0.00 | 5.47 | 62.88 | 146.77 | Fora |
| control | create-500 | 60 | 500 | 473.11 | 473.11 | 99.54 | 140 | 0.00 | 27.07 | 187.99 | 401.10 | Passou |
| control | lifecycle-25 | 60 | 25 | 23.76 | 142.55 | 100.00 | 0 | 0.00 | 3.31 | 6.36 | 12.37 | Passou |
| control | lifecycle-50 | 60 | 50 | 47.38 | 284.26 | 99.83 | 6 | 0.00 | 3.81 | 100.02 | 483.91 | Fora |

## Fluxos e webhooks

| Bateria | Fase | P99 fluxo ms | Eventos aceitos/esperados dos completos | P99 callback ms | Jobs pendentes no fim | Após dreno | Dreno s |
|---|---|---:|---:|---:|---:|---:|---:|
| main | lifecycle-10 | 180.94 | 600/600 | 137.04 | 0 | 0 | 0.25 |
| main | lifecycle-25 | 28.50 | 1502/1502 | 236.76 | 0 | 0 | 0.24 |
| main | lifecycle-50 | 33.00 | 3002/3002 | 172.11 | 0 | 0 | 0.21 |
| main | lifecycle-100 | 313.00 | 6002/6002 | 9038.86 | 1400 | 0 | 5.27 |
| main | lifecycle-200 | 1545.47 | 11322/11708 | 53131.58 | 9333 | 402 | 60.00 |
| confirm | lifecycle-50 | 787.00 | 6002/6002 | 29562.00 | 2177 | 0 | 28.07 |
| confirm | lifecycle-75 | 611.05 | 9000/9000 | 61890.39 | 5799 | 61 | 60.97 |
| control | lifecycle-25 | 35.00 | 3000/3000 | 173.53 | 0 | 0 | 0.25 |
| control | lifecycle-50 | 2358.14 | 5990/5990 | 23036.00 | 1232 | 0 | 6.77 |

O P99 callback mede do horário do evento no payload até sua aceitação pelo receptor. Se ainda havia eventos não aceitos, o percentil cobre somente os já recebidos e subestima os restantes. Snapshots do banco e do sink são sequenciais: uma contagem de jobs pendentes pode preceder a aceitação final dos eventos ou seu acknowledgement no banco. Os volumes foram preservados; os containers foram encerrados após a coleta. No main/200, a coleta terminou com entrega parcial e 402 jobs ainda pendentes no snapshot de dreno.

## Interpretação e próximos ajustes

- Foram concluídas 426459 transações nas etapas medidas, sem erros de transação observados, novos jobs marcados FAILED ou OOM kills. Isso não inclui carga descartada, que aparece explicitamente na tabela.
- O controle confirmou 500 criações/s oferecidas, 473,11 TPS completos, P50 27,07 ms, P95 187,99 ms e P99 401,10 ms. Houve 140 iterações descartadas, com 99,54% da carga iniciada; passou no critério, que admite até 1% não iniciada.
- Para integração com pagamento, devolução e callbacks, a faixa conservadora observada foi 25 fluxos/s oferecidos: 23,76 TPS completos, 142,55 HTTP req/s, P99 do fluxo 35 ms e P99 callback 173,53 ms, com 3.000 eventos aceitos e fila vazia.
- 50 fluxos/s passou na amostra inicial de 30 s, mas falhou nas duas de 60 s. No controle, todos os 5.990 eventos chegaram, porém o P99 callback atingiu 23,04 s e o fluxo 2,36 s. Não considerar 50/s uma faixa sustentada validada.
- Em 100 e 200 fluxos/s, a bateria inicial acumulou fila. Em 200/s, o P99 callback dos eventos aceitos foi 53,13 s. Ausência de erro HTTP não significa entrega rápida dos callbacks.
- CPU e memória adicionais no PostgreSQL não eliminaram sua participação no limite. Foram observadas esperas WalSync e WALWrite, inclusive uma amostra com 63 conexões em WALWrite e outra em WalSync. O controle de criação acumulou 52,15 s de wal_sync_time durante a etapa. Cache hit alto não elimina o custo de persistência do WAL. A CPU média abaixo da cota, sozinha, não prova que o banco deixou de limitar.
- O maior pico amostrado de memória do PSP foi 73,54 MiB, e do PostgreSQL 1.152 MiB, segundo docker stats, que desconta cache. O gerador atingiu pico amostrado de 38,36% de sua cota de quatro CPUs. Os arquivos cgroup guardam contadores de throttling e memory.peak bruto; amostragem não mede todos os picos instantâneos.
- O código atual entrega webhooks serialmente em um worker por réplica e cria um transporte HTTP por envio. Os próximos experimentos recomendados são medir paralelismo limitado de callbacks, reutilização segura do transporte preservando proteção SSRF, custo de claim/ack e esperas de WAL em armazenamento dedicado. Não foram feitas otimizações na aplicação nesta tarefa; os resultados descrevem a implementação atual.
- São testes locais curtos em host compartilhado, sem TLS/mTLS, leitura de QR/JWS, listagens, saque/troco ou falhas de rede. Não foi determinada capacidade máxima sustentada. A diferença entre a bateria inicial e as confirmações impede usar os picos como garantia de produção.

## Reprodução e evidências

Ver [guia de performance](performance.md). Comandos executados:

```powershell
./tools/run-performance.ps1 -ProjectName psp-perf-main-20261206
./tools/run-performance.ps1 -ProjectName psp-perf-confirm-20261206 -CreateRates 1500,3000,5000 -LifecycleRates 50,75 -Seconds 60
./tools/run-performance.ps1 -ProjectName psp-perf-control-20261206 -CreateRates 500 -LifecycleRates 25,50 -Seconds 60
```

Use novos nomes ao repetir: os diretórios usados são protegidos contra sobrescrita. Cada diretório abaixo contém report.md, results.csv, results.json, recursos, esperas PG, snapshots e logs completos. São artefatos locais ignorados pelo Git:

- [main](../.artifacts/performance/psp-perf-main-20261206/report.md)
- [confirm](../.artifacts/performance/psp-perf-confirm-20261206/report.md)
- [control](../.artifacts/performance/psp-perf-control-20261206/report.md)

A instrumentação foi validada com execução curta de criação/fluxo/webhooks, parser PowerShell sem erros e go test/go vet do receptor. Todos os processos de teste foram encerrados; os quatro containers projectidle permaneceram em execução.