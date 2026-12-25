package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var users, joins, deletes *mongo.Collection

type UserDoc struct {
	ID       int64     `bson:"_id"`
	Banned   bool      `bson:"banned"`
	Token    string    `bson:"token"`
	TokenAt  time.Time `bson:"token_at"`
	Pending  string    `bson:"pending"`
	Verified time.Time `bson:"verified_until"`
}

type DeleteJob struct {
	ID      bson.ObjectID `bson:"_id,omitempty"`
	Chat    int64         `bson:"chat"`
	Msgs    []int         `bson:"msgs"`
	Payload string        `bson:"payload"`
	At      time.Time     `bson:"at"`
}

func initDB(ctx context.Context) error {
	c, err := mongo.Connect(options.Client().ApplyURI(env("DATABASE_URL")))
	if err != nil {
		return err
	}
	name := env("DATABASE_NAME")
	if name == "" {
		name = "filestore"
	}
	d := c.Database(name)
	users, joins, deletes = d.Collection("users"), d.Collection("joins"), d.Collection("deletes")
	if err := c.Ping(ctx, nil); err != nil {
		return err
	}
	store = d.Collection("settings")
	loadSettings()
	return nil
}

func setUser(id int64, fields bson.M) error {
	_, err := users.UpdateOne(context.Background(), bson.M{"_id": id},
		bson.M{"$set": fields}, options.UpdateOne().SetUpsert(true))
	return err
}

func getUser(id int64) (u UserDoc) {
	users.FindOne(context.Background(), bson.M{"_id": id}).Decode(&u)
	return
}

func saveJoinRequest(chat, user int64) {
	key := fmt.Sprintf("%d:%d", chat, user)
	joins.UpdateOne(context.Background(), bson.M{"_id": key},
		bson.M{"$set": bson.M{"at": time.Now()}}, options.UpdateOne().SetUpsert(true))
}

func hasJoinRequest(chat, user int64) bool {
	n, _ := joins.CountDocuments(context.Background(), bson.M{"_id": fmt.Sprintf("%d:%d", chat, user)})
	return n > 0
}

// deleteWorker survives restarts because jobs live in MongoDB.
func deleteWorker() {
	ctx := context.Background()
	for range time.Tick(5 * time.Second) {
		cur, err := deletes.Find(ctx, bson.M{"at": bson.M{"$lte": time.Now()}})
		if err != nil {
			continue
		}
		var jobs []DeleteJob
		cur.All(ctx, &jobs)
		for _, j := range jobs {
			api("deleteMessages", M{"chat_id": j.Chat, "message_ids": j.Msgs}, nil)
			send(j.Chat, "Previous files were deleted.", urlKeyboard("Get files again", deepLink(j.Payload)))
			deletes.DeleteOne(ctx, bson.M{"_id": j.ID})
		}
	}
}
