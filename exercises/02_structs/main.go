package main
import "fmt"

func main()  {
	usr1 := User{Name: "Margot", Age: 26}
	fmt.Println(usr1.Name, usr1.Age, "Is adult?", usr1.IsAdult())

	usr2 := User{Name: "Victor", Age: 27}
	fmt.Println(usr2.Name, usr2.Age, "Is adult?", usr2.IsAdult())

	var g Greeter = usr1
	fmt.Println(g.SayHello())
}