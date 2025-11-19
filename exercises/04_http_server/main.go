package main
import "net/http"
import "fmt"

const port = ":8080"

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, world!")
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello from /about!")
}

func main()  {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/api/user", userHandler)

	fmt.Println("Starting HTTP server on port", port)
	http.ListenAndServe(port, nil)
}