# 🤝 Contribuindo para o Projeto

Obrigado por se interessar em contribuir! Este documento fornece diretrizes para contribuir ao projeto.

## 📋 Pré-requisitos

- Go 1.22+
- Git
- Conhecimento básico de Go

## 🔄 Processo de Contribuição

### 1. Fork o Repositório
```bash
git clone https://github.com/seu-usuario/go-financial-api.git
cd go-financial-api
```

### 2. Crie uma Branch
```bash
git checkout -b feature/sua-feature
```

### 3. Faça suas Alterações

Siga as convenções de código:

- **Nomeação**: Use camelCase para variáveis e PascalCase para tipos
- **Comentários**: Documente funções públicas em inglês
- **Formatação**: Execute `go fmt ./...`
- **Testes**: Adicione testes para novas funcionalidades

### 4. Teste Suas Alterações

```bash
go test -v ./...
go vet ./...
```

### 5. Commit com Mensagem Clara

```bash
git commit -m "feat: adicionar validação de CPF"
git commit -m "fix: corrigir bug de concorrência"
git commit -m "docs: atualizar documentação"
```

### 6. Push para sua Branch

```bash
git push origin feature/sua-feature
```

### 7. Abra um Pull Request

Descreva:
- O que foi alterado
- Por que foi alterado
- Como testar

## 📐 Padrões de Código

### Nomeação de Funções

```go
// Handler
func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request)

// Service
func (s *AccountService) CreateAccount(owner string, balance float64) (*models.Account, error)

// Repository
func (r *MemoryRepository) CreateAccount(account *models.Account)
```

### Tratamento de Erros

```go
// ✓ Bom
if err != nil {
    return fmt.Errorf("falha ao criar conta: %w", err)
}

// ✗ Evite
if err != nil {
    panic(err)
}
```

### Estruturas

```go
// ✓ Com tags JSON
type Account struct {
    ID      string  `json:"id"`
    Owner   string  `json:"owner"`
    Balance float64 `json:"balance"`
}

// ✗ Sem tags
type Account struct {
    ID      string
    Owner   string
    Balance float64
}
```

## 🧪 Escrevendo Testes

```go
package services

import "testing"

func TestCreateAccount(t *testing.T) {
    repo := repositories.NewMemoryRepository()
    service := NewAccountService(repo)
    
    account, err := service.CreateAccount("João", 1000)
    
    if err != nil {
        t.Fatalf("erro inesperado: %v", err)
    }
    
    if account.Owner != "João" {
        t.Errorf("esperado 'João', recebeu '%s'", account.Owner)
    }
}
```

## 📚 Tipos de Contribuição

### 🐛 Bug Fixes

```bash
git commit -m "fix: corrigir validação de saldo negativo"
```

### ✨ Novas Features

```bash
git commit -m "feat: adicionar endpoint de transferência entre contas"
```

### 📖 Documentação

```bash
git commit -m "docs: adicionar exemplos de requisições"
```

### ♻️ Refatoração

```bash
git commit -m "refactor: melhorar estrutura do repository"
```

### 🎯 Performance

```bash
git commit -m "perf: otimizar busca de transações"
```

## ⚖️ Licença

Ao contribuir, você concorda que suas contribuições serão licenciadas sob a MIT License.

## 📞 Contato

Para dúvidas, abra uma issue no repositório.

---

Obrigado por contribuir! 🎉
