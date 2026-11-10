# 🚀 Infrastructure Health Monitor (Go)

Serviço em Go que monitora a saúde do ecossistema de microsserviços. A cada 10 segundos ele verifica se os bancos PostgreSQL dos serviços estão respondendo e mostra o status de cada um no terminal.

| Serviço monitorado | Banco | Porta |
| --- | --- | --- |
| [audit-event-consumer](https://github.com/Vinicius-Infra/audit-event-consumer) (Java) | `microservicesdb` | 5433 |
| [user-management-service](https://github.com/Vinicius-Infra/user-management-service) (Kotlin) | `demo_db` | 5434 |

## 🛠️ Tecnologias
- **Go**
- **database/sql** + driver **lib/pq** (PostgreSQL)
- **Docker** / Docker Compose

## 🏗️ Como funciona
1. Abre uma conexão com cada banco usando `database/sql`.
2. Executa `Ping()` para confirmar que o banco está acessível.
3. Mostra `✅ ONLINE` ou `❌ OFFLINE` com a porta e o erro, se houver.
4. Espera 10 segundos e repete.

## 🚀 Como rodar
1. Suba os bancos dos dois serviços (o `docker-compose` de cada repositório).
2. Execute:
   ```bash
   go run main.go
   ```

## 🔭 Próximos passos
- Ler as conexões de variáveis de ambiente em vez de valores fixos no código.
- Expor o status por um endpoint HTTP `/health` e métricas para Prometheus.
- Consumir os eventos do tópico `audit-log-topic` no Apache Kafka.
