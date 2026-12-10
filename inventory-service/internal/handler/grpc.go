package handler

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "marketplace/api/proto"
	"marketplace/inventory-service/internal/model"
	"marketplace/inventory-service/internal/repo"
)

type itemGetter interface {
	Get(context.Context, int64) (*model.Item, error)
}

type GRPCHandler struct {
	pb.UnimplementedInventoryServer
	repo itemGetter
}

func NewGRPCHandler(r itemGetter) *GRPCHandler {
	return &GRPCHandler{repo: r}
}

func (h *GRPCHandler) CheckStock(ctx context.Context, req *pb.CheckStockRequest) (*pb.CheckStockResponse, error) {
	if req.GetItemId() <= 0 || req.GetQty() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "bad params")
	}

	it, err := h.repo.Get(ctx, req.ItemId)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "item not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	available := it.Qty >= req.Qty
	msg := "ok"
	if !available {
		msg = "not enough stock"
	}
	return &pb.CheckStockResponse{
		Available: available,
		Price:     it.Price,
		Message:   msg,
	}, nil
}

func (h *GRPCHandler) GetItem(ctx context.Context, req *pb.GetItemRequest) (*pb.GetItemResponse, error) {
	it, err := h.repo.Get(ctx, req.Id)
	if errors.Is(err, repo.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "item not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.GetItemResponse{Id: it.ID, Name: it.Name, Qty: it.Qty, Price: it.Price}, nil
}
