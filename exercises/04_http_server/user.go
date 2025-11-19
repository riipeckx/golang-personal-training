package main
import (
  "encoding/json"
  "net/http"
)

type User struct {
	Name string `json:"name"`
	Age int `json:"age"`
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	margot := User{
		Name: "Margot",
		Age: 26,
	}	

	json.NewEncoder(w).Encode(margot)
}