package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"
)

type Bookmark struct {
	ID    int    `json:"id"`
	Title string `json:"title" binding:"required"`
	URL   string `json:"url" binding:"required,url"`
}

var (
	bookmarksMu sync.RWMutex
	bookmarks   = []Bookmark{
		{ID: 1, Title: "Go", URL: "https://go.dev"},
		{ID: 2, Title: "Go Docs", URL: "https://go.dev/docs"},
	}
	nextID = 3
)

func setupRouter() *gin.Engine {
	router := gin.Default()

	// root route
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to Bookmarks API!",
		})
	})

	// get all bookmarks
	router.GET("/bookmarks", func(c *gin.Context) {
		bookmarksMu.RLock()
		defer bookmarksMu.RUnlock()
		c.JSON(http.StatusOK, bookmarks)
	})

	// get a single bookmark
	router.GET("/bookmarks/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}

		bookmarksMu.RLock()
		defer bookmarksMu.RUnlock()
		for _, bookmark := range bookmarks {
			if bookmark.ID == id {
				c.JSON(http.StatusOK, bookmark)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Bookmark not found"})
	})

	// create a bookmark
	router.POST("/bookmarks", func(c *gin.Context) {
		var newBookmark Bookmark

		if err := c.ShouldBindJSON(&newBookmark); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		bookmarksMu.Lock()
		newBookmark.ID = nextID
		nextID++
		bookmarks = append(bookmarks, newBookmark)
		bookmarksMu.Unlock()
		c.JSON(http.StatusCreated, newBookmark)
	})

	// update a bookmark
	router.PUT("/bookmarks/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}

		var updatedBookmark Bookmark
		if err := c.ShouldBindJSON(&updatedBookmark); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
			return
		}

		bookmarksMu.Lock()
		defer bookmarksMu.Unlock()
		for i, bookmark := range bookmarks {
			if bookmark.ID == id {
				updatedBookmark.ID = id
				bookmarks[i] = updatedBookmark
				c.JSON(http.StatusOK, updatedBookmark)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Bookmark not found"})
	})

	// delete a bookmark
	router.DELETE("/bookmarks/:id", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
			return
		}

		bookmarksMu.Lock()
		defer bookmarksMu.Unlock()
		for i, bookmark := range bookmarks {
			if bookmark.ID == id {
				bookmarks = append(bookmarks[:i], bookmarks[i+1:]...)
				c.Status(http.StatusNoContent)
				return
			}
		}
		c.JSON(http.StatusNotFound, gin.H{"error": "Bookmark not found"})
	})

	return router
}

func serverAddress() string {
	if port := os.Getenv("PORT"); port != "" {
		return ":" + port
	}
	return ":8080"
}

func main() {
	router := setupRouter()
	if err := router.Run(serverAddress()); err != nil {
		log.Fatal(err)
	}
}
