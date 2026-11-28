# Go IoT Simulator

Sistema completo, minimalista e em **Go puro** para simulação, ingestão, persistência e monitoramento em tempo real de sensores IoT.

## Visão Geral

O projeto é dividido em três componentes principais dentro de um único módulo Go:

1. **Simulador de Sensores (`simulator/`)**: gera leituras concorrentes para 4 sensores independentes (1 goroutine e 1 `time.Ticker` por sensor) e envia os dados via HTTP `POST`.
2. **Servidor API + SQLite (`server/main.go`)**: servidor HTTP em Go puro (`net/http`), sem frameworks externos, com persistência em SQLite usando `modernc.org/sqlite` (Go puro, sem necessidade de CGO).
3. **Dashboard Web (`server/index.html`)**: interface responsiva em modo escuro servida diretamente pelo backend, com cards de resumo, gráfico temporal em **Chart.js** e tabela de leituras atualizada a cada 2 segundos.

## Tecnologias Utilizadas

- **Go** (biblioteca padrão `net/http`, `database/sql`, `sync`, `os/signal`)
- **SQLite** via [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (sem CGO)
- **HTML5, CSS3 e JavaScript puro**
- **Chart.js** (via CDN)

## Estrutura do Projeto

```text
.
├── go.mod
├── go.sum
├── struct/
│   ├── reading.go          # Struct Reading (retorno da API / banco)
│   ├── sensor_config.go    # Struct SensorConfig (configuração dos sensores)
│   ├── sensor_input.go     # Struct SensorInput (payload recebido no POST)
│   └── sensor_reading.go   # Struct SensorReading (payload enviado pelo simulador)
├── simulator/
│   └── main.go             # Simulador concorrente dos sensores IoT
└── server/
    ├── main.go             # API REST, SQLite e servidor do dashboard
    └── index.html          # Dashboard web em tempo real
```

> **Observação:** Como `struct` é uma palavra reservada em Go, o diretório se chama `struct/` enquanto o pacote declarado nos arquivos internos é `package structs`.

## Sensores Simulados

| Sensor ID | Tipo (`type`) | Descrição | Faixa de Valores | Intervalo |
| :--- | :--- | :--- | :--- | :--- |
| `T010` | `temperature` | Temperatura | `18.0` a `32.0` °C | 2,0 s |
| `U010` | `humidity` | Umidade | `30.0` a `85.0` % | 2,5 s |
| `L010` | `luminosity` | Luminosidade | `0.0` a `1000.0` lx | 3,0 s |
| `M010` | `motion` | Movimento | `0` (sem movimento) ou `1` (detectado) | 2,0 s |

## Pré-requisitos

- **Go 1.22+** instalado (o projeto utiliza o roteamento por método HTTP introduzido na biblioteca padrão do Go 1.22).

## Como Executar

### 1. Instalar dependências

```bash
go mod tidy
```

### 2. Iniciar o servidor (API + Dashboard)

Em um terminal, execute:

```bash
go run ./server
```

O servidor será iniciado em `http://localhost:8080` e criará automaticamente o arquivo `sensors.db` com a tabela `readings`.

### 3. Iniciar o simulador de sensores

Em um segundo terminal, execute:

```bash
go run ./simulator
```

O simulador exibirá no terminal os logs de envio de cada sensor (ou eventuais erros de comunicação). Para encerrar o simulador ou o servidor de forma limpa (*graceful shutdown*), pressione **`Ctrl+C`**.

### 4. Acessar o Dashboard

Abra o navegador em:

```text
http://localhost:8080
```

O dashboard realiza polling automático em `/api/sensor/data` a cada **2 segundos**, exibindo:

- **4 cards no topo** com a última leitura de cada sensor (`Detected` / `No motion` para o sensor `M010`);
- **Gráfico de evolução temporal** com Chart.js e legenda interativa para alternar sensores;
- **Tabela de histórico** com as últimas leituras recebidas, valores formatados e data/hora local.

## Endpoints da API

| Método | Rota | Descrição |
| :--- | :--- | :--- |
| `GET` | `/` | Serve o dashboard (`server/index.html`) diretamente, evitando problemas de CORS. |
| `POST` | `/api/sensor/data` | Valida o JSON recebido, salva a leitura no SQLite e retorna `201 Created`. |
| `GET` | `/api/sensor/data` | Retorna em JSON as últimas **100 leituras**, ordenadas da mais recente para a mais antiga. |

### Exemplo de Payload (`POST /api/sensor/data`)

```json
{
  "sensorId": "T010",
  "type": "temperature",
  "value": 23.5,
  "timestamp": "2025-01-18T14:32:55Z"
}
```

- O campo `timestamp` deve estar no padrão **ISO 8601 (`RFC3339`) em UTC**.
- Caso algum campo obrigatório esteja ausente ou inválido, a API retorna `400 Bad Request`.

### Exemplo de Resposta (`GET /api/sensor/data`)

```json
[
  {
    "id": 12,
    "sensorId": "T010",
    "value": 23.5,
    "timestamp": "2025-01-18T14:32:55Z"
  }
]
```

## Banco de Dados

O banco SQLite é armazenado em `sensors.db` na raiz do projeto com a seguinte estrutura:

```sql
CREATE TABLE IF NOT EXISTS readings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sensor_id TEXT NOT NULL,
    value REAL NOT NULL,
    timestamp TEXT NOT NULL
);
```

## Documentação

- [Arquitetura do Sistema](docs/ARCHITECTURE.md) — fluxo de dados, modelo de concorrência e decisões arquiteturais (ADRs).
- [Referência da API](docs/API.md) — endpoints, validações, códigos HTTP e exemplos de `curl`.
- [Guia de Contribuição](CONTRIBUTING.md) — execução local, validação de código e passo a passo para adicionar novos sensores.

## Licença

Consulte o arquivo [LICENSE](./LICENSE) para mais detalhes.
- Criador [@jvbenetti](https://github.com/jvbenetti)