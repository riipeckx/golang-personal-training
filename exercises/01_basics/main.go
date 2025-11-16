package main
import "fmt"

func main() {
	name := "Victor"
	age := 27
	fruits := []string{"apple", "banana", "cherry"}

	fmt.Printf("Hello, %s! You are %d years old. \n", name, age)
	
	if age >= 18 {
		fmt.Println("You are an adult.")
	} else {
		fmt.Println("You are a minor.")
	}

	for i := 1; i <= 5; i++ {
		fmt.Printf("Count: %d \n", i)
	}

	for i, fruit := range fruits {
		index := i + 1
		fmt.Printf("Fruit %d: %s \n", index, fruit)
	}
}

