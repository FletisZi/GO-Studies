package main

import (
    "log"

    "github.com/fletiszi/server/config"
    "github.com/fletiszi/server/router"
)

func main() {
    // Carrega variáveis de ambiente
    config.LoadEnv()

    // Inicializa banco de dados
    config.InitDatabase()

    // Cria router
    r := router.InitializeRouter()

    // Inicia servidor
    log.Println("🚀 Servidor iniciando na porta 8080...")
    if err := r.Run(":8080"); err != nil {
        log.Fatalf("Erro ao iniciar servidor: %v", err)
    }
}