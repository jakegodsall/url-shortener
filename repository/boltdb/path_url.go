package boltdb

import (
	"errors"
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
	pathUrls := make([]*models.PathUrl, 0)

	err := r.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte("pathUrls"))
		if bucket == nil {
			return errors.New("bucket not found")
		}

		err := bucket.ForEach(func(k, v []byte) error {
			if v == nil {
				return nil
			}

			pathUrls = append(pathUrls, models.NewPathUrl(
				string(k),
				string(v),
			))

			return nil
		})

		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return pathUrls, nil
}

func (r *PathUrlRepository) GetByPath(path string) (*models.PathUrl, error) {
	var pathUrl *models.PathUrl

	err := r.db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte("pathUrls"))
		if bucket == nil {
			return errors.New("bucket does not exist")
		}

		url := bucket.Get([]byte(path))
		if url == nil {
			return errors.New("path not found")
		}

		pathUrl = models.NewPathUrl(path, string(url))

		return nil
	})

	if err != nil {
		return nil, err
	}

	return pathUrl, nil
}

func (r *PathUrlRepository) Insert(pathUrl models.PathUrl) error {
	return r.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte("pathUrls"))
		if bucket == nil {
			return errors.New("bucket does not exist")
		}

		key := []byte(pathUrl.Path)

		if bucket.Get(key) != nil {
			return errors.New("path already exists")
		}

		return bucket.Put(key, []byte(pathUrl.URL))
	})
}

func (r *PathUrlRepository) Upsert(pathUrl models.PathUrl) error {
	return r.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte("pathUrls"))
		if bucket == nil {
			return errors.New("bucket does not exist")
		}

		return bucket.Put([]byte(pathUrl.Path), []byte(pathUrl.URL))
	})
}

func (r *PathUrlRepository) DeleteByPath(path string) error {
	return r.db.Update(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte("pathUrls"))
		if bucket == nil {
			return errors.New("bucket does not exist")
		}

		return bucket.Delete([]byte(path))
	})
}
