package main

import (
	"errors"
	"gojam/routes"
	"gojam/utils"
	"log"
	"os"
	"path"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/pelletier/go-toml/v2"
)

func runServer() {
	// Load the configuration
	userConfigDir, _ := os.UserConfigDir()
	configFile := path.Join(userConfigDir, "gojam", "config.toml")

	configData, err := os.ReadFile(configFile)
	if err != nil {
		log.Fatalf("Unable to read config: %s", err.Error())
	}

	err = toml.Unmarshal(configData, &utils.Config)
	if err != nil {
		log.Fatalf("Unable to unmarshal config: %s", err.Error())
	}

	// Start the server
	r := gin.Default()
	r.Use(cors.Default())

	// Load database
	utils.InitDB(utils.Config.DatabasePath)

	// Get the list of songs
	r.GET("/songs", routes.GetSongs)
	// Upload the song
	r.POST("/songs", routes.UploadSongs)
	// Get song information
	r.GET("/songs/:song_uuid", routes.GetSongInfo)
	// Delete a song
	r.DELETE("/songs/:song_uuid", routes.DeleteSong)
	// Get the actual song file
	r.GET("/songs/:song_uuid/download", routes.DownloadSong)

	// Get the list of albums
	r.GET("/albums", routes.GetAlbums)
	// Get the album information
	r.GET("/albums/:album_uuid", routes.GetAlbumInfo)
	// Get the songs in an album
	r.GET("/albums/:album_uuid/songs", routes.GetSongsInAlbum)
	// Download the entire album
	r.GET("/albums/:album_uuid/download", routes.DownloadAlbum)
	// Get the cover for the album
	r.GET("/albums/:album_uuid/cover", routes.GetAlbumCover)

	// Get the list of playlists
	r.GET("/playlists", routes.GetPlaylists)
	// Create a new playlist
	r.POST("/playlists", routes.CreatePlaylist)
	// Get the playlist information
	r.GET("/playlists/:playlist_uuid", routes.PlaylistInfo)
	// Get the songs in an playlist
	r.GET("/playlists/:playlist_uuid/songs", routes.GetSongsInPlaylist)
	// Add a song to a playlist
	r.POST("/playlists/:playlist_uuid/songs/:song_uuid", routes.AddSongInPlaylist)
	// Download the entire playlist
	r.GET("/playlists/:playlist_uuid/download", routes.DownloadPlaylist)

	// Stream audio
	r.GET("/stream/:song_uuid", routes.StreamSong)

	// Unimplemented for now
	// // Get the list of artists
	// r.GET("/artists", unimplemented)
	// // Get the information about an artist
	// r.GET("/artists/:id", unimplemented)
	// // Get the albums of an artist
	// r.GET("/artists/:id/albums", unimplemented)

	r.Run()
}

func setup() {
	// Some base paths
	userConfigDir, err := os.UserConfigDir()
	homeDir, _ := os.UserHomeDir()

	// All of the directories
	musicDir := path.Join(homeDir, ".gojam")
	configDir := path.Join(userConfigDir, "gojam")
	songsDir := path.Join(musicDir, "songs")

	// All of the files
	configFile := path.Join(configDir, "config.toml")
	databaseFile := path.Join(musicDir, "utils.DB")

	// Assign the config so it can be accessed globally
	utils.Config = utils.GojamConfig{
		MusicDir:     musicDir,
		SongsDir:     songsDir,
		DatabasePath: databaseFile,
	}

	// Create the directories
	if err = os.MkdirAll(musicDir, 0755); err != nil {
		log.Fatalf("Unable to create '%s': %s", musicDir, err.Error())
	}
	if err = os.MkdirAll(configDir, 0755); err != nil {
		log.Fatalf("Unable to create '%s': %s", configDir, err.Error())
	}
	if err = os.MkdirAll(songsDir, 0755); err != nil {
		log.Fatalf("Unable to create '%s': %s", songsDir, err.Error())
	}

	// Create the config file
	config, err := os.Create(configFile)
	if err != nil {
		log.Fatalf("Unable to create '%s': %s", configFile, err.Error())
	}

	// Marshal the config and write it
	configData, err := toml.Marshal(utils.Config)
	if err != nil {
		log.Fatalf("Unable to marshal config: %s", err.Error())
	}
	if _, err := config.Write(configData); err != nil {
		log.Fatalf("Unable to write config: %s", err.Error())
	}
	config.Close()

	// Create database
	database, err := os.Create(databaseFile)
	if err != nil {
		log.Fatalf("Unable to create '%s': %s", databaseFile, err.Error())
	}
	database.Close()

	// Open the utils and create some tables
	utils.InitDB(databaseFile)
	utils.DB.Exec(`
	CREATE TABLE songs (
		uuid           TEXT,
		title          TEXT,
		album          TEXT,
		artist         TEXT,
		composer       TEXT,
		year           INTEGER,
		track_number   INTEGER,
		total_tracks   INTEGER,
		disc_number    INTEGER,
		total_discs    INTEGER,
		UNIQUE(uuid)
	);
	`)

	utils.DB.Exec(`
	CREATE TABLE playlists (
		uuid         TEXT,
		title        TEXT,
		description  TEXT,
		UNIQUE(uuid)
	);
	`)

	utils.DB.Exec(`
	CREATE TABLE albums (
		uuid          TEXT,
		title         TEXT,
		artist        TEXT,
		year          INTEGER,
		total_tracks  INTEGER,
		UNIQUE(uuid),
		UNIQUE(title)
	);
	`)

	utils.DB.Exec(`
	CREATE TABLE playlist_entry (
		playlist_uuid  TEXT,
		song_uuid      TEXT,
		PRIMARY KEY(playlist_uuid, song_uuid),
		FOREIGN KEY(playlist_uuid) REFERENCES playlists(uuid),
		FOREIGN KEY(song_uuid) REFERENCES songs(uuid)
	);
	`)

	utils.DB.Exec(`
	CREATE TABLE album_entry (
		album_uuid  TEXT,
		song_uuid   TEXT,
		UNIQUE(album_uuid, song_uuid),
		PRIMARY KEY(album_uuid, song_uuid),
		FOREIGN KEY(album_uuid) REFERENCES albums(uuid),
		FOREIGN KEY(song_uuid) REFERENCES songs(uuid)
	);
	`)
	utils.DB.Close()
}
func main() {
	// When we first run the server, we start the setup
	// If the config files already exist, we skip the setup
	userConfigDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Unable to find user config folder: %s\n", err.Error())
	}

	// Check if the config file exists
	configFile := path.Join(userConfigDir, "gojam", "config.toml")
	if _, err = os.Stat(configFile); errors.Is(err, os.ErrNotExist) {
		// The config doesn't exist, launch setup
		setup()
	}
	// Run the server
	runServer()
}
