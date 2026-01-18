package main

import (
	"user-service/internal/api/http/user"

	"github.com/Blockary/platform-core/http/server"
)

func main() {
	user.RegisterEndpoints()
	server.StartServer()
}
