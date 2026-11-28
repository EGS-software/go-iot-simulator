# Arquitetura do Sistema

Este documento descreve a arquitetura, o fluxo de dados, o modelo de concorrência e as principais decisões arquiteturais do **Go IoT Simulator**.

## 1. Problema e Objetivo

Sistemas de monitoramento IoT normalmente envolvem múltiplas camadas: dispositivos coletando telemetria em intervalos independentes, um gateway/API para ingestão confiável, armazenamento persistente e uma interface de visualização. Em ambientes de desenvolvimento, estudo ou prototipagem, configurar hardware físico ou simuladores externos pesados adiciona fricção desnecessária.

O objetivo deste projeto é fornecer um **ecossistema IoT completo de ponta a ponta em Go puro**, sem simuladores prontos nem frameworks externos, demonstrando de forma limpa e minimalista:

- Geração concorrente de telemetria realista para múltiplos sensores independentes (`simulator/`);
- Ingestão HTTP com validação de payload e persistência local em SQLite (`server/main.go`);
- Visualização em tempo real no navegador sem problemas de CORS (`server/index.html`);
- Compartilhamento explícito dos contratos de dados em um pacote dedicado (`struct/`).

## 2. Fluxo de Dados

O diagrama abaixo ilustra o percurso completo de cada leitura desde a geração nas goroutines do simulador até a renderização no dashboard:

```mermaid
flowchart LR
    subgraph SIM["Simulador (simulator/main.go)"]
        G1["Goroutine T010 (Temperatura)"]
        G2["Goroutine U010 (Umidade)"]
        G3["Goroutine L010 (Luminosidade)"]
        G4["Goroutine M010 (Movimento)"]
    end

    subgraph SRV["Servidor Go (server/main.go)"]
        POST["POST /api/sensor/data"]
        GET["GET /api/sensor/data"]
        HTML["GET / (server/index.html)"]
    end

    DB[("SQLite (sensors.db)\nTabela: readings")]
    DASH["Dashboard Web\n(Chart.js + Polling 2s)"]

    G1 -->|"HTTP POST (JSON)"| POST
    G2 -->|"HTTP POST (JSON)"| POST
    G3 -->|"HTTP POST (JSON)"| POST
    G4 -->|"HTTP POST (JSON)"| POST

    POST -->|"INSERT (WAL + 1 conn)"| DB
    DB -->|"SELECT últimas 100"| GET
    HTML -->|"Serve HTML/CSS/JS"| DASH
    DASH -->|"HTTP GET a cada 2s"| GET
    GET -->|"JSON (mais recente -> mais antiga)"| DASH
```

## 3. Organização dos Componentes

- **`struct/` (`package structs`)**: concentra as structs do projeto em arquivos individuais (`sensor_config.go`, `sensor_reading.go`, `sensor_input.go` e `reading.go`), separando claramente os contratos de envio, validação de entrada e resposta da API.
- **`simulator/main.go`**: executa os 4 sensores de forma independente e realiza requisições HTTP `POST` para `http://localhost:8080/api/sensor/data` usando um `http.Client` compartilhado com timeout de 5 segundos.
- **`server/main.go`**: inicializa o banco `sensors.db` (criando automaticamente a tabela `readings`), registra as rotas HTTP na porta `:8080` com `ReadHeaderTimeout` de 5 segundos e também implementa *graceful shutdown* (`srv.Shutdown` com timeout de 5 segundos).
- **`server/index.html`**: aplicação front-end em arquivo único que faz polling em `/api/sensor/data` a cada 2 segundos para atualizar os 4 cards, o gráfico temporal em Chart.js (com eixos Y independentes) e a tabela de leituras recentes.

## 4. Modelo de Concorrência no Simulador

O simulador foi projetado para refletir o comportamento assíncrono de dispositivos IoT reais:

1. **Isolamento por goroutine e `time.Ticker`**:
   - Para cada item de `[]structs.SensorConfig`, `main()` incrementa o `sync.WaitGroup` e dispara uma goroutine dedicada executando `runSensor(ctx, client, cfg)`.
   - Cada goroutine cria seu próprio `time.NewTicker(cfg.Interval)` (`2s` para `T010` e `M010`, `2.5s` para `U010` e `3s` para `L010`), com `defer ticker.Stop()` garantindo a liberação dos recursos do timer.
   - Uma primeira leitura é emitida imediatamente na inicialização; em seguida, o loop aguarda eventos em `select { case <-ctx.Done(): ... case <-ticker.C: ... }`.

2. **Geração de valores**:
   - **Sensores contínuos (`T010`, `U010`, `L010`)**: iniciam no ponto médio `(Min + Max) / 2` e evoluem por caminhada aleatória suave limitada por `MaxStep` dentro de `[Min, Max]`, arredondada para 1 casa decimal.
   - **Sensor binário (`M010`, `Binary: true`)**: emite `1` com 30% de probabilidade e `0` com 70%.

3. **Controle de ciclo de vida e *graceful shutdown***:
   - `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)` cria um contexto raiz cancelado automaticamente ao receber `Ctrl+C` (`SIGINT`) ou `SIGTERM`.
   - O mesmo `ctx` é propagado para `http.NewRequestWithContext` em `sendReading`, cancelando requisições HTTP em andamento durante o desligamento e suprimindo logs falsos de erro de rede quando `ctx.Err() != nil`.
   - Após `<-ctx.Done()`, a goroutine principal chama `wg.Wait()`, garantindo que todas as goroutines dos sensores finalizem seus `defer` antes do processo encerrar.

## 5. Persistência e Acesso Concorrente ao SQLite

Como 4 goroutines enviam leituras simultaneamente enquanto o dashboard realiza consultas periódicas, `initDB` aplica três configurações essenciais no SQLite:

- `db.SetMaxOpenConns(1)`: serializa o acesso através de uma única conexão no pool `database/sql`, eliminando contenção de escrita (`SQLITE_BUSY`).
- `PRAGMA journal_mode = WAL`: ativa o modo *Write-Ahead Logging* para melhor desempenho e durabilidade.
- `PRAGMA busy_timeout = 5000`: aguarda até 5 segundos caso o arquivo de banco esteja momentaneamente bloqueado por outro processo.

## 6. Decisões Arquiteturais (ADRs Resumidos)

### ADR-01: Go puro (`net/http` do Go 1.22+) em vez de frameworks externos
- **Decisão**: utilizar apenas `net/http` da biblioteca padrão com roteamento por método e correspondência exata (`POST /api/sensor/data`, `GET /api/sensor/data`, `GET /{$}`).
- **Justificativa**: desde o Go 1.22, o `http.ServeMux` suporta nativamente verbos HTTP e restrição de rota raiz (`/{$}`). Para uma API enxuta com 3 endpoints, evitar frameworks como Gin ou Echo reduz dependências, simplifica a manutenção e mantém o comportamento 100% idiomaticamente Go.

### ADR-02: Driver `modernc.org/sqlite` (zero CGO)
- **Decisão**: adotar `modernc.org/sqlite` integrado via `database/sql` em vez de drivers baseados em CGO (como `mattn/go-sqlite3`).
- **Justificativa**: elimina a necessidade de compilador C (`gcc`/`clang`) no ambiente de desenvolvimento ou CI, facilita builds reproduzíveis e garante portabilidade entre macOS, Linux e Windows com `CGO_ENABLED=0`.

### ADR-03: Servir `server/index.html` diretamente pelo backend
- **Decisão**: expor o dashboard na rota `GET /{$}` do próprio servidor Go (`http.ServeFile`), com resolução compatível tanto ao executar `go run ./server` na raiz quanto `go run .` dentro de `server/`.
- **Justificativa**: como a página HTML e a API `/api/sensor/data` compartilham a mesma origem (`http://localhost:8080`), elimina-se a necessidade de cabeçalhos CORS, servidor de arquivos separado ou pipeline de build front-end, simplificando execução e deploy.

### ADR-04: Não persistir o campo `type` no SQLite
- **Decisão**: aceitar o campo `type` no payload JSON de entrada (`structs.SensorInput`), mas persistir na tabela `readings` apenas `id`, `sensor_id`, `value` e `timestamp`.
- **Justificativa**: atende diretamente ao modelo de dados enxuto especificado para o sistema e evita redundância de strings repetidas a cada leitura. A identificação semântica do sensor (nome, unidade, cor e formatação especial para `M010`) é resolvida de forma determinística pelo `sensor_id` no dashboard.
