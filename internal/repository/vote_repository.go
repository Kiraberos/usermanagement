package repository

import (
	"context"
	"errors"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"task-4.1-user-management/internal/models"
)

var (
	ErrVoteNotFound = errors.New("vote not found")
	ErrRateLimited  = errors.New("rate limited: can only vote once per minute")
	ErrSelfVote     = errors.New("cannot vote for yourself")
	ErrAlreadyVoted = errors.New("cannot vote twice for the same profile")
)

type VoteRepository interface {
	Vote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue) error
	Withdraw(ctx context.Context, userID, targetID primitive.ObjectID) error
	GetRating(ctx context.Context, targetID primitive.ObjectID) (int, error)
}

type MongoVoteRepository struct {
	collection *mongo.Collection
	userColl   *mongo.Collection
}

func NewMongoVoteRepository(db *mongo.Database, votesCollection, usersCollection string) *MongoVoteRepository {
	repo := &MongoVoteRepository{
		collection: db.Collection(votesCollection),
		userColl:   db.Collection(usersCollection),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := repo.ensureIndexes(ctx); err != nil {
		log.Fatal("failed to ensure indexes: " + err.Error())
	}
	return repo
}

func (r *MongoVoteRepository) Vote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue) error {
	if userID == targetID {
		return ErrSelfVote
	}

	var targetUser bson.M
	err := r.userColl.FindOne(ctx, bson.M{"_id": targetID, "deleted_at": nil}).Decode(&targetUser)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return ErrUserNotFound
		}
		return err
	}

	now := time.Now()

	var existingVote models.Vote
	err = r.collection.FindOne(ctx, bson.M{
		"user_id":   userID,
		"target_id": targetID,
	}).Decode(&existingVote)

	if err == nil {
		if now.Sub(existingVote.LastVote) < time.Minute {
			return ErrRateLimited
		}

		if existingVote.Value == value {
			return ErrAlreadyVoted
		}

		update := bson.M{
			"$set": bson.M{
				"value":      value,
				"updated_at": now,
				"last_vote":  now,
			},
		}

		_, err = r.collection.UpdateOne(ctx,
			bson.M{"user_id": userID, "target_id": targetID},
			update)
		return err
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		return err
	}

	vote := models.Vote{
		UserID:    userID,
		TargetID:  targetID,
		Value:     value,
		CreatedAt: now,
		UpdatedAt: now,
		LastVote:  now,
	}

	_, err = r.collection.InsertOne(ctx, vote)
	return err
}

func (r *MongoVoteRepository) Withdraw(ctx context.Context, userID, targetID primitive.ObjectID) error {
	result, err := r.collection.DeleteOne(ctx, bson.M{
		"user_id":   userID,
		"target_id": targetID,
	})

	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return ErrVoteNotFound
	}

	return nil
}

func (r *MongoVoteRepository) GetRating(ctx context.Context, targetID primitive.ObjectID) (int, error) {
	var targetUser bson.M
	err := r.userColl.FindOne(ctx, bson.M{"_id": targetID, "deleted_at": nil}).Decode(&targetUser)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return 0, ErrUserNotFound
		}
		return 0, err
	}

	pipeline := mongo.Pipeline{
		{
			{"$match", bson.D{{"target_id", targetID}}},
		},
		{
			{"$group", bson.D{
				{"_id", nil},
				{"total", bson.D{{"$sum", "$value"}}},
			}},
		},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, err
	}
	defer func(cursor *mongo.Cursor, ctx context.Context) {
		err := cursor.Close(ctx)
		if err != nil {
			_ = cursor.Close(context.Background())
		}
	}(cursor, ctx)

	type result struct {
		Total int `bson:"total"`
	}

	var results []result
	if err := cursor.All(ctx, &results); err != nil {
		return 0, err
	}

	if len(results) == 0 {
		return 0, nil // No votes yet, rating is 0
	}

	return results[0].Total, nil
}

func (r *MongoVoteRepository) ensureIndexes(ctx context.Context) error {
	indexModel := mongo.IndexModel{
		Keys: bson.D{
			{Key: "user_id", Value: 1},
			{Key: "target_id", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}

	_, err := r.collection.Indexes().CreateOne(ctx, indexModel)
	return err
}
