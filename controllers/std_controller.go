package controllers

import (
	"context"
	"gostd/models"
	"gostd/mongo"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
)

func SampleDATA(c *gin.Context){
	var stds []models.Student

	datas, err := mongo.StudentsData.Find(context.TODO(),bson.D{})
	if err != nil {
		c.JSON(http.StatusConflict,gin.H{"error" :  "failed to load datas " + err.Error()})
	}

	if err = datas.All(context.TODO(),&stds); err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error" : "failed to decode datas " + err.Error()})
	}
	
	c.JSON(http.StatusOK,stds)

}


func CreateStudentData(c *gin.Context){
	var stds models.Student

	if err := c.BindJSON(&stds); err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error" : err.Error()})
		return
	}

	stds.ID = uuid.NewString()
	_,err := mongo.StudentsData.InsertOne(context.TODO(), stds)
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error" : "failed to insert"})
	}

	c.JSON(http.StatusOK,stds)
}





