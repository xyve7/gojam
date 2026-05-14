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
	"github.com/gin-gonic/gin"
)

func GetPlaylists(c *gin.Context) {
	// Query the database for every song
	rows, err := sq.Select("uuid").From("playlists").RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Get the list of playlists, particularly their UUID
	playlists := make([]string, 0, 10)
	for rows.Next() {
		var uuid string
		rows.Scan(&uuid)
		playlists = append(playlists, uuid)
	}
	// Return all playlist UUIDS
	c.JSON(http.StatusOK, gin.H{
		"playlists": playlists,
	})
}
func CreatePlaylist(c *gin.Context) {
	playlist_uuid := utils.NewUUID()
	playlist_name := c.DefaultQuery("name", "Playlist")
	playlist_description := c.DefaultQuery("description", "This is a playlist!")

	_, err := sq.Insert("playlists").Columns("uuid", "title", "description").Values(playlist_uuid, playlist_name, playlist_description).RunWith(utils.DB).Exec()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Return the created playlist
	c.JSON(http.StatusOK, gin.H{
		"uuid": playlist_uuid,
	})
}
func PlaylistInfo(c *gin.Context) {
	playlist_uuid := c.Param("playlist_uuid")

	var (
		uuid        string
		title       string
		description string
	)

	row := sq.Select("*").From("playlists").Where(sq.Eq{"uuid": playlist_uuid}).RunWith(utils.DB).QueryRow()
	err := row.Scan(&uuid, &title, &description)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Song not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"uuid":        playlist_uuid,
		"title":       title,
		"description": description,
	})
}
func GetSongsInPlaylist(c *gin.Context) {
	// Query the database for every song
	playlist_uuid := c.Param("playlist_uuid")

	rows, err := sq.Select("song_uuid").From("playlist_entry").Where(sq.Eq{"playlist_uuid": playlist_uuid}).RunWith(utils.DB).Query()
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
func AddSongInPlaylist(c *gin.Context) {
	// Query the database for every song
	playlist_uuid := c.Param("playlist_uuid")
	song_uuid := c.Param("song_uuid")

	// INSERT INTO playlist_entry(playlist_uuid, song_uuid) VALUES(?, ?)
	_, err := sq.Insert("playlist_entry").Columns("playlist_uuid", "song_uuid").Values(playlist_uuid, song_uuid).RunWith(utils.DB).Exec()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.String(http.StatusOK, "")
}
func DownloadPlaylist(c *gin.Context) {
	// Get all of the songs associated with this album
	playlist_uuid := c.Param("playlist_uuid")
	songs, err := sq.Select("song_uuid").From("playlist_entry").Where(sq.Eq{"playlist_uuid": playlist_uuid}).RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Query the album for the title
	var playlist_title string
	playlist_row := sq.Select("title").From("playlists").Where(sq.Eq{"uuid": playlist_uuid}).RunWith(utils.DB).QueryRow()
	err = playlist_row.Scan(&playlist_title)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Playlist not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Build the archive path
	temp_dir := os.TempDir()
	archive_name := playlist_title + ".zip"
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

		// Get the song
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
