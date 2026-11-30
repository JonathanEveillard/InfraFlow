package main

import (
	"infraflow/src/config"
	"infraflow/src/internal/server"
)

func main() {
    config.LoadEnv()
    server.InitPocketBase()
}