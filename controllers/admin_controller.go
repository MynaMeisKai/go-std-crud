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
	"golang.org/x/crypto/bcrypt"
)
var jwtKey = []byte("my_secret_key")

func AdminStudentsPage(c *gin.Context) {
	var stds []models.User

	cursor, err := mongo.StudentsData.Find(context.TODO(), bson.M{})
	if err != nil {
		c.String(http.StatusInternalServerError, "Error fetching students data")
		return
	}
	if err := cursor.All(context.TODO(), &stds); err != nil {
		c.String(http.StatusInternalServerError, "Error decoding students data")
		return
	}

	c.HTML(http.StatusOK, "admin_stds.html", gin.H{
		"students": stds,
	})
}

func AdminPage(c *gin.Context)  {
	var admins models.User
	var ex models.User

	if err := c.BindJSON(&admins); err != nil {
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
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(admins.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error hashing password"})
		return
	}
	admins.Password = string(hashedPwd)
	admins.ID = uuid.NewString()
	admins.Roles = "admin"
	
	_,err = mongo.StudentsData.InsertOne(context.TODO(), admins)
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error" : "failed to insert"})
	}

	c.JSON(http.StatusCreated,admins)
	
}