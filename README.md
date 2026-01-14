# 💰 API de Contas e Transações Financeiras

API REST desenvolvida em **Golang** que simula um serviço financeiro para gestão de contas e transações.

## 📋 Características

- ✅ **Gestão de Contas**: Criar, consultar e gerenciar contas bancárias
- ✅ **Operações Financeiras**: Depósitos e saques com validação de saldo
- ✅ **Histórico de Transações**: Registro completo de créditos e débitos
- ✅ **Validações de Negócio**: Regras de validação para operações financeiras
- ✅ **Arquitetura em Camadas**: Separação clara de responsabilidades
- ✅ **Repository Pattern**: Facilita testes e mudanças de persistência
- ✅ **Tratamento de Erros**: Mensagens claras e informativas

## 🏗️ Arquitetura

O projeto segue uma estrutura em camadas bem organizada:

```
go-financial-api/
├── cmd/
│   └── main.go                 # Ponto de entrada da aplicação
├── models/
│   ├── account.go              # Modelo de Conta
│   └── transaction.go          # Modelo de Transação
├── services/
│   ├── account_service.go      # Lógica de negócio de contas
│   └── transaction_service.go  # Lógica de negócio de transações
├── repositories/
│   └── memory_repository.go    # Persistência em memória
├── internal/
│   └── handlers/
│       ├── account_handler.go      # Endpoints de contas
│       └── transaction_handler.go  # Endpoints de transações
├── go.mod                      # Dependências do projeto
└── README.md                   # Documentação
```

### Camadas

1. **Handlers (API)**: Recebem requisições HTTP e as processam
2. **Services**: Contêm a lógica de negócio e validações
3. **Repositories**: Gerenciam a persistência de dados
4. **Models**: Representam as entidades do domínio

## 🚀 Como Executar

### Pré-requisitos

- Go 1.22 ou superior instalado
- Git

### Instalação

1. Clone o repositório:
```bash
git clone https://github.com/seu-usuario/go-financial-api.git
cd go-financial-api
```

2. Instale as dependências:
```bash
go mod download
```

3. Execute a aplicação:
```bash
go run cmd/main.go
```

O servidor estará disponível em `http://localhost:8080`

## 📡 Endpoints da API

### Contas

#### Criar Conta
```http
POST /accounts/create
Content-Type: application/json

{
  "owner": "João Silva",
  "initial_balance": 1000.00
}
```

**Resposta (201 Created)**:
```json
{
  "id": "uuid-here",
  "owner": "João Silva",
  "balance": 1000.00
}
```

#### Obter Conta
```http
GET /accounts/get?id=uuid-here
```

**Resposta (200 OK)**:
```json
{
  "id": "uuid-here",
  "owner": "João Silva",
  "balance": 1000.00
}
```

#### Depositar
```http
POST /accounts/deposit
Content-Type: application/json

{
  "account_id": "uuid-here",
  "amount": 500.00
}
```

#### Sacar
```http
POST /accounts/withdraw
Content-Type: application/json

{
  "account_id": "uuid-here",
  "amount": 200.00
}
```

### Transações

#### Criar Transação
```http
POST /transactions/create
Content-Type: application/json

{
  "account_id": "uuid-here",
  "type": "credit",
  "amount": 100.00
}
```

**Resposta (201 Created)**:
```json
{
  "id": "tx-uuid-here",
  "account_id": "uuid-here",
  "type": "credit",
  "amount": 100.00,
  "created_at": "2024-01-14T10:30:00Z"
}
```

#### Listar Transações
```http
GET /transactions/list?account_id=uuid-here
```

**Resposta (200 OK)**:
```json
[
  {
    "id": "tx-uuid-here",
    "account_id": "uuid-here",
    "type": "credit",
    "amount": 100.00,
    "created_at": "2024-01-14T10:30:00Z"
  }
]
```

### Health Check
```http
GET /health
```

## 🧪 Exemplos de Uso

### Usando cURL

1. Criar uma conta:
```bash
curl -X POST http://localhost:8080/accounts/create \
  -H "Content-Type: application/json" \
  -d '{
    "owner": "Maria Santos",
    "initial_balance": 5000
  }'
```

2. Realizar um depósito:
```bash
curl -X POST http://localhost:8080/accounts/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "seu-account-id",
    "amount": 1000
  }'
```

3. Realizar um saque:
```bash
curl -X POST http://localhost:8080/accounts/withdraw \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "seu-account-id",
    "amount": 500
  }'
```

4. Listar transações:
```bash
curl http://localhost:8080/transactions/list?account_id=seu-account-id
```

## 🔒 Validações Implementadas

- ✓ Nome do proprietário obrigatório
- ✓ Saldo inicial não pode ser negativo
- ✓ Depósitos devem ser maiores que zero
- ✓ Saques devem ser maiores que zero
- ✓ Validação de saldo suficiente para saques
- ✓ Tipos de transação válidos (credit/debit)
- ✓ Valores de transação maiores que zero

## 💡 Decisões de Design

### Memory Repository
A aplicação utiliza um **Repository em memória** para simplificar. Em produção, seria fácil substituir por:
- PostgreSQL
- MongoDB
- Qualquer outro banco de dados

### Thread Safety
O `sync.Mutex` garante que operações concorrentes sejam seguras.

### UUIDs
Cada conta e transação recebe um identificador único usando a biblioteca `google/uuid`.

## 📚 Tecnologias Utilizadas

- **Go 1.22**: Linguagem de programação
- **Standard Library**: http, encoding/json, sync
- **google/uuid**: Geração de identificadores únicos

## 🎯 Melhorias Futuras

- [ ] Autenticação JWT
- [ ] Persistência em banco de dados SQL
- [ ] Testes unitários abrangentes
- [ ] Testes de integração
- [ ] Middleware de logging
- [ ] Middleware de rate limiting
- [ ] Documentação Swagger/OpenAPI
- [ ] Docker compose para containerização
- [ ] Tratamento de transações com Saga Pattern

## 📝 Boas Práticas Aplicadas

- ✅ **Estrutura em camadas**: Separação clara de responsabilidades
- ✅ **Repository Pattern**: Abstração da camada de dados
- ✅ **Tratamento de erros**: Retorno de erros bem informados
- ✅ **Validações**: Regras de negócio bem definidas
- ✅ **Nomes descritivos**: Código legível e auto-documentado
- ✅ **JSON Tags**: Serialização correta de structs
- ✅ **Thread Safety**: Mutex para operações concorrentes
- ✅ **Clean Code**: Funções pequenas e focadas

## 👨‍💻 Autor

Desenvolvido como projeto de portfólio demonstrando conhecimentos em:
- Desenvolvimento de APIs REST em Go
- Arquitetura de software em camadas
- Padrões de design (Repository, Factory)
- Boas práticas de código limpo
- Validações de regras de negócio

## 📄 Licença

Este projeto está disponível sob a Licença MIT.

---

**Desenvolvido com ❤️ em Golang**