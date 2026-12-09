package db

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	MaxGroupMembers = 4
	maxGroupNameLen = 64
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrUserExists    = errors.New("user already exists")
	ErrInvalidGroup  = errors.New("invalid group")
	ErrGroupNotFound = errors.New("group not found")
	ErrGroupFull     = errors.New("group is full")
	ErrAlreadyMember = errors.New("already a member")
	ErrNotMember     = errors.New("not a member of this group")
	ErrNotLeader     = errors.New("only the group leader can do this")
)

// EnsureIndexes creates the unique indexes and the member-cap validator.
// Call it once at startup, right after Connect.
//
// The unique indexes are what make CreateUser race-free: two concurrent
// signups with the same email cannot both succeed.
func (d *Database) EnsureIndexes(ctx context.Context) error {
	_, err := d.Users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("create users email index: %w", err)
	}

	_, err = d.Groups.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "secret_code", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("create groups secret_code index: %w", err)
	}

	// Defense in depth: even if a future update forgets the atomic filter in
	// JoinGroup, the database itself rejects a fifth or duplicate member.
	validator := bson.M{"$jsonSchema": bson.M{
		"bsonType": "object",
		"properties": bson.M{
			"members": bson.M{
				"bsonType":    "array",
				"maxItems":    MaxGroupMembers,
				"uniqueItems": true,
			},
		},
	}}
	err = d.DB.RunCommand(ctx, bson.D{
		{Key: "collMod", Value: d.Groups.Name()},
		{Key: "validator", Value: validator},
	}).Err()
	if err != nil {
		return fmt.Errorf("set groups validator: %w", err)
	}

	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func validateGroupName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if len(name) == 0 || len(name) > maxGroupNameLen {
		return "", fmt.Errorf("%w: name must be 1-%d characters", ErrInvalidGroup, maxGroupNameLen)
	}
	for _, r := range name {
		if r > unicode.MaxASCII || !unicode.IsPrint(r) {
			return "", fmt.Errorf("%w: name may only contain English letters, digits and basic punctuation", ErrInvalidGroup)
		}
	}
	return name, nil
}

// newSecretCode returns a 16-character code with 80 bits of entropy.
func newSecretCode() (string, error) {
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil { // crypto/rand, not math/rand
		return "", fmt.Errorf("generate secret code: %w", err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b), nil
}

func (d *Database) CreateUser(ctx context.Context, user UserModel) (*UserModel, error) {
	user.ID = bson.NilObjectID // let the driver generate it
	user.Email = normalizeEmail(user.Email)
	user.CreatedAt = time.Now().UTC().Truncate(time.Millisecond)

	result, err := d.Users.InsertOne(ctx, user)
	if mongo.IsDuplicateKeyError(err) {
		return nil, ErrUserExists
	}
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}

	id, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		return nil, fmt.Errorf("unexpected inserted ID type: %T", result.InsertedID)
	}
	user.ID = id

	return &user, nil
}

func (d *Database) GetUser(ctx context.Context, email string) (UserModel, error) {
	var user UserModel

	err := d.Users.FindOne(ctx, bson.M{"email": normalizeEmail(email)}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return UserModel{}, ErrUserNotFound
	}
	if err != nil {
		return UserModel{}, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}

// CreateGroup builds the group itself so callers can't supply their own
// secret code, member list, or timestamps. The leader is the first member.
func (d *Database) CreateGroup(ctx context.Context, name string, leader bson.ObjectID) (*Group, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxGroupNameLen {
		return nil, fmt.Errorf("%w: name must be 1-%d characters", ErrInvalidGroup, maxGroupNameLen)
	}
	if leader.IsZero() {
		return nil, fmt.Errorf("%w: missing leader", ErrInvalidGroup)
	}

	// A secret-code collision is astronomically unlikely, but the unique
	// index would reject it, so retry a few times instead of failing.
	for range 3 {
		code, err := newSecretCode()
		if err != nil {
			return nil, err
		}

		group := Group{
			Name:       name,
			SecretCode: code,
			Paid:       false,
			Selected:   false,
			Leader:     leader,
			Members:    []bson.ObjectID{leader}, // never nil (nil encodes as BSON null)
			CreatedAt:  time.Now().UTC().Truncate(time.Millisecond),
		}

		result, err := d.Groups.InsertOne(ctx, group)
		if mongo.IsDuplicateKeyError(err) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("insert group: %w", err)
		}

		id, ok := result.InsertedID.(bson.ObjectID)
		if !ok {
			return nil, fmt.Errorf("unexpected inserted ID type: %T", result.InsertedID)
		}
		group.ID = id

		return &group, nil
	}

	return nil, errors.New("insert group: could not generate a unique secret code")
}

// JoinGroup adds userID to the group with the given secret code.
//
// The member cap is enforced inside the update filter, so check and write
// happen as one atomic operation on a single document. Two simultaneous
// joins for the last slot cannot both succeed, with no mutex or transaction.
func (d *Database) JoinGroup(ctx context.Context, secretCode string, userID bson.ObjectID) (*Group, error) {
	secretCode = normalizeCode(secretCode)

	filter := bson.M{
		"secret_code": secretCode,
		// No element at index MaxGroupMembers-1 means fewer than 4 members.
		fmt.Sprintf("members.%d", MaxGroupMembers-1): bson.M{"$exists": false},
		// The user isn't already in the array.
		"members": bson.M{"$ne": userID},
	}
	update := bson.M{"$push": bson.M{"members": userID}}

	var group Group
	err := d.Groups.FindOneAndUpdate(ctx, filter, update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&group)
	if err == nil {
		return &group, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("join group: %w", err)
	}

	// The atomic update matched nothing. Look up why, purely to pick the
	// right error. This read is not part of the race-safety guarantee.
	var existing Group
	err = d.Groups.FindOne(ctx, bson.M{"secret_code": secretCode}).Decode(&existing)
	switch {
	case errors.Is(err, mongo.ErrNoDocuments):
		return nil, ErrGroupNotFound
	case err != nil:
		return nil, fmt.Errorf("join group: %w", err)
	case slices.Contains(existing.Members, userID):
		return nil, ErrAlreadyMember
	default:
		return nil, ErrGroupFull
	}
}

// groupExists is only used to pick the right error after an atomic write
// matched nothing. It is not part of any race-safety guarantee.
func (d *Database) groupExists(ctx context.Context, groupID bson.ObjectID) (bool, error) {
	err := d.Groups.FindOne(ctx, bson.M{"_id": groupID},
		options.FindOne().SetProjection(bson.M{"_id": 1}),
	).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// LeaveGroup removes userID from the group. If userID is the leader, the whole
// group is deleted instead, and groupDeleted is true.
//
// Each step is a single atomic write whose filter carries the permission
// check, so there is no read-then-write window. The leader field is never
// modified after creation, so the two steps can't disagree about who leads.
func (d *Database) LeaveGroup(ctx context.Context, groupID, userID bson.ObjectID) (groupDeleted bool, err error) {
	// Step 1: the leader leaving deletes the group.
	res, err := d.Groups.DeleteOne(ctx, bson.M{"_id": groupID, "leader": userID})
	if err != nil {
		return false, fmt.Errorf("leave group: %w", err)
	}
	if res.DeletedCount == 1 {
		return true, nil
	}

	// Step 2: a regular member leaving. Leader excluded so the leader can
	// never be pulled out and leave the group without one.
	upd, err := d.Groups.UpdateOne(ctx,
		bson.M{
			"_id":     groupID,
			"members": userID,
			"leader":  bson.M{"$ne": userID},
		},
		bson.M{"$pull": bson.M{"members": userID}},
	)
	if err != nil {
		return false, fmt.Errorf("leave group: %w", err)
	}
	if upd.MatchedCount == 1 {
		return false, nil
	}

	exists, err := d.groupExists(ctx, groupID)
	if err != nil {
		return false, fmt.Errorf("leave group: %w", err)
	}
	if !exists {
		return false, ErrGroupNotFound
	}
	return false, ErrNotMember
}

// DeleteGroup deletes the group. Only the leader may do this.
func (d *Database) DeleteGroup(ctx context.Context, groupID, requester bson.ObjectID) error {
	res, err := d.Groups.DeleteOne(ctx, bson.M{"_id": groupID, "leader": requester})
	if err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	if res.DeletedCount == 1 {
		return nil
	}

	exists, err := d.groupExists(ctx, groupID)
	if err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	if !exists {
		return ErrGroupNotFound
	}
	return ErrNotLeader
}

// RenameGroup changes the group name. Only the leader may do this.
func (d *Database) RenameGroup(ctx context.Context, groupID, requester bson.ObjectID, newName string) (*Group, error) {
	newName, err := validateGroupName(newName)
	if err != nil {
		return nil, err
	}

	var group Group
	err = d.Groups.FindOneAndUpdate(ctx,
		bson.M{"_id": groupID, "leader": requester},
		bson.M{"$set": bson.M{"name": newName}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&group)
	if err == nil {
		return &group, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return nil, fmt.Errorf("rename group: %w", err)
	}

	exists, err := d.groupExists(ctx, groupID)
	if err != nil {
		return nil, fmt.Errorf("rename group: %w", err)
	}
	if !exists {
		return nil, ErrGroupNotFound
	}
	return nil, ErrNotLeader
}
