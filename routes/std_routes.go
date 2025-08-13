package routes

import (
	"gostd/controllers"

	"github.com/gin-gonic/gin"
)

func StudentRoutes(r *gin.Engine) {

	stds := r.Group("/admin")
	{
		stds.GET("/students",controllers.SampleDATA)
		stds.POST("/students",controllers.CreateStudentData)
	}

}