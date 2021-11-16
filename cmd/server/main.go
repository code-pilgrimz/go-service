package main

import (
	"github.com/code-pilgrimz/go-service/internal/config"
	"github.com/code-pilgrimz/go-service/internal/server"
)

func main() {
	cfg := config.Load()
	r := server.New()
	_ = r.Run(":" + cfg.Port)
}
