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
)

type VoteRepository interface {
	CreateVote(ctx context.Context, vote *models.Vote) error
	UpdateVote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue, lastVote time.Time) error
	GetVote(ctx context.Context, userID, targetID primitive.ObjectID) (*models.Vote, error)
	DeleteVote(ctx context.Context, userID, targetID primitive.ObjectID) error
	GetRating(ctx context.Context, targetID primitive.ObjectID) (int, error)
}

type MongoVoteRepository struct {
	collection *mongo.Collection
}

func NewMongoVoteRepository(db *mongo.Database, votesCollection string) *MongoVoteRepository {
	repo := &MongoVoteRepository{
		collection: db.Collection(votesCollection),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := repo.ensureIndexes(ctx); err != nil {
		log.Fatal("failed to ensure indexes: " + err.Error())
	}
	return repo
}

func (r *MongoVoteRepository) CreateVote(ctx context.Context, vote *models.Vote) error {
	_, err := r.collection.InsertOne(ctx, vote)
	return err
}

func (r *MongoVoteRepository) UpdateVote(ctx context.Context, userID, targetID primitive.ObjectID, value models.VoteValue, lastVote time.Time) error {
	update := bson.M{
		"$set": bson.M{
			"value":      value,
			"updated_at": time.Now(),
			"last_vote":  lastVote,
		},
	}

	result, err := r.collection.UpdateOne(ctx,
		bson.M{"user_id": userID, "target_id": targetID},
		update)

	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return ErrVoteNotFound
	}

	return nil
}

func (r *MongoVoteRepository) GetVote(ctx context.Context, userID, targetID primitive.ObjectID) (*models.Vote, error) {
	var vote models.Vote
	err := r.collection.FindOne(ctx, bson.M{
		"user_id":   userID,
		"target_id": targetID,
	}).Decode(&vote)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrVoteNotFound
		}
		return nil, err
	}

	return &vote, nil
}

func (r *MongoVoteRepository) DeleteVote(ctx context.Context, userID, targetID primitive.ObjectID) error {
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
	pipeline := mongo.Pipeline{
		{
			{Key: "$match", Value: bson.D{{Key: "target_id", Value: targetID}}},
		},
		{
			{Key: "$group", Value: bson.D{
				{Key: "_id", Value: nil},
				{Key: "total", Value: bson.D{{Key: "$sum", Value: "$value"}}},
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
			return
		}
	}(cursor, ctx)

	var result struct {
		Total int `bson:"total"`
	}

	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			return 0, err
		}
		return result.Total, nil
	}

	return 0, nil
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
