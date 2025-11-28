package main

import (
	"github.com/S-Sarim/GoApiProj/db"
	"github.com/S-Sarim/GoApiProj/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()
	server := gin.Default()

	routes.RegisterRoutes(server)

	server.Run(":8080")
}
