# 🚀 Infrastructure Health Monitor (Go)

[![CI](https://github.com/Vinicius-Infra/infrastructure-health-monitor/actions/workflows/ci.yml/badge.svg)](https://github.com/Vinicius-Infra/infrastructure-health-monitor/actions/workflows/ci.yml)

Serviço em Go que monitora a saúde do ecossistema de microsserviços. A cada 10 segundos ele verifica se os bancos PostgreSQL dos serviços estão respondendo e mostra o status de cada um no terminal.

| Serviço monitorado | Banco | Porta |
| --- | --- | --- |
| [audit-event-consumer](https://github.com/Vinicius-Infra/audit-event-consumer) (Java) | `microservicesdb` | 5433 |
| [user-management-service](https://github.com/Vinicius-Infra/user-management-service) (Kotlin) | `demo_db` | 5434 |

## 🛠️ Tecnologias
- **Go**
- **database/sql** + driver **lib/pq** (PostgreSQL)
- **Docker** / Docker Compose
- **GitHub Actions** (`go vet` e build a cada push e pull request)

## 🏗️ Como funciona
1. Abre uma conexão com cada banco usando `database/sql`.
2. Executa `Ping()` para confirmar que o banco está acessível.
3. Mostra `✅ ONLINE` ou `❌ OFFLINE` com a porta e o erro, se houver.
4. Espera 10 segundos e repete.

## ⚙️ Configuração

As conexões são lidas de variáveis de ambiente. **As senhas não ficam no código**: se a senha de um banco não for definida, o monitor avisa na inicialização.

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `AUDIT_DB_HOST` | `localhost` | Host do banco do audit-event-consumer |
| `AUDIT_DB_PORT` | `5433` | Porta do banco do audit-event-consumer |
| `AUDIT_DB_USER` | `postgres` | Usuário do banco do audit-event-consumer |
| `AUDIT_DB_PASSWORD` | — (obrigatória) | Senha do banco do audit-event-consumer |
| `AUDIT_DB_NAME` | `microservicesdb` | Nome do banco do audit-event-consumer |
| `USER_DB_HOST` | `localhost` | Host do banco do user-management-service |
| `USER_DB_PORT` | `5434` | Porta do banco do user-management-service |
| `USER_DB_USER` | `demo` | Usuário do banco do user-management-service |
| `USER_DB_PASSWORD` | — (obrigatória) | Senha do banco do user-management-service |
| `USER_DB_NAME` | `demo_db` | Nome do banco do user-management-service |

## 🚀 Como rodar
1. Suba os bancos dos dois serviços (o `docker-compose` de cada repositório).
2. Defina as senhas e execute:
   ```bash
   export AUDIT_DB_PASSWORD=<senha do banco de auditoria>
   export USER_DB_PASSWORD=<senha do banco de usuários>
   go run main.go
   ```

Exemplo de saída:
```
🚀 Iniciando Monitor de Infraestrutura (Go)...
----------------------------------------------
✅ [API JAVA (Audit)] ONLINE (localhost:5433)
✅ [API KOTLIN (User)] ONLINE (localhost:5434)
----------------------------------------------
```

## 🔭 Próximos passos
- Expor o status por um endpoint HTTP `/health` e métricas para Prometheus.
- Consumir os eventos do tópico `audit-log-topic` no Apache Kafka.
