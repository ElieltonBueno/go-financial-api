# 📚 Documentação da API Financeira

## Visão Geral

Esta é uma API REST de demonstração para gestão de contas e transações bancárias, desenvolvida em Go com foco em **arquitetura limpa** e **boas práticas de desenvolvimento**.

## Base URL

```
http://localhost:8080
```

## Content-Type

Todas as requisições devem incluir:
```
Content-Type: application/json
```

---

## 📌 Endpoints

### 1. Gestão de Contas

#### 1.1 Criar Conta
Cria uma nova conta bancária com saldo inicial.

**Endpoint:**
```http
POST /accounts/create
```

**Request Body:**
```json
{
  "owner": "João Silva",
  "initial_balance": 1000.00
}
```

**Parameters:**
| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-----------|-----------|
| owner | string | Sim | Nome do proprietário |
| initial_balance | number | Sim | Saldo inicial (>= 0) |

**Responses:**

✅ **201 Created**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "owner": "João Silva",
  "balance": 1000.00
}
```

❌ **400 Bad Request**
```json
{
  "message": "owner name is required"
}
```

---

#### 1.2 Obter Conta
Recupera os dados de uma conta específica.

**Endpoint:**
```http
GET /accounts/get?id=ACCOUNT_ID
```

**Query Parameters:**
| Parâmetro | Tipo | Obrigatório | Descrição |
|-----------|------|-----------|-----------|
| id | string | Sim | ID da conta |

**Response:**

✅ **200 OK**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "owner": "João Silva",
  "balance": 1000.00
}
```

❌ **404 Not Found**
```json
{
  "message": "failed to retrieve account: account not found"
}
```

---

#### 1.3 Depositar
Adiciona dinheiro a uma conta existente.

**Endpoint:**
```http
POST /accounts/deposit
```

**Request Body:**
```json
{
  "account_id": "123e4567-e89b-12d3-a456-426614174000",
  "amount": 500.00
}
```

**Parameters:**
| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-----------|-----------|
| account_id | string | Sim | ID da conta |
| amount | number | Sim | Valor para depositar (> 0) |

**Response:**

✅ **200 OK**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "owner": "João Silva",
  "balance": 1500.00
}
```

---

#### 1.4 Sacar
Remove dinheiro de uma conta com validação de saldo.

**Endpoint:**
```http
POST /accounts/withdraw
```

**Request Body:**
```json
{
  "account_id": "123e4567-e89b-12d3-a456-426614174000",
  "amount": 200.00
}
```

**Parameters:**
| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-----------|-----------|
| account_id | string | Sim | ID da conta |
| amount | number | Sim | Valor para sacar (> 0) |

**Responses:**

✅ **200 OK**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "owner": "João Silva",
  "balance": 1300.00
}
```

❌ **400 Bad Request** (Saldo insuficiente)
```json
{
  "message": "insufficient balance for withdrawal"
}
```

---

### 2. Gestão de Transações

#### 2.1 Criar Transação
Registra uma operação de crédito ou débito em uma conta.

**Endpoint:**
```http
POST /transactions/create
```

**Request Body:**
```json
{
  "account_id": "123e4567-e89b-12d3-a456-426614174000",
  "type": "credit",
  "amount": 100.00
}
```

**Parameters:**
| Campo | Tipo | Obrigatório | Descrição |
|-------|------|-----------|-----------|
| account_id | string | Sim | ID da conta |
| type | string | Sim | "credit" ou "debit" |
| amount | number | Sim | Valor da transação (> 0) |

**Responses:**

✅ **201 Created**
```json
{
  "id": "tx-123e4567-e89b-12d3-a456-426614174000",
  "account_id": "123e4567-e89b-12d3-a456-426614174000",
  "type": "credit",
  "amount": 100.00,
  "created_at": "2024-01-14T10:30:45.123456Z"
}
```

❌ **400 Bad Request** (Saldo insuficiente)
```json
{
  "message": "insufficient balance for debit"
}
```

---

#### 2.2 Listar Transações
Recupera todas as transações de uma conta.

**Endpoint:**
```http
GET /transactions/list?account_id=ACCOUNT_ID
```

**Query Parameters:**
| Parâmetro | Tipo | Obrigatório | Descrição |
|-----------|------|-----------|-----------|
| account_id | string | Sim | ID da conta |

**Response:**

✅ **200 OK**
```json
[
  {
    "id": "tx-123e4567-e89b-12d3-a456-426614174000",
    "account_id": "123e4567-e89b-12d3-a456-426614174000",
    "type": "credit",
    "amount": 100.00,
    "created_at": "2024-01-14T10:30:45.123456Z"
  },
  {
    "id": "tx-987e6543-e89b-12d3-a456-426614174999",
    "account_id": "123e4567-e89b-12d3-a456-426614174000",
    "type": "debit",
    "amount": 50.00,
    "created_at": "2024-01-14T11:15:22.654321Z"
  }
]
```

---

### 3. Health Check

#### 3.1 Status da API
Verifica se a API está respondendo.

**Endpoint:**
```http
GET /health
```

**Response:**

✅ **200 OK**
```json
{
  "status": "healthy"
}
```

---

## 🧪 Exemplos de Fluxo Completo

### Fluxo: Criar conta e fazer transações

**1. Criar uma conta:**
```bash
curl -X POST http://localhost:8080/accounts/create \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "Maria Santos",
    "initial_balance": 5000
  }'
```

Resposta:
```json
{
  "id": "abc123",
  "owner": "Maria Santos",
  "balance": 5000.00
}
```

**2. Realizar um depósito:**
```bash
curl -X POST http://localhost:8080/accounts/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "abc123",
    "amount": 2000
  }'
```

**3. Criar uma transação de crédito:**
```bash
curl -X POST http://localhost:8080/transactions/create \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "abc123",
    "type": "credit",
    "amount": 500
  }'
```

**4. Listar transações:**
```bash
curl http://localhost:8080/transactions/list?account_id=abc123
```

---

## 🔍 Códigos de Status HTTP

| Código | Significado |
|--------|-------------|
| 200 | OK - Requisição bem-sucedida |
| 201 | Created - Recurso criado com sucesso |
| 400 | Bad Request - Erro na validação dos dados |
| 404 | Not Found - Recurso não encontrado |
| 405 | Method Not Allowed - Método HTTP não permitido |
| 500 | Internal Server Error - Erro no servidor |

---

## ⚠️ Validações

A API valida:

**Contas:**
- ✓ Nome obrigatório
- ✓ Saldo não pode ser negativo
- ✓ ID de conta deve existir

**Transações:**
- ✓ Tipo deve ser "credit" ou "debit"
- ✓ Valor deve ser maior que zero
- ✓ Saldo suficiente para débito

---

## 🧠 Fluxo de Processamento

```
Request HTTP
    ↓
Handler (Validação básica)
    ↓
Service (Lógica de negócio)
    ↓
Repository (Persistência)
    ↓
Response JSON
```

---

## 📝 Notas

- Todas as operações são **thread-safe**
- Os dados são armazenados em **memória** (não persistem após reinicialização)
- IDs são gerados usando **UUID v4**
- Timestamps estão em **UTC (ISO 8601)**

---

Desenvolvido com ❤️ em Golang
