package main

import (
	"log"
	"music-library/internal/api"
	"net/http"
)

func main() {

	if http.ListenAndServe(":8080",
		api.HandlerFromMuxWithBaseURL(&api.Server{}, nil, "/api"),
	) != nil {
		log.Fatal()
	}
}
