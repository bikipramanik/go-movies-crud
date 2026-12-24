package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}
type Director struct {
	FirstName string `json:"firstnamev"`
	LastName  string `json:"lastname"`
}

var movies []Movie

func main() {
	r := mux.NewRouter()

	movies = append(movies, Movie{ID: "1", Isbn: "1234567890", Title: "Movie 1", Director: &Director{FirstName: "John", LastName: "Doe"}})
	movies = append(movies, Movie{ID: "2", Isbn: "1234567891", Title: "Movie 2", Director: &Director{FirstName: "Jane", LastName: "Smith"}})
	movies = append(movies, Movie{ID: "3", Isbn: "1234567892", Title: "Movie 3", Director: &Director{FirstName: "Bob", LastName: "Johnson"}})
	movies = append(movies, Movie{ID: "4", Isbn: "1234567893", Title: "Movie 4", Director: &Director{FirstName: "Alice", LastName: "Williams"}})
	movies = append(movies, Movie{ID: "5", Isbn: "1234567894", Title: "Movie 5", Director: &Director{FirstName: "Charlie", LastName: "Brown"}})
	movies = append(movies, Movie{ID: "6", Isbn: "1234567895", Title: "Movie 6", Director: &Director{FirstName: "David", LastName: "Davis"}})
	movies = append(movies, Movie{ID: "7", Isbn: "1234567896", Title: "Movie 7", Director: &Director{FirstName: "Eve", LastName: "Miller"}})

	r.HandleFunc("/moves", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server at port 8000\n")
	log.Fatal(http.ListenAndServe(":8000", r))

}

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movies)
}
func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	for _, item := range movies {
		if item.ID == params["id"] {
			json.NewEncoder(w).Encode(item)
			return
		}
	}

	json.NewEncoder(w).Encode(movies)
}

func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var movie Movie
	_ = json.NewDecoder(r.Body).Decode(&movie)

	movie.ID = strconv.Itoa(rand.Intn(100000000000))
	movies = append(movies, movie)

}

func updateMovie(w http.ResponseWriter, r *http.Request) {

}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	for index, item := range movies {
		if item.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}
	json.NewEncoder(w).Encode(movies)
}
