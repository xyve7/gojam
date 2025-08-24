package routes

import (
	"gojam/utils"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"os"
)

func StreamSong(c *gin.Context) {
	// Get the song UUID
	song_uuid := c.Param("song_uuid")

	// We open it here, so if there is an error, we can handle it
	_, song_path := utils.CreatePath(utils.Config.SongsDir, song_uuid)
	file, err := os.Open(song_path)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Song not found",
		})
		return
	}

	// The file DOES exist
	c.Header("Content-Type", "audio/flac")
	ch := make(chan []byte)
	go func() {
		defer close(ch)

		// Chunk we will copy in
		data := make([]byte, 4096)

		// Read the file
		n, err := file.Read(data)
		for err != io.EOF {
			// Create a new chunk so we can send it over the channel
			chunk := make([]byte, n)
			copy(chunk, data[:n])
			ch <- chunk

			n, err = file.Read(data)
		}

		file.Close()
	}()

	// Stream the data
	c.Stream(func(w io.Writer) bool {
		data, ok := <-ch
		if !ok {
			return false
		} else {
			w.Write(data)
			return true
		}
	})
}
