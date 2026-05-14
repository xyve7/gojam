package routes

import (
	"archive/zip"
	"database/sql"
	"gojam/utils"
	"io"
	"net/http"
	"os"
	"path"

	sq "github.com/Masterminds/squirrel"
	"github.com/dhowden/tag"
	"github.com/gin-gonic/gin"
)

func GetAlbums(c *gin.Context) {
	// Query the database for every album
	rows, err := sq.Select("uuid").From("albums").RunWith(utils.DB).Query()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Get the list of albums, particularly their UUID
	albums := make([]string, 0, 10)
	for rows.Next() {
		var uuid string
		rows.Scan(&uuid)
		albums = append(albums, uuid)
	}
	c.JSON(http.StatusOK, gin.H{
		"albums": albums,
	})
}

func GetAlbumInfo(c *gin.Context) {
	// Get the album associated with the UUID
	album_uuid := c.Param("album_uuid")
	row := sq.Select("*").From("albums").Where(sq.Eq{"uuid": album_uuid}).RunWith(utils.DB).QueryRow()

	var (
		uuid         string
		title        string
		artist       string
		year         int
		total_tracks int
	)
	err := row.Scan(&uuid, &title, &artist, &year, &total_tracks)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Album not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"uuid":         uuid,
		"title":        title,
		"artist":       artist,
		"year":         year,
		"total_tracks": total_tracks,
	})
}

func GetSongsInAlbum(c *gin.Context) {
	// Get the songs inside the give album
	album_uuid := c.Param("album_uuid")
	rows, err := sq.Select("song_uuid").From("album_entry").Where(sq.Eq{"album_uuid": album_uuid}).RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Get the list of songs, particularly their UUID
	songs := make([]string, 0, 10)
	for rows.Next() {
		var uuid string
		rows.Scan(&uuid)
		songs = append(songs, uuid)
	}
	c.JSON(http.StatusOK, gin.H{
		"songs": songs,
	})

}

func DownloadAlbum(c *gin.Context) {
	// Get the songs inside the give album
	album_uuid := c.Param("album_uuid")
	songs, err := sq.Select("song_uuid").From("album_entry").Where(sq.Eq{"album_uuid": album_uuid}).RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Query the album for the title
	var album_title string
	album_row := sq.Select("title").From("albums").Where(sq.Eq{"uuid": album_uuid}).RunWith(utils.DB).QueryRow()
	err = album_row.Scan(&album_title)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Album not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Build the archive path
	temp_dir := os.TempDir()
	archive_name := album_title + ".zip"
	archive_path := path.Join(temp_dir, archive_name)

	// Build the archive and the zip writer
	archive, _ := os.Create(archive_path)
	zip_archive := zip.NewWriter(archive)

	// Go through every single song, querying it and adding it to the archive
	for songs.Next() {
		var (
			song_uuid  string
			song_title string
			flac       *os.File
			zip_entry  io.Writer
		)
		songs.Scan(&song_uuid)

		// Get the song title
		song := sq.Select("title").From("songs").Where(sq.Eq{"uuid": song_uuid}).RunWith(utils.DB).QueryRow()
		err = song.Scan(&song_title)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Song title not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		// Create the filename and the path
		_, song_path := utils.CreateSongPath(utils.Config.SongsDir, song_uuid)
		filename := song_title + ".flac"

		// Open the flac file
		flac, err = os.Open(song_path)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// Create the zip entry
		zip_entry, err = zip_archive.Create(filename)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// Copy the flac to the zip entry
		_, err = io.Copy(zip_entry, flac)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		flac.Close()
	}

	zip_archive.Close()
	archive.Close()

	// Send the attachment back
	c.FileAttachment(archive_path, archive_name)
}

func GetAlbumCover(c *gin.Context) {
	// Get the album UUID
	album_uuid := c.Param("album_uuid")

	// Get the first song and use that as the album cover
	var first_song_uuid string
	rows, err := sq.Select("song_uuid").From("album_entry").Where(sq.Eq{"album_uuid": album_uuid}).RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	rows.Next()
	rows.Scan(&first_song_uuid)

	// Load the flac
	_, first_song_path := utils.CreateSongPath(utils.Config.SongsDir, first_song_uuid)
	flac, err := os.Open(first_song_path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get the metadata
	metadata, err := tag.ReadFrom(flac)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get the cover
	cover := metadata.Picture()
	flac.Close()

	// Send the picture back
	c.Data(http.StatusOK, cover.MIMEType, cover.Data)
}
