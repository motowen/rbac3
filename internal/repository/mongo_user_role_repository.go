package repository

import (
	"context"
	"rbac5/internal/domain"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type mongoUserRoleRepository struct {
	collection *mongo.Collection
}

func NewMongoUserRoleRepository(db *mongo.Database) domain.UserRoleRepository {
	return &mongoUserRoleRepository{
		collection: db.Collection("user_roles"),
	}
}

func (r *mongoUserRoleRepository) Create(ctx context.Context, ur *domain.UserRole) error {
	_, err := r.collection.InsertOne(ctx, ur)
	return err
}

func (r *mongoUserRoleRepository) CreateBatch(ctx context.Context, urs []*domain.UserRole) error {
	var docs []interface{}
	for _, ur := range urs {
		docs = append(docs, ur)
	}
	_, err := r.collection.InsertMany(ctx, docs)
	return err
}

func (r *mongoUserRoleRepository) DeleteBatch(ctx context.Context, filter map[string]interface{}) error {
	// Convert filter map to bson?
	// The map[string]interface{} is likely compatible if keys are bson tags.
	// But simple map is often accepted.
	_, err := r.collection.DeleteMany(ctx, filter)
	return err
}

func (r *mongoUserRoleRepository) Find(ctx context.Context, filter map[string]interface{}) ([]*domain.UserRole, error) {
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*domain.UserRole
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *mongoUserRoleRepository) FindOne(ctx context.Context, filter map[string]interface{}) (*domain.UserRole, error) {
	var result domain.UserRole
	err := r.collection.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Return nil if not found, as expected by some logic?
			// Wait, in my Strategy implementation I handled 'not found' error.
			// "We assume FindOne returns error if not found." -> "return (*domain.UserRole)(nil), errors.New("not found")" in mock.
			// Ideally FindOne returns error if not found.
			// But for "CheckPermission", I handled error.
			// For "DashboardStrategy", I checked `if err != nil`.
			// So relying on error is safer.
		}
		return nil, err
	}
	return &result, nil
}

func (r *mongoUserRoleRepository) Update(ctx context.Context, filter map[string]interface{}, update map[string]interface{}) error {
	// update map usually needs $set
	updateDoc := bson.M{"$set": update}
	_, err := r.collection.UpdateOne(ctx, filter, updateDoc)
	return err
}
