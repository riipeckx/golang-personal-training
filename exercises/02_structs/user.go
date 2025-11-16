package main

type User struct {
	Name string
	Age int
}

func (u User) IsAdult() bool {
	return u.Age >= 18
}

func (u User) SayHello() string {
	greeting := "Hello, I'm " + u.Name
	return greeting
}