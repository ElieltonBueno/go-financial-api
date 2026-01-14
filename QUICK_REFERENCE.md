# ⚡ Quick Reference - Referência Rápida

## 🚀 Executar Agora

```bash
cd c:\Users\Elielton Bueno\Desktop\jstack\go-financial-api
go run cmd/main.go
```

Teste em: `http://localhost:8080/health`

## 📖 Leia Nesta Ordem

1. **START_HERE.md** (5 min)
2. **README.md** (10 min)
3. **API_DOCUMENTATION.md** (10 min)
4. Explore com **requests.http**

## 🌐 7 Endpoints

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| POST | `/accounts/create` | Criar conta |
| GET | `/accounts/get` | Obter conta |
| POST | `/accounts/deposit` | Depositar |
| POST | `/accounts/withdraw` | Sacar |
| POST | `/transactions/create` | Criar transação |
| GET | `/transactions/list` | Listar transações |
| GET | `/health` | Health check |

## 💻 Comandos Make

```bash
make run        # Executar
make build      # Compilar
make test       # Testar
make fmt        # Formatar
make clean      # Limpar
```

## 📝 Stack

- **Linguagem**: Go 1.22
- **API**: REST (http standard library)
- **Arquitetura**: Clean Architecture (3 camadas)
- **Padrões**: Repository, Factory, DI
- **Dependências**: google/uuid

## 📦 Estrutura

```
handlers → services → repositories → models
```

## ✅ Validações

- ✓ Nome obrigatório
- ✓ Saldo ≥ 0
- ✓ Valor > 0
- ✓ Saldo suficiente
- ✓ Tipo válido (credit/debit)

## 🎯 Para o Currículo

```
API REST em Golang com:
• Arquitetura em 3 camadas
• 7 endpoints HTTP
• Validações de negócio
• Repository Pattern
• Thread-safe
• Documentação profissional

GitHub: github.com/seu-usuario/go-financial-api
```

## 📂 Arquivos Principais

| Arquivo | Propósito |
|---------|-----------|
| cmd/main.go | Aplicação |
| models/*.go | Entidades |
| services/*.go | Lógica |
| repositories/*.go | Dados |
| handlers/*.go | API |

## 🔄 Fluxo

```
HTTP Request
    ↓
Handler (valida básico)
    ↓
Service (lógica)
    ↓
Repository (dados)
    ↓
JSON Response
```

## 📚 Documentação

- **README.md** - Overview
- **API_DOCUMENTATION.md** - Endpoints
- **PROJECT_STRUCTURE.md** - Arquitetura
- **PORTFOLIO.md** - Currículo
- **GIT_PUBLICATION_GUIDE.md** - GitHub

## 🎓 Em Entrevista

"Implementei uma API REST em Golang com arquitetura em 3 camadas, 
demonstrando conhecimento de padrões profissionais, validações 
de negócio e boas práticas de código."

## ✨ Diferenciais

✓ Documentação profissional  
✓ Padrões de design  
✓ Validações robustas  
✓ Thread-safe  
✓ Production-ready  

## 🚀 Próximas Ações

1. Testar localmente
2. Publicar GitHub (GIT_PUBLICATION_GUIDE.md)
3. Adicionar currículo/LinkedIn
4. Estar pronto para entrevistas

## 💡 Exemplo cURL

```bash
# Criar conta
curl -X POST http://localhost:8080/accounts/create \
  -H "Content-Type: application/json" \
  -d '{"owner":"João","initial_balance":1000}'

# Depositar
curl -X POST http://localhost:8080/accounts/deposit \
  -H "Content-Type: application/json" \
  -d '{"account_id":"ID","amount":500}'

# Listar transações
curl http://localhost:8080/transactions/list?account_id=ID
```

## 📊 Estatísticas

- 21 arquivos
- 8 arquivos Go
- 9 arquivos markdown
- 7 endpoints
- ~2.500 linhas código
- ~2.000 linhas docs

## 🎯 Status

✅ Pronto para Currículo  
✅ Pronto para GitHub  
✅ Pronto para Entrevistas  
✅ Production-ready  

---

**Boa sorte! 🚀**
