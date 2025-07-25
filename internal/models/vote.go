package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// VoteValue represents the possible values for a vote
type VoteValue int

const (
	Downvote VoteValue = -1
	Upvote   VoteValue = 1
)

type Vote struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID    primitive.ObjectID `json:"userId" bson:"user_id"`
	TargetID  primitive.ObjectID `json:"targetId" bson:"target_id"`
	Value     VoteValue          `json:"value" bson:"value" validate:"oneof=-1 1"`
	CreatedAt time.Time          `json:"createdAt" bson:"created_at"`
	UpdatedAt time.Time          `json:"updatedAt" bson:"updated_at"`
	LastVote  time.Time          `json:"lastVote" bson:"last_vote"`
}

type VoteRequest struct {
	Vote VoteValue `json:"vote" validate:"required,oneof=-1 1"`
}
