package service

import "strings"

type EchoService struct{}

func NewEchoService() EchoService {
	return EchoService{}
}

func (s EchoService) Echo(text string) string {
	return strings.TrimSpace(text)
}
