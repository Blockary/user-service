package user

import (
	"net/http"
	"user-service/internal/api/models"

	"github.com/Blockary/platform-core/http/server"
	"github.com/Blockary/platform-core/utils"
)

func RegisterEndpoints() {
	server.Router.HandleFunc("GET /user", listUsers)
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	var createUserRequest models.CreateUserRequest

	if err := utils.DecodeJSON(w, r, &createUserRequest); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
	}

}
