package controllers

import (
	"context"
	"github/sharmatanikesh/ecommerce/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

//HashPassword

func HashPassword(password string) string{

}


//VerifyPassword
func VerifyPassword(password string, givenPassword string)(bool,string){

}


// Signup
func Signup() gin.HandlerFunc{
	return func( c * gin.Context){
		var ctx, cancel = context.WithTimeout(context.Background(),100*time.Second)
		defer cancel()

		var user models.User

		if err:=c.BindJSON(&user); err!=nil{
			c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
			return 
		}

		validationErr := Validate.Struct(user)

		if validationErr!=nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":validationErr})
			return 
		}

		count,err := UserCollection.CountDocuments(ctx,bson.M{"email":user.Email})
		if err!=nil{
			log.Panic(err)
			c.JSON(http.StatusInternalServerError,gin.H{"error":err})
		}

		if count>0{
			c.JSON(http.StatusBadRequest,gin.H{"error":"user already taken"})
		}

		UserCollection.CountDocuments(ctx,bson.M{"phone":user.Phone})
		defer cancel()

		if err!=nil{
			log.Panic(err)
			c.JSON(http.StatusInternalServerError,gin.H{"error":err})
			return 
		}

		if count >0{
			c.JSON(http.StatusBadRequest,gin.H{"error":err})
			return
		}

		password:= HashPassword(*user.Password)

		user.Password = &password
		 user.Created_At,_ = time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		 user.Updated_At,_= time.Parse(time.RFC3339,time.Now().Format(time.RFC3339))
		 user.User_Id = primitive.NewObjectID().Hex()
		 token, refreshToken ,_:=generate.TokenGenerator(*user.Email,*user.First_Name,*user.Last_Name,user.User_Id)
		 user.Token = &token
		 user.Refresh_Token = &refreshToken

		 user.UserCart = make([]models.ProductUser,0)
		 user.Address_Details = make([]models.Address,0)
		 user.Order_Status = make([]models.Order,0)
		_,insertErr :=UserCollection.InsertOne(ctx,user)

		if insertErr!=nil{
			c.JSON(http.StatusInternalServerError,gin.H{"error":"the user did not get created"})
			return
		}

		c.JSON(http.StatusCreated,"Successfully signed in!")

	}
}

//Login
func Login()gin.HandlerFunc{
	return func (c *gin.Context){
		var ctx, cancel = context.WithTimeout(context.Background(),10*time.Second)

		defer cancel()

		var user models.User
		if err:=c.BindJSON(&user);err!=nil{
			c.JSON(http.StatusBadRequest,gin.H{"error":err})
		}
	}
}

//ProducutViewerAdmin
func ProducutViewerAdmin()gin.HandlerFunc{

}

//searchProduct
func SearchProduct()gin.HandlerFunc{

}

//searchProductByQuery
func SearchProductByQuery()gin.HandlerFunc{

}