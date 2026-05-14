package routes

import (
	"database/sql"
	"gojam/utils"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"

	sq "github.com/Masterminds/squirrel"
	"github.com/dhowden/tag"
	"github.com/gin-gonic/gin"
)

func GetSongs(c *gin.Context) {
	// Query the database for every song
	song_rows, err := sq.Select("uuid").From("songs").RunWith(utils.DB).Query()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// Get the list of songs, particularly their UUID
	songs := make([]string, 0, 10)
	for song_rows.Next() {
		var uuid string
		song_rows.Scan(&uuid)
		songs = append(songs, uuid)
	}
	// Return the UUID of songs
	c.JSON(http.StatusOK, gin.H{
		"songs": songs,
	})
}

func UploadSongs(c *gin.Context) {
	// Get the files uploaded
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save every song
	songs := form.File["songs"]
	song_uuids := make([]string, len(songs))
	for i, song := range songs {
		// Create a new UUID
		song_uuid := utils.NewUUID()
		song_uuids[i] = song_uuid

		// Create the path and save the file
		_, song_path := utils.CreateSongPath(utils.Config.SongsDir, song_uuid)
		c.SaveUploadedFile(song, song_path)

		// Load the flac
		flac, err := os.Open(song_path)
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

		// Unpack the track and disc information
		track_number, total_tracks := metadata.Track()
		disc_number, total_discs := metadata.Disc()

		// INSERT INTO songs(uuid, title, album, artist, composer, year, track_number, total_tracks, disc_number, total_discs) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		// Insert the song into the database
		_, err = sq.Insert("songs").
			Columns("uuid", "title", "album", "artist", "composer", "year", "track_number", "total_tracks", "disc_number", "total_discs").
			Values(
				song_uuid,
				metadata.Title(),
				metadata.Album(),
				metadata.Artist(),
				metadata.Composer(),
				metadata.Year(),
				track_number,
				total_tracks,
				disc_number,
				total_discs,
			).RunWith(utils.DB).Exec()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// We query and see if the album exists
		row := sq.Select("uuid").From("albums").Where(sq.Eq{"title": metadata.Album()}).RunWith(utils.DB).QueryRow()
		// We attempt to fetch the UUID
		var album_uuid string
		err = row.Scan(&album_uuid)
		// If we cannot fetch the UUID, album doesn't exist
		if err != nil {
			album_uuid = utils.NewUUID()
			// INSERT INTO albums(uuid, title, artist, year, total_tracks) VALUES(?, ?, ?, ?, ?)
			// Insert the newly created album
			_, err = sq.Insert("albums").
				Columns("uuid", "title", "artist", "year", "total_tracks").
				Values(
					album_uuid,
					metadata.Album(),
					metadata.Artist(),
					metadata.Year(),
					total_tracks,
				).RunWith(utils.DB).Exec()

			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}

		// INSERT INTO album_entry(album_uuid, song_uuid) VALUES(?, ?)
		// Add a song entry
		_, err = sq.Insert("album_entry").
			Columns("album_uuid", "song_uuid").
			Values(
				album_uuid,
				song_uuid,
			).RunWith(utils.DB).Exec()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		flac.Close()
	}
	// Return the ids
	c.JSON(http.StatusOK, gin.H{
		"uuids": song_uuids,
	})
}

func GetSongInfo(c *gin.Context) {
	// Get the UUID
	song_uuid := c.Param("song_uuid")
	song_row := sq.Select("*").From("songs").Where(sq.Eq{"uuid": song_uuid}).RunWith(utils.DB).QueryRow()

	var (
		uuid         string
		title        string
		album        string
		artist       string
		composer     string
		year         int
		track_number int
		total_tracks int
		disc_number  int
		total_discs  int
	)
	err := song_row.Scan(
		&uuid,
		&title,
		&album,
		&artist,
		&composer,
		&year,
		&track_number, &total_tracks,
		&disc_number, &total_discs,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Song not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"uuid":         uuid,
		"title":        title,
		"album":        album,
		"artist":       artist,
		"composer":     composer,
		"year":         year,
		"track_number": track_number,
		"total_tracks": total_tracks,
		"disc_number":  disc_number,
		"total_discs":  total_discs,
	})
}

func DownloadSong(c *gin.Context) {
	// Get the UUID
	song_uuid := c.Param("song_uuid")
	// We check if we want a pretty name, if we have an error, default to false
	pretty_name, err := strconv.ParseBool(c.DefaultQuery("pretty_name", "false"))
	if err != nil {
		pretty_name = false
	}

	// Create the filename and the path
	song_filename, song_path := utils.CreateSongPath(utils.Config.SongsDir, song_uuid)

	// If we are pretty printing, then we query the title
	// If not, we don't
	if pretty_name {
		// Query the title
		title_row := sq.Select("title").From("songs").Where(sq.Eq{"uuid": song_uuid}).RunWith(utils.DB).QueryRow()
		// Get the title of the file
		var title string
		err := title_row.Scan(&title)
		if err != nil {
			if err == sql.ErrNoRows {
				c.JSON(http.StatusNotFound, gin.H{"error": "Song not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			}
			return
		}

		filename := title + ".flac"
		c.FileAttachment(song_path, filename)
	} else {
		c.FileAttachment(song_path, song_filename)
	}
}

func DeleteSong(c *gin.Context) {
	// Get the UUID
	song_uuid := c.Param("song_uuid")
	_, err := sq.Delete("songs").Where(sq.Eq{"uuid": song_uuid}).RunWith(utils.DB).Exec()

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Song not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	// Get the flac file path
	flac_filename := song_uuid + ".flac"
	flac_path := path.Join(utils.Config.SongsDir, flac_filename)
	err = os.Remove(flac_path)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"uuid": song_uuid,
	})
}
