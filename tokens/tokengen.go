package tokens

import (
	"context"
	"github/sharmatanikesh/ecommerce/database"
	"log"
	"os"
	"time"

	jwt "github.com/dgrijalva/jwt-go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)



type SignedDetails struct {
	Email 	   string
	First_Name string
	Last_Name  string
	Uid        string
	jwt.StandardClaims
}

var UserData *mongo.Collection = database.UserData(database.Client,"Users")
var SECRET_KEY =os.Getenv("SECRET_KEY")

func TokenGenerator(email string, firstName string,lastName string,uuid string)(signedtoken string, signedrefreshtoken string,err error){
	claims:= &SignedDetails{
		Email: email,
		First_Name: firstName,
		Last_Name: lastName,
		Uid: uuid,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Local().Add(time.Hour*time.Duration(24)).Unix(),
		},
	}

	refreshClaims:= &SignedDetails{
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Local().Add(time.Hour*time.Duration(168)).Unix(),
		},
	}

	token, err :=jwt.NewWithClaims(jwt.SigningMethodHS256,claims).SignedString([]byte(SECRET_KEY))
	if err!=nil{
		return "", "", err
	}
	
	refreshtoken, err :=jwt.NewWithClaims(jwt.SigningMethodHS256,refreshClaims).SignedString([]byte(SECRET_KEY))
	if err!=nil{
		return "", "", err
	}

	return token, refreshtoken, nil
}


func ValidateToken(signetoken string)(claims *SignedDetails, msg string){

	token,err :=jwt.ParseWithClaims(signetoken,&SignedDetails{}, func(token *jwt.Token)(interface{}, error){
		return []byte(SECRET_KEY), nil
	})

	if err!=nil{ 
		msg=err.Error()
		return nil, msg
	}

	claims,ok := token.Claims.(*SignedDetails)
	if !ok{
		msg="Token is invalid"
		return nil, msg
	}
	
	if claims.ExpiresAt < time.Now().Local().Unix(){
		msg="Token is expired"
		return nil, msg
	}

	return claims, ""

}

func UpdateAllTokens(signedtoken string, signedrefreshtoken string, userid string) {
	var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
	var updateobj primitive.D
	updateobj = append(updateobj, bson.E{Key: "token", Value: signedtoken})
	updateobj = append(updateobj, bson.E{Key: "refresh_token", Value: signedrefreshtoken})
	updated_at, _ := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
	updateobj = append(updateobj, bson.E{Key: "updatedat", Value: updated_at})
	upsert := true
	filter := bson.M{"user_id": userid}
	opt := options.UpdateOptions{
		Upsert: &upsert,
	}
	_, err := UserData.UpdateOne(ctx, filter, bson.D{
		{Key: "$set", Value: updateobj},
	},
		&opt)
	defer cancel()
	if err != nil {
		log.Panic(err)
		return
	}

}