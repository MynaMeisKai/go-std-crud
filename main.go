package main

import (
	"gostd/mongo"
	"gostd/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main(){
	// init database function
	mongo.ConnectDatabase()

	//  init routes 
	r := gin.Default()

	r.LoadHTMLGlob("templates/*")
	routes.StudentRoutes(r)
	// routes.AdminRoutes(r)
	log.Println("server running....")

	r.Run(":8080")
}

