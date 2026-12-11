package boltdb

import (
	"jakegodsall/url-shortener/models"

	"github.com/boltdb/bolt"
)

type PathUrlRepository struct {
	db *bolt.DB
}

func NewPathUrlRepository(db *bolt.DB) *PathUrlRepository {
	return &PathUrlRepository{db: db}
}

func (r *PathUrlRepository) GetAll() ([]*models.PathUrl, error) {
	return nil, nil
}

func (r *PathUrlRepository) GetByPath(path string) (*models.PathUrl, error) {
	return nil, nil
}

func (r *PathUrlRepository) Insert(pathUrl models.PathUrl) error {
	return nil
}

func (r *PathUrlRepository) DeleteByPath(path string) error {
	return nil
}
