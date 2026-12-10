package service

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	pb "marketplace/api/proto"
)

type inventoryAdapter struct {
	client pb.InventoryClient
}

func NewInventoryAdapter(client pb.InventoryClient) InventoryClient {
	return &inventoryAdapter{client: client}
}

func (a *inventoryAdapter) CheckStock(ctx context.Context, itemID int64, qty int32) (*pb.CheckStockResponse, error) {
	response, err := a.client.CheckStock(ctx, &pb.CheckStockRequest{ItemId: itemID, Qty: qty})
	if status.Code(err) == codes.NotFound {
		return &pb.CheckStockResponse{}, nil
	}
	return response, err
}
