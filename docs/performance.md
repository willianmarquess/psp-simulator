# Teste de performance

Veja o [relatório executado em 06/12/2026](relatorio-performance-2026-12-06.md), com as 18 etapas e a confirmação em base nova.

Requer PowerShell 7 e Docker com ao menos 7 GiB disponíveis na VM. Na raiz do repositório:

```powershell
./tools/run-performance.ps1
```

O script cria um projeto Docker e um volume exclusivos. PSP: 2 CPUs/1 GiB; PostgreSQL 17: 4 CPUs/4 GiB, `shared_buffers=1GB`, pool da aplicação 64/16. Mantém `fsync` e `synchronous_commit` ligados. Não publica portas, não altera a base de desenvolvimento e remove seus containers ao terminar, preservando o volume. Não execute simultaneamente com outra carga relevante se quiser comparar resultados.

O k6 emite carga constante em etapas de 30 segundos, após aquecimento. A criação mede `POST /cob`. O fluxo completo cria cobrança, simula pagamento, consulta Pix, solicita devolução, conclui devolução e consulta cobrança: seis requisições e dois webhooks reais enviados ao receptor do teste. Cada execução começa sem o catálogo de cenários para evitar pagamentos automáticos interferindo na medição.

TPS significa transações completas por segundo; no fluxo completo, seis chamadas HTTP compõem uma transação. O script também registra requisições/s, erros, iterações descartadas pelo gerador, P10/P25/P50/P75/P90/P95/P99/P99,9/máximo, CPU/memória, filas de jobs, atrasos dos callbacks, cache e WAL do PostgreSQL. O tempo efetivo inclui a conclusão das chamadas iniciadas na janela. Callback mede do horário do evento no payload até a aceitação pelo receptor.

Resultados em `.artifacts/performance/<projeto>/report.md`, com `results.csv`, `results.json`, JSON completo do k6 por etapa, logs e snapshots do banco. Os artefatos são ignorados pelo Git. O relatório indica se todas as etapas terminaram. Para regenerá-lo:

```powershell
./tools/performance/report.ps1 -Directory .artifacts/performance/NOME-DO-PROJETO
```

Personalizar a carga ou confirmar uma faixa por mais tempo:

```powershell
./tools/run-performance.ps1 -CreateRates 100,250,500 -LifecycleRates 10,25,50 -Seconds 60
```

Critério exploratório padrão: pelo menos 99% da carga iniciada, até 0,1% de erros e P99 HTTP até 500 ms. No fluxo, P99 até 1.500 ms e P99 webhook até 5.000 ms, entrega dos eventos, nenhum novo job falho e fila drenada em até 60 s. Os limites são parâmetros, não um SLA do produto. Se a fila não drenar, o script interrompe o aumento da carga. Leia também a fila no fim da emissão: o dreno posterior pode esconder processamento assíncrono mais lento que a entrada.

`-KeepRunning` preserva os containers para investigação. Use o nome impresso para encerrá-los sem apagar o volume:

```powershell
docker compose -f compose.performance.yaml -p NOME-DO-PROJETO down
```

O ambiente usa HTTP e credenciais locais. Não mede TLS/mTLS, obtenção do QR/JWS, listagens, saque/troco, falhas de rede ou longa duração. Os limites do PostgreSQL aumentam sua folga, mas não provam ausência de gargalo no banco: examine esperas, WAL e consultas junto com a CPU. Carga em máquina compartilhada e etapas curtas servem para encontrar uma faixa inicial; capacidade sustentada exige confirmação mais longa e ambiente dedicado.
