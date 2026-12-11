package repository

import "jakegodsall/url-shortener/models"

type PathUrlRepository interface {
	GetAll() ([]*models.PathUrl, error)
	GetByPath(path string) (*models.PathUrl, error)
	Insert(models.PathUrl) error
	Upsert(models.PathUrl) error
	DeleteByPath(path string) error
}
