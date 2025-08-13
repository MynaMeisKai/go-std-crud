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
	routes.StudentRoutes(r)

	log.Println("server running....")

	r.Run(":8080")
}

