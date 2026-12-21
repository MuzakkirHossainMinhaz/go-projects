package sqlite

import (
	"StudentsAPI/internal/config"
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

type Storage struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Storage, error) {
	db, err := sql.Open("sqlite3", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		age INTEGER
	);`)
	if err != nil {
		return nil, err
	}

	return &Storage{
		Db: db,
	}, nil
}
