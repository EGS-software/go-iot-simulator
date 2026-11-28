# Contribuindo com o Go IoT Simulator

Obrigado pelo interesse em contribuir! Este guia reúne as instruções para executar o projeto localmente, validar suas alterações e estender o sistema com novos sensores.

## Pré-requisitos

- **Go 1.22+** instalado.
- Nenhuma dependência C (CGO) ou banco de dados externo é necessário.

## Executando Localmente

1. Instale/sincronize as dependências do módulo:

```bash
go mod tidy
```

2. Inicie o servidor (API + Dashboard) em um terminal:

```bash
go run ./server
```

3. Inicie o simulador de sensores em um segundo terminal:

```bash
go run ./simulator
```

4. Acesse o dashboard em `http://localhost:8080`. Use `Ctrl+C` em qualquer terminal para encerrar o processo de forma limpa.

## Validando Alterações

Antes de abrir um Pull Request, execute os comandos abaixo na raiz do repositório:

```bash
# Verificar e aplicar formatação padrão do Go
gofmt -l .
gofmt -w .

# Análise estática de possíveis problemas
go vet ./...

# Garantir que ambos os binários compilam sem erros
go build -o /dev/null ./server
go build -o /dev/null ./simulator
```

### Convenções do Repositório

- **Código, comentários e logs em inglês** (mantendo a consistência dos arquivos `.go` e do `server/index.html`).
- **Go puro** na camada HTTP (`net/http`), evitando adicionar frameworks ou dependências desnecessárias.
- **Structs compartilhadas em `struct/`** (`package structs`), mantendo uma struct por arquivo (ex.: `struct/sensor_reading.go`).
- Não faça commit dos arquivos gerados em tempo de execução (`sensors.db`, `sensors.db-wal`, `sensors.db-shm`).

---

## Como Adicionar um Novo Sensor

Como o backend (`server/main.go`) valida e persiste qualquer `sensorId` não vazio de forma genérica, **não é necessário alterar a API nem o schema do SQLite**. Basta configurar o sensor no simulador e adicioná-lo ao dashboard.

Exemplo: adicionando um sensor de **Pressão Atmosférica (`P010`)** variando entre `980.0` e `1040.0 hPa`.

### Passo 1: Registrar o sensor em `simulator/main.go`

Adicione uma nova entrada `structs.SensorConfig` ao slice `sensors` na função `main()`:

```go
{
	ID:       "P010",
	Type:     "pressure",
	Min:      980.0,
	Max:      1040.0,
	MaxStep:  1.5,
	Interval: 3 * time.Second,
},
```

> Para sensores binários (`0` ou `1`), defina `Min: 0`, `Max: 1` e `Binary: true` (e ajuste `formatValue` caso deseje formatação inteira nos logs).

### Passo 2: Exibir o sensor em `server/index.html`

1. **Card de resumo (HTML + CSS)**:
   - Adicione uma variável de cor em `:root` e a classe de destaque do card (ex.: `.card.pressure { --accent: var(--pressure); }`).
   - Dentro de `<section class="cards">`, crie o card com os IDs `val-P010` e `time-P010`:

```html
<article class="card pressure">
  <div class="card-header">
    <span>Pressure</span>
    <span class="sensor-tag">P010</span>
  </div>
  <div id="val-P010" class="card-value">--</div>
  <div id="time-P010" class="card-meta">Waiting for data...</div>
</article>
```

2. **Metadados do sensor (JavaScript)**:
   - Adicione a chave do sensor no objeto `SENSORS` (usado pelos cards, pela tabela e pela formatação de unidade):

```js
P010: { name: "Pressure", unit: "hPa", color: "#22c55e" }
```

3. **Série no gráfico (Chart.js)**:
   - Adicione o dataset correspondente em `sensorChart.data.datasets` (escolhendo um eixo Y compatível com a escala do sensor ou declarando um novo eixo em `options.scales`).
   - Em `updateChart(readings)`, monte o array da nova série (`item.sensorId === "P010" ? item.value : null`) e atribua ao novo índice de `sensorChart.data.datasets`.

### Passo 3: Testar de ponta a ponta

Reinicie o simulador (`go run ./simulator`), recarregue `http://localhost:8080` e confirme que o novo sensor aparece nos logs, na resposta de `GET /api/sensor/data`, no card, no gráfico e na tabela.
