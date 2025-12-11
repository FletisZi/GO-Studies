# 🌟 Ratô Academia Server — API Profissional em Go  
**Um backend moderno, seguro e escalável desenvolvido para demonstrar domínio real de Go, Gin, GORM e arquitetura limpa.**

> 🐭💪 *“O servidor tão forte quanto o rato marombeiro.”*

---

# 🚀 Sobre o Projeto

Este projeto foi criado para demonstrar como estruturar uma **API corporativa de verdade**, utilizando padrões profissionais adotados em empresas modernas:

- 🔐 Autenticação **JWT** segura  
- 🧱 Arquitetura **clean** e modular  
- 🚀 API RESTful com **Gin Gonic**  
- 🗄️ Integração otimizada com **PostgreSQL**  
- ⚙️ Middlewares customizados com **RBAC** (controle de permissões)  
- 📦 Services e handlers totalmente desacoplados  
- 📊 Paginação real em banco  
- 🩺 Health checks e estatísticas do pool  
- 📝 Validações e erros profissionais  

Este é meu estudo avançado em Go — e também minha demonstração prática de como construir um backend robusto, pensado para **produção real**.

---


---

# 🛠️ Tecnologias Utilizadas

| Tecnologia | Uso |
|-----------|-----|
| **Go 1.25+** | Linguagem principal |
| **Gin Gonic** | Framework HTTP |
| **GORM** | ORM para PostgreSQL |
| **jwt-go v5** | Autenticação com tokens |
| **PostgreSQL 12+** | Banco de dados |

---

# ⚡ Como Rodar o Projeto

## 1. Clonar o repositório
```bash
git clone https://github.com/fletiszi/server.git
cd server
```

# 🧬 Arquitetura Profissional

```bash
📂 projeto
│
├── main.go # Inicialização do servidor
│
├── config/ # Configurações globais
│ ├── database.go # Conexão Postgres + Pool
│ └── env.go # Carregamento de variáveis ambiente
│
├── models/ # Estruturas de dados (GORM)
│ ├── client.go
│ └── user.go
│
├── handlers/ # Controllers HTTP
│ ├── auth_handler.go
│ ├── client_handler.go
│ └── health.go
│
├── services/ # Lógica de negócio (Business layer)
│ └── client_service.go
│
├── middleware/ # Middlewares customizados
│ └── auth.go # JWT + Permissões
│
└── router/ # Sistema de rotas da API
└── router.go
```

---

# 🛠️ Tecnologias Utilizadas

| Tecnologia | Uso |
|-----------|-----|
| **Go 1.25+** | Linguagem principal |
| **Gin Gonic** | Framework HTTP |
| **GORM** | ORM para PostgreSQL |
| **jwt-go v5** | Autenticação com tokens |
| **PostgreSQL 12+** | Banco de dados |

---

# ⚡ Como Rodar o Projeto

## 1. Clonar o repositório
```bash
git clone https://github.com/fletiszi/server.git
cd server
```
## 2. Criar arquivo .env

```.env
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=academia
POSTGRES_USER=postgres
POSTGRES_PASSWORD=senha_super_segura
JWT_SECRET=chave_jwt_muito_forte
SEGREDOTOKEN=token_interno
```
## 3. Instalar dependências

```bash
go mod download
go mod tidy
```

## 4. Rodar servidor

```bash
go run main.go
```

