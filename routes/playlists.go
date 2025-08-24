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
	playlist_rows, err := sq.Select("uuid").From("playlists").RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to query playlists",
		})
		return
	}
	// Get the list of playlists, particularly their UUID
	playlists := make([]string, 0, 10)
	for playlist_rows.Next() {
		var uuid string
		playlist_rows.Scan(&uuid)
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

	songs := make([]string, 0, 10)
	rows, err := sq.Select("song_uuid").From("playlist_entry").Where(sq.Eq{"playlist_uuid": playlist_uuid}).RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to query playlist",
		})
	}
	// Get the list of songs, particularly their UUID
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
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to insert in playlist",
		})
	}
	c.String(http.StatusOK, "")
}
func DownloadPlaylist(c *gin.Context) {
	// Get all of the songs associated with this album
	playlist_uuid := c.Param("playlist_uuid")
	songs, err := sq.Select("song_uuid").From("playlist_entry").Where(sq.Eq{"playlist_uuid": playlist_uuid}).RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Unable to query playlist",
		})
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

	// Build the archive path and the archive itself
	archive_name := playlist_title + ".zip"
	archive_path := path.Join("/tmp", archive_name)
	archive, _ := os.Create(archive_path)

	zip_archive := zip.NewWriter(archive)

	// Go through every single song, querying it and adding it to the archive
	for songs.Next() {
		var song_uuid string
		var title string

		// We get the song uuid
		songs.Scan(&song_uuid)
		// Get the song
		song := sq.Select("title").From("songs").Where(sq.Eq{"uuid": song_uuid}).RunWith(utils.DB).QueryRow()
		_ = song.Scan(&title)

		// Create the filename and the path
		song_filename := song_uuid + ".flac"
		song_path := path.Join(utils.Config.SongsDir, song_filename)
		archive_filename := title + ".flac"

		flac, _ := os.Open(song_path)

		entry, _ := zip_archive.Create(archive_filename)
		io.Copy(entry, flac)

		flac.Close()
	}

	zip_archive.Close()
	archive.Close()
	c.FileAttachment(archive_path, archive_name)
}
