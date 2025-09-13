package database

import (
	"context"
	"errors"
	"github/sharmatanikesh/ecommerce/models"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var (
	ErrCantFindProduct =errors.New("can't find the product")
	ErrCantDecodeProducts =errors.New(" can't find the product")
	ErrUserIdNotValid =errors.New(" this user is not valid")
	ErrCantUpdateUser =errors.New("can't add this product to the cart")
	ErrCantRemoveItemCart =errors.New("was unable to get the item from the cart")
	ErrCantGetItem =errors.New("was unable to get the item from the cart")
	ErrCantBuyCartItem =errors.New("cannot update the purchase")
)

func AddProductToCart(ctx context.Context, productCollection, userCollection *mongo.Collection, productId primitive.ObjectID, userId string) error {
	searchFromDB ,err:= productCollection.Find(ctx,bson.M{"id":productId})
	if err!=nil{
		log.Println(err)
		return ErrCantFindProduct
	}

	 var productCart [] models.ProductUser

	 // what is happening here
	 err= searchFromDB.All(ctx,&productCart)
	 if err!=nil{ 
		log.Println(err)
		return ErrCantDecodeProducts
	 }

	 id, err := primitive.ObjectIDFromHex(userId)

	 if err!=nil {
		log.Println(err)
		return ErrUserIdNotValid
	 }

	  // what is happening here
	 filter:=bson.D{primitive.E{Key:"_id", Value:id}}
	 update := bson.D{{Key: "$push", Value: bson.D{primitive.E{Key: "usercart", Value: bson.D{{Key: "$each", Value: productCart}}}}}}

	 _,err = userCollection.UpdateOne(ctx,filter,update)

	 if err!=nil{
		return ErrCantUpdateUser
	 }
	 return nil
}

func RemoveCartItemt(ctx context.Context, productCollection, userCollection *mongo.Collection, productId primitive.ObjectID, userId string) error{
	id,err := primitive.ObjectIDFromHex(userId)
	if err!=nil{
		log.Println(err)
		return ErrUserIdNotValid
	}

	filter:=bson.D{primitive.E{Key:"_id", Value:id}}
	update:=bson.M{"pull":bson.M{"usercart":bson.M{"id":productId}}}

	_,err =userCollection.UpdateMany(ctx,filter,update)
	if err!=nil{
		log.Println(err)
		return ErrCantRemoveItemCart
	}
	return nil
}

func BuyItemFromCart(ctx context.Context, userCollection *mongo.Collection, userID string) error {
	id, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Println(err)
		return ErrUserIdNotValid
	}
	var getcartitems models.User
	var ordercart models.Order
	ordercart.Order_ID = primitive.NewObjectID()
	ordercart.Ordered_At = time.Now()
	ordercart.Order_Cart = make([]models.ProductUser, 0)
	ordercart.Payment_Method.COD = true
	unwind := bson.D{{Key: "$unwind", Value: bson.D{primitive.E{Key: "path", Value: "$usercart"}}}}
	grouping := bson.D{{Key: "$group", Value: bson.D{primitive.E{Key: "_id", Value: "$_id"}, {Key: "total", Value: bson.D{primitive.E{Key: "$sum", Value: "$usercart.price"}}}}}}
	currentresults, err := userCollection.Aggregate(ctx, mongo.Pipeline{unwind, grouping})
	ctx.Done()
	if err != nil {
		panic(err)
	}
	var getusercart []bson.M
	if err = currentresults.All(ctx, &getusercart); err != nil {
		panic(err)
	}
	var total_price int32
	for _, user_item := range getusercart {
		price := user_item["total"]
		total_price = price.(int32)
	}
	ordercart.Price = int(total_price)
	filter := bson.D{primitive.E{Key: "_id", Value: id}}
	update := bson.D{{Key: "$push", Value: bson.D{primitive.E{Key: "orders", Value: ordercart}}}}
	_, err = userCollection.UpdateMany(ctx, filter, update)
	if err != nil {
		log.Println(err)
	}
	err = userCollection.FindOne(ctx, bson.D{primitive.E{Key: "_id", Value: id}}).Decode(&getcartitems)
	if err != nil {
		log.Println(err)
	}
	filter2 := bson.D{primitive.E{Key: "_id", Value: id}}
	update2 := bson.M{"$push": bson.M{"orders.$[].order_list": bson.M{"$each": getcartitems.UserCart}}}
	_, err = userCollection.UpdateOne(ctx, filter2, update2)
	if err != nil {
		log.Println(err)
	}
	usercart_empty := make([]models.ProductUser, 0)
	filtered := bson.D{primitive.E{Key: "_id", Value: id}}
	updated := bson.D{{Key: "$set", Value: bson.D{primitive.E{Key: "usercart", Value: usercart_empty}}}}
	_, err = userCollection.UpdateOne(ctx, filtered, updated)
	if err != nil {
		return ErrCantBuyCartItem

	}
	return nil
}

func InstantBuyer(ctx context.Context, productCollection, userCollection *mongo.Collection, productId primitive.ObjectID, userId string) error{
 id, err:= primitive.ObjectIDFromHex(userId)
 if err!=nil{
	log.Println(err)
	return ErrUserIdNotValid
 }

 var productDetails models.ProductUser
 var orderDetails models.Order

 orderDetails.Ordered_At=time.Now()
 orderDetails.Order_ID=primitive.NewObjectID()
 orderDetails.Order_Cart=make([]models.ProductUser, 0)
 orderDetails.Payment_Method.COD=true
 err=productCollection.FindOne(ctx,bson.D{primitive.E{Key:"_id",Value: productId}}).Decode(&productDetails)
 if err!=nil{
	log.Println(err)
	return ErrCantGetItem
 }

 orderDetails.Price = int(*productDetails.Price)
 filter:=bson.D{primitive.E{Key:"_id",Value: id}}
 update:=bson.D{{Key:"$push",Value: bson.D{primitive.E{Key:"orders",Value: orderDetails}}}}
 _,err=userCollection.UpdateOne(ctx,filter,update)

 if err!=nil{
	log.Println(err)
	return ErrCantBuyCartItem
 }

 filter2 := bson.D{primitive.E{Key: "_id", Value: id}}
	update2 := bson.M{"$push": bson.M{"orders.$[].order_list": productDetails}}
	_, err = userCollection.UpdateOne(ctx, filter2, update2)
	if err != nil {
		log.Println(err)
	}
	return nil


}
