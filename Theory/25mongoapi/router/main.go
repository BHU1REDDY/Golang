package router

import (
	"github.com/gorilla/mux"
)

func Router() *mux.Router{
	router := mux.NewRouter()
	// router.HandleFunc("/api/movies",controller.getAllMovies).Methods("GET")
	return router
}

