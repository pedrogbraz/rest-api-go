package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/pedrogbraz/rest-api-go/cmd/internal/models"
)

func main() {
	req := models.CreateUserRequest{
		Name:  "Pedro",
		Email: "pedrogbraz@gmail.com",
	}

	b, err := json.Marshal(req)
	if err != nil {
		panic(err)
	}

	resp, err := http.Post("http://localhost:8080/users", "application/json", bytes.NewReader(b))
	if err != nil {
		panic(err)
	}

	if resp.StatusCode != http.StatusCreated {
		panic("failed to create user")
	}

	var responseApi models.CreateUserResponse
	if err := json.NewDecoder(resp.Body).Decode(&responseApi); err != nil {
		panic(err)
	}

	fmt.Println("New user ID:", responseApi.NewUserID.String())
}
