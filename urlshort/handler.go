package urlshort

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/boltdb/bolt"
	"go.yaml.in/yaml/v3"
)

func MapHandler(pathsToUrls map[string]string, fallback http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if url, ok := pathsToUrls[path]; ok {
			http.Redirect(w, r, url, http.StatusFound)
			return
		}

		fallback.ServeHTTP(w, r)
	}
}

type pathUrl struct {
	Path string `yaml:"path" json:"path"`
	URL  string `yaml:"url"  json:"url"`
}

func YAMLHandler(yml []byte, fallback http.Handler) (http.HandlerFunc, error) {
	pus := []pathUrl{}

	err := yaml.Unmarshal(yml, &pus)
	if err != nil {
		return nil, errors.New("unable to parse yaml")
	}

	mapped := make(map[string]string)
	for _, pu := range pus {
		mapped[pu.Path] = pu.URL
	}

	res := MapHandler(mapped, fallback)
	return res, nil
}

func JSONHandler(payload []byte, fallback http.Handler) (http.HandlerFunc, error) {
	pus := []pathUrl{}

	err := json.Unmarshal(payload, &pus)
	if err != nil {
		return nil, errors.New("unable to parse json")
	}

	mapped := make(map[string]string)
	for _, pu := range pus {
		mapped[pu.Path] = pu.URL
	}

	res := MapHandler(mapped, fallback)
	return res, nil
}

func SQLiteHandler(db *sql.DB, fallback http.Handler) (http.HandlerFunc, error) {
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		row := db.QueryRow(`
			SELECT path, url FROM url_map
			WHERE path = ?
		`, path,
		)

		pu := pathUrl{}
		if err := row.Scan(
			&pu.Path,
			&pu.URL,
		); err != nil {
			fallback.ServeHTTP(w, r)
			return
		}

		http.Redirect(w, r, pu.URL, http.StatusFound)
	}, nil
}

func BoltDBHandler(db *bolt.DB, fallback http.Handler) (http.HandlerFunc, error) {
	return func(w http.ResponseWriter, r *http.Request) {
		db.View(func(tx *bolt.Tx) error {
			bucket := tx.Bucket([]byte("urls"))
			if bucket == nil {
				return fmt.Errorf("bucket not found")
			}

			value := bucket.Get([]byte("url:1"))
			if value == nil {
				return fmt.Errorf("key not found")
			}

			fmt.Println(string(value))
			return nil
		})
	}, nil
}
