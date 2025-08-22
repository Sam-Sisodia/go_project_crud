package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/sajal/students-api/internal/config"
	
)




func main() {
	//load config
	cfg := config.MustLoad()


	// database setup 
	// setup router
	router:=http.NewServeMux()

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to Student API"))

	})

	// setup server

	server :=http.Server{
		Addr: cfg.HTTPServer.Addr,
		Handler: router,
	}


	fmt.Println("server started") 

	err := server.ListenAndServe()
	if err != nil {
    log.Fatalf("Failed to start server: %v", err)
		}





  
}