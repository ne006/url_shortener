package app

import (
	"log"
  "net/http"
  
  "github.com/gin-gonic/gin"
  
  "github.com/ne006/url_shortener/db"
  
  "github.com/ne006/url_shortener/link"
)

type App struct {
	Router *gin.Engine
}

func (app *App) setupRouter() {
	if app.Router != nil {
		return
	}

	app.Router = gin.Default()

	app.Router.POST("/links", func(c *gin.Context){ app.createLink(c) })
  app.Router.GET("/links/:uid", func(c *gin.Context){ app.gotoLink(c) })
}

func (app *App) automigrateDB(){
	if app.Router != nil {
		return
	}

	db.Automigrate(&link.Link{})
}

func (app *App) Run(){
	app.automigrateDB()
	app.setupRouter()
	
	// Start server on port 8080 (default)
  // Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
  if err := app.Router.Run(); err != nil {
    log.Fatalf("failed to run server: %v", err)
  }
}

// Handlers
func (app *App) createLink(c *gin.Context){
  var aLink link.Link
  
  if err := c.ShouldBindJSON(&aLink); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
  }
  
  // Create
  if aLink, createErr := link.Create(c, aLink); createErr != nil {
    c.JSON(http.StatusUnprocessableEntity, gin.H{"error": createErr.Error()})
    return
  } else {
    c.JSON(http.StatusCreated, gin.H{"id": aLink.ID, "url": aLink.URL, "uid": aLink.UID})
    return
  }
}

func (app *App) gotoLink(c *gin.Context){
  aLink, err := link.Show(c, c.Param("uid"))

  if err != nil {
    c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
  } else {
    c.Redirect(http.StatusFound, aLink.URL)
  }
}