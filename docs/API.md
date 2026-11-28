# Referência da API

O servidor HTTP é exposto por padrão em **`http://localhost:8080`** (`server/main.go`). Todas as rotas de dados utilizam JSON (`Content-Type: application/json`).

---

## Resumo dos Endpoints

| Método | Rota | Descrição | Status de Sucesso |
| :--- | :--- | :--- | :--- |
| `GET` | `/` | Serve o dashboard web (`server/index.html`). | `200 OK` |
| `POST` | `/api/sensor/data` | Valida e persiste uma nova leitura de sensor no SQLite. | `201 Created` |
| `GET` | `/api/sensor/data` | Lista as últimas 100 leituras ordenadas da mais recente para a mais antiga. | `200 OK` |

> **Observação de roteamento:** a rota raiz é registrada como `GET /{$}` no `http.ServeMux`, portanto responde apenas ao caminho exato `/` e retorna `404 Not Found` para rotas inexistentes.

---

## 1. `GET /`

Serve diretamente o arquivo `server/index.html` (ou `index.html` caso o servidor seja iniciado de dentro do diretório `server/`).

### Respostas

- **`200 OK`**: conteúdo HTML do dashboard (`text/html; charset=utf-8`).
- **`404 Not Found`**: caso o arquivo `server/index.html` não seja encontrado no diretório de execução.

### Exemplo com `curl`

```bash
curl -i http://localhost:8080/
```

---

## 2. `POST /api/sensor/data`

Recebe uma leitura de sensor em JSON, valida os campos obrigatórios, grava o registro na tabela `readings` do arquivo `sensors.db` e retorna o registro criado.

- **Limite do corpo da requisição:** 1 MiB (`http.MaxBytesReader`).
- **Cabeçalho recomendado:** `Content-Type: application/json`.

### Campos do Payload (`structs.SensorInput`)

| Campo | Tipo JSON | Obrigatório | Validação e Regras |
| :--- | :--- | :--- | :--- |
| `sensorId` | `string` | Sim | Não pode ser vazio após `strings.TrimSpace`. |
| `type` | `string` | Não | Aceito no payload para compatibilidade com o simulador, mas **não é persistido** no SQLite. |
| `value` | `number` | Sim | Deve estar presente no JSON (`*float64 != nil`). Valores numéricos como `0` (ex.: sensor de movimento `M010`) são válidos. |
| `timestamp` | `string` | Sim | Deve ser uma string válida no formato **ISO 8601 / RFC 3339** (`time.RFC3339`, recomendado em UTC com sufixo `Z`, ex.: `2025-01-18T14:32:55Z`). |

### Exemplo de Requisição

```json
{
  "sensorId": "T010",
  "type": "temperature",
  "value": 23.5,
  "timestamp": "2025-01-18T14:32:55Z"
}
```

### Resposta de Sucesso — `201 Created` (`structs.Reading`)

```json
{
  "id": 1,
  "sensorId": "T010",
  "value": 23.5,
  "timestamp": "2025-01-18T14:32:55Z"
}
```

### Exemplos de Erro — `400 Bad Request`

Todas as respostas de erro das rotas `/api/*` seguem o formato `{"error": "<mensagem>"}`:

| Cenário | Resposta JSON |
| :--- | :--- |
| JSON malformado ou corpo acima de 1 MiB | `{"error":"invalid JSON payload"}` |
| `sensorId` ausente ou apenas espaços | `{"error":"sensorId is required"}` |
| `value` ausente (`null` ou omitido) | `{"error":"value is required"}` |
| `timestamp` ausente ou fora do padrão RFC 3339 | `{"error":"timestamp must be a valid RFC3339 string"}` |

### Exemplos com `curl`

Enviar uma leitura de temperatura (`201 Created`):

```bash
curl -i -X POST http://localhost:8080/api/sensor/data \
  -H "Content-Type: application/json" \
  -d '{
    "sensorId": "T010",
    "type": "temperature",
    "value": 23.5,
    "timestamp": "2025-01-18T14:32:55Z"
  }'
```

Enviar uma leitura binária de movimento com valor `0` (`201 Created`):

```bash
curl -i -X POST http://localhost:8080/api/sensor/data \
  -H "Content-Type: application/json" \
  -d '{
    "sensorId": "M010",
    "type": "motion",
    "value": 0,
    "timestamp": "2025-01-18T14:33:00Z"
  }'
```

Testar validação com payload inválido (`400 Bad Request`):

```bash
curl -i -X POST http://localhost:8080/api/sensor/data \
  -H "Content-Type: application/json" \
  -d '{
    "sensorId": "T010",
    "timestamp": "invalid-date"
  }'
```

---

## 3. `GET /api/sensor/data`

Retorna as últimas **100 leituras** armazenadas no SQLite, ordenadas por `timestamp DESC, id DESC` (da mais recente para a mais antiga, usando `id` como critério determinístico de desempate para leituras no mesmo segundo).

### Campos de Cada Item (`structs.Reading`)

| Campo | Tipo JSON | Descrição |
| :--- | :--- | :--- |
| `id` | `integer` | Identificador autoincremental gerado pelo SQLite. |
| `sensorId` | `string` | Código identificador do sensor (ex.: `T010`, `U010`, `L010`, `M010`). |
| `value` | `number` | Valor numérico registrado. |
| `timestamp` | `string` | Data/hora da leitura em ISO 8601 / RFC 3339 (UTC). |

### Resposta de Sucesso — `200 OK`

Quando há leituras cadastradas:

```json
[
  {
    "id": 2,
    "sensorId": "M010",
    "value": 0,
    "timestamp": "2025-01-18T14:33:00Z"
  },
  {
    "id": 1,
    "sensorId": "T010",
    "value": 23.5,
    "timestamp": "2025-01-18T14:32:55Z"
  }
]
```

Quando o banco ainda está vazio, retorna sempre um array JSON vazio `[]` (nunca `null`).

### Exemplo com `curl`

```bash
curl -s http://localhost:8080/api/sensor/data
```

---

## Códigos de Status HTTP

| Código | Significado na API |
| :--- | :--- |
| `200 OK` | Requisição concluída com sucesso (`GET /` e `GET /api/sensor/data`). |
| `201 Created` | Leitura validada e salva com sucesso (`POST /api/sensor/data`). |
| `400 Bad Request` | Payload JSON inválido ou falha na validação de `sensorId`, `value` ou `timestamp`. |
| `404 Not Found` | Rota inexistente ou arquivo `server/index.html` ausente. |
| `500 Internal Server Error` | Falha interna ao gravar ou consultar registros no SQLite (`failed to store reading`, `failed to fetch readings`, `failed to read records`, `failed to iterate records`). |
