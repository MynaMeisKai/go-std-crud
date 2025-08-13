package controllers

import (
	"context"
	"gostd/models"
	"gostd/mongo"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
)

func GetStudentsData(c *gin.Context){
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
	var ex models.Student

	if err := c.BindJSON(&stds); err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error" : err.Error()})
		return
	}
	// check existing email 
	ferr := mongo.StudentsData.FindOne(context.TODO(),bson.M{"email":ex.Email}).Decode(&ex)

	if  ferr == nil {

		c.JSON(http.StatusConflict,gin.H{"error" : "email already exists","status" : false})

		log.Println("error ")

		return
	}

	stds.ID = uuid.NewString()
	// hasspass := 
	_,err := mongo.StudentsData.InsertOne(context.TODO(), stds)
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error" : "failed to insert"})
	}

	c.JSON(http.StatusCreated,stds)
}

func UpdateStudentsData(c *gin.Context){

	stdId := c.Param("id")

	var uptadatedData models.Student

	if err := c.BindJSON(&uptadatedData);err != nil {
		c.JSON(http.StatusConflict,gin.H{"error" : "failed to load data " + err.Error()})
		return
	}

	filters := bson.M{"id" : stdId}
	
	updateStudentData := bson.M{
				"$set" : bson.M{
						"name" 	: uptadatedData.Name,
						"age" 	: uptadatedData.Age,
						"email" : uptadatedData.Email,
				},
	}

	res, err := mongo.StudentsData.UpdateOne(context.TODO(),filters,updateStudentData)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error" : "falied to update data" + err.Error()})
		return
	}

	c.JSON(http.StatusOK,gin.H{"stauts" : true , "result" :res })

}



