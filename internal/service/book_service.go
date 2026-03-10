package service

import (
	"ApiCrudGo/internal/model"
	"ApiCrudGo/internal/store"
	"errors"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{s}
}

func (s *Service) GetAllBooks() ([]*model.Libro, error) {
	return s.store.GetAll()
}

func (s *Service) GetBookById(id int) (*model.Libro, error) {
	return s.store.GetByID(id)
}

func (s *Service) CreateBook(libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("Necesitamos el titulo")
	}
	return s.store.Create(&libro)
}

func (s *Service) UpdateBook(id int, libro model.Libro) (*model.Libro, error) {
	if libro.Titulo == "" {
		return nil, errors.New("Necesitamos el titulo")
	}
	return s.store.Update(id, &libro)
}

func (s *Service) DeleteBook(id int) error {
	return s.store.Delete(id)
}
