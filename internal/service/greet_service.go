package service

import "fmt"

type GreetService struct{}

func NewGreetService() GreetService {
	return GreetService{}
}

func (s GreetService) BuildGreeting(name string) string {
	if name == "" {
		name = "world"
	}
	return fmt.Sprintf("Hello, %s!", name)
}
