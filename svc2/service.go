package svc2

import (
	"context"

	"framework.encore.dev/v2/api"
	"sdk.encore.dev/v2/storage/postgres"
)

var DB = postgres.NewDatabase("svc2", postgres.DatabaseConfig{
	Migrations: "./migrations",
})

type Service struct{}

type CreateItemRequest struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type CreateItemResponse struct {
	ID int64 `json:"id"`
}

var API = api.Service[*Service]{
	Routes: api.Routes[*Service]{
		"POST /api/v1/svc2/items": {
			Handle: api.Handler((*Service).CreateItem),
		},
	},
}

func (s *Service) CreateItem(ctx context.Context, req *CreateItemRequest) (*CreateItemResponse, error) {
	var id int64
	err := DB.Write().QueryRow(
		ctx,
		"INSERT INTO items (user_id, name) VALUES ($1, $2) RETURNING id",
		req.UserID,
		req.Name,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &CreateItemResponse{ID: id}, nil
}
