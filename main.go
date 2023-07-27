package main

import (
	"fmt"
	"groupie-tracker/handlers"
	"log"
	"net/http"
)

func main() {
	// Register asciiArt Handler here
	mux := http.NewServeMux()
	fileserver := http.FileServer(http.Dir("./static/"))
	mux.Handle("/static/", http.StripPrefix("/static", fileserver))

	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/artist/", handlers.ArtistHandler)
	mux.HandleFunc("/search", handlers.SearchHandler)
	mux.HandleFunc("/date", handlers.DateHandler)
	mux.HandleFunc("/location", handlers.LocationHandler)
	mux.HandleFunc("/location/locationdetails/", handlers.LocDetails)
	mux.HandleFunc("/location/date", handlers.DateDetails)
	


	// listen Server here
	fmt.Printf("starting server on http://localhost:8080\n")
	err := http.ListenAndServe(":8080", mux)
	log.Fatal(err)
}
