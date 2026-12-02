package main

import (
	"log"
	"net/http"
)

func main() {
	// TODO: abrir o banco (internal/db), registrar rotas de login e arquivos
	http.Handle("/", http.FileServer(http.Dir("web")))

	log.Println("rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
