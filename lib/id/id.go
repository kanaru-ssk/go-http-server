package id

import "uuid"

type Generator interface {
	NewID() string
}

type SecureGenerator struct{}

func (SecureGenerator) NewID() string {
	return uuid.NewV7().String()
}
