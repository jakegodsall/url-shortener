package main

import (
	"database/sql"
	"fmt"
	"jakegodsall/url-shortener/persistence"
	"jakegodsall/url-shortener/urlshort"
	"net/http"

	"github.com/boltdb/bolt"
	_ "github.com/mattn/go-sqlite3"
)


func main() {
	mux := defaultMux()

	// Build the MapHandler using the mux as the fallback
	pathsToUrls := map[string]string{
		"/urlshort-godoc": "https://godoc.org/github.com/gophercises/urlshort",
		"/yaml-godoc":     "https://godoc.org/gopkg.in/yaml.v2",
	}
	mapHandler := urlshort.MapHandler(pathsToUrls, mux)

	// Build the YAMLHandler using the mapHandler as the
	// fallback
	yaml := `
- path: /urlshort
  url: https://github.com/gophercises/urlshort
- path: /urlshort-final
  url: https://github.com/gophercises/urlshort/tree/solution
`
	yamlHandler, err := urlshort.YAMLHandler([]byte(yaml), mapHandler)
	if err != nil {
		panic(err)
	}

	json := `
[
  {
    "path": "/urlshort",
    "url": "https://github.com/gophercises/urlshort"
  },
  {
    "path": "/urlshort-final",
    "url": "https://github.com/gophercises/urlshort/tree/solution"
  }
]
`
	jsonHandler, err := urlshort.JSONHandler([]byte(json), yamlHandler)
	if err != nil {
		panic(err)
	}

	db, err := sql.Open("sqlite3", "database.sql")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	persistence.MigrateSQLiteDatabase(db)
	sqliteHandler, err := urlshort.SQLiteHandler(db , jsonHandler)

	bolt, err := bolt.Open("bolt.db", 0600, nil)
	if err != nil {
		panic(err)
	}
	defer bolt.Close()

	persistence.MigrateBoltDatabase(bolt)
	_, err = urlshort.BoltDBHandler(bolt, sqliteHandler)

	fmt.Println("Starting the server on :8080")
	http.ListenAndServe(":8080", sqliteHandler)
}

func defaultMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", hello)
	return mux
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world!")
}
