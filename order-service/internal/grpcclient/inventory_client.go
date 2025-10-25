package grpcclient

import (
	"context"
	"fmt"
	"time"

	pb "go-grpc-microservice/order-service/proto"

	"google.golang.org/grpc"
)

type InventoryClient struct {
	cli pb.InventoryServiceClient
}

type InventoryAPI interface {
	CheckStock(ctx context.Context, productID int32) (int32, error)
	ReserveStock(ctx context.Context, productID int32, qty int32) (bool, string, error)
}

func NewInventoryClient(addr string) (*InventoryClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := grpc.DialContext(ctx, addr, grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		return nil, err
	}
	return &InventoryClient{cli: pb.NewInventoryServiceClient(conn)}, nil
}

func (c *InventoryClient) CheckStock(ctx context.Context, productID int32) (int32, error) {
	sku := fmt.Sprintf("%d", productID)
	var lastErr error
	for i := 0; i < 3; i++ {
		tCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		resp, err := c.cli.CheckStock(tCtx, &pb.CheckStockRequest{ProductId: sku})
		cancel()
		if err == nil {
			return resp.Quantity, nil
		}
		lastErr = err
		time.Sleep(time.Duration(100*(1<<i)) * time.Millisecond)
	}
	return 0, fmt.Errorf("CheckStock failed after retries: %w", lastErr)
}

func (c *InventoryClient) ReserveStock(ctx context.Context, productID int32, qty int32) (bool, string, error) {
	sku := fmt.Sprintf("%d", productID)
	var lastErr error
	for i := 0; i < 3; i++ {
		tCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		resp, err := c.cli.ReserveStock(tCtx, &pb.ReserveStockRequest{ProductId: sku, Quantity: qty})
		cancel()
		if err == nil {
			return resp.Success, resp.Message, nil
		}
		lastErr = err
		time.Sleep(time.Duration(100*(1<<i)) * time.Millisecond)
	}
	return false, "", fmt.Errorf("ReserveStock failed after retries: %w", lastErr)
}
