package routes

import (
	"gostd/controllers"

	"github.com/gin-gonic/gin"
)

func StudentRoutes(r *gin.Engine) {

	stds := r.Group("/admin")
	{
		stds.GET("/students",controllers.GetStudentsData)
		stds.POST("/students",controllers.CreateStudentData)
		stds.PATCH("/students/:id",controllers.UpdateStudentsData)
	}

}