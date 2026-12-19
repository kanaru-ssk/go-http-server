package id

import "uuid"

type Generator interface {
	NewID() string
}

type SecureGenerator struct{}

// NewID は時系列順にソート可能な UUIDv7 を生成する。
func (SecureGenerator) NewID() string {
	return uuid.NewV7().String()
}
