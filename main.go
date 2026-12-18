package main

import (
	"database/sql"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq"
)

// dbTarget descreve um banco monitorado. As credenciais vêm de variáveis de ambiente.
type dbTarget struct {
	name     string
	host     string
	port     string
	user     string
	password string
	dbname   string
}

// getEnv lê uma variável de ambiente ou devolve o valor padrão.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

// loadTargets monta a lista de bancos. Senhas não têm valor padrão: precisam vir do ambiente.
func loadTargets() []dbTarget {
	return []dbTarget{
		{
			name:     "API JAVA (Audit)",
			host:     getEnv("AUDIT_DB_HOST", "localhost"),
			port:     getEnv("AUDIT_DB_PORT", "5433"),
			user:     getEnv("AUDIT_DB_USER", "postgres"),
			password: os.Getenv("AUDIT_DB_PASSWORD"),
			dbname:   getEnv("AUDIT_DB_NAME", "microservicesdb"),
		},
		{
			name:     "API KOTLIN (User)",
			host:     getEnv("USER_DB_HOST", "localhost"),
			port:     getEnv("USER_DB_PORT", "5434"),
			user:     getEnv("USER_DB_USER", "demo"),
			password: os.Getenv("USER_DB_PASSWORD"),
			dbname:   getEnv("USER_DB_NAME", "demo_db"),
		},
	}
}

func checkDatabase(t dbTarget) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password='%s' dbname=%s sslmode=disable",
		t.host, t.port, t.user, t.password, t.dbname)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		fmt.Printf("❌ [%s] Erro de config: %v\n", t.name, err)
		return
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		fmt.Printf("❌ [%s] OFFLINE (%s:%s) - Erro: %v\n", t.name, t.host, t.port, err)
	} else {
		fmt.Printf("✅ [%s] ONLINE (%s:%s)\n", t.name, t.host, t.port)
	}
}

func main() {
	fmt.Println("🚀 Iniciando Monitor de Infraestrutura (Go)...")
	fmt.Println("----------------------------------------------")

	targets := loadTargets()
	for _, t := range targets {
		if t.password == "" {
			fmt.Printf("⚠️  [%s] Senha não definida: configure a variável de ambiente correspondente\n", t.name)
		}
	}

	// O monitor roda em loop, checando os bancos a cada 10 segundos.
	for {
		for _, t := range targets {
			checkDatabase(t)
		}
		fmt.Println("----------------------------------------------")
		time.Sleep(10 * time.Second)
	}
}
