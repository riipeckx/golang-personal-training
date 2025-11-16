package main
import "fmt"

func main() {
	fmt.Println("===Addition===")
	inadd1, inadd2, resultadd := addition(84, 57)
	fmt.Println("Input 1:", inadd1)
	fmt.Println("Input 2:", inadd2)
	fmt.Println("Result:", resultadd)
		
	fmt.Println("===Division===")
	resultdiv, error := Divide(32, 0)
	if error != nil {
		fmt.Println("Error detected:", error)
	} else {
	fmt.Println("Result:", resultdiv)
	}
}