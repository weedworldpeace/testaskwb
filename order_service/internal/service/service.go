package service

import (
	"encoding/json"
	"errors"
)

type RepositoryInterface interface {
	GetOrder(string) ([]byte, error)
	CreateOrder([]byte) error
}

type Service struct {
	repository RepositoryInterface
}

func (s *Service) CreateOrder(data []byte) error {
	if !json.Valid(data) {
		return errors.New("invalid json")
	}
	return s.repository.CreateOrder(data)
}

func (s *Service) GetOrder(uid string) ([]byte, error) {
	return s.repository.GetOrder(uid)
}

func New(repo RepositoryInterface) *Service {
	return &Service{repo}
}
