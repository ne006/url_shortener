package main

import (
  shrtApp "github.com/ne006/url_shortener/app"
)

var app shrtApp.App

func main(){
	app = shrtApp.App{}

  app.Run()
}