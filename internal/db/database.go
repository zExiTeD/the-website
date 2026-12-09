package db

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	dbName         = "CSBS_HACKATHON"
	connectTimeout = 15 * time.Second
)

type Database struct {
	Client *mongo.Client

	DB     *mongo.Database
	Users  *mongo.Collection
	Groups *mongo.Collection
}

// Connect opens the connection, verifies it with a ping, and makes sure the
// indexes and validators exist. MongoDB creates databases and collections
// lazily, so there is nothing to create by hand: creating the indexes in
// EnsureIndexes creates the collections as a side effect.
func Connect(mongoDBURI string) (*Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	// mongo.Connect does not actually reach the server; Ping does.
	client, err := mongo.Connect(options.Client().ApplyURI(mongoDBURI))
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("ping database: %w", err)
	}

	database := client.Database(dbName)
	d := &Database{
		Client: client,
		DB:     database,
		Users:  database.Collection("users"),
		Groups: database.Collection("groups"),
	}

	if err := d.EnsureIndexes(ctx); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("ensure indexes: %w", err)
	}

	slog.Info("Connected to database", "database", dbName)

	return d, nil
}

// Close disconnects from MongoDB. Call it on shutdown.
func (d *Database) Close(ctx context.Context) error {
	return d.Client.Disconnect(ctx)
}
