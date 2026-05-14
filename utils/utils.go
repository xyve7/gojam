package utils

import (
	"database/sql"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"path"
)

type GojamConfig struct {
	MusicDir     string
	SongsDir     string
	DatabasePath string
}

var Config GojamConfig
var DB *sql.DB

func InitDB(filename string) {
	var err error
	DB, err = sql.Open("sqlite3", filename)
	if err != nil {
		log.Fatalf("Unable to open database: %s", err.Error())
	}
}

func NewUUID() string {
	u := uuid.New()
	return u.String()
}
func CreateSongPath(dir string, uuid string) (string, string) {
	filename := uuid + ".flac"
	path := path.Join(dir, filename)
	return filename, path
}
