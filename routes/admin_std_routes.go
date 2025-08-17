package routes

import (
	"gostd/controllers"
	"gostd/middleware"

	"github.com/gin-gonic/gin"
)

func StudentRoutes(r *gin.Engine) {

	adminStds := r.Group("/admin")
	{
		// admins 
		adminStds.POST("/",controllers.CreateStudentData)
		adminStds.POST("/login",controllers.Login)
		
		// adminStds.POST("/", controllers.AdminPage)
		adminStds.Use(middleware.AdminOnly())

		adminStds.GET("/", controllers.AdminStudentsPage)

		// adminStds.GET("/students",controllers.GetStudentsData)

		adminStds.PATCH("/students/:id",controllers.UpdateStudentsData)
		adminStds.DELETE("/students/:id",controllers.DeleteStudentsData)
	}

}

// routes only for testing functions or methods ⬆⬆⬆⬆
