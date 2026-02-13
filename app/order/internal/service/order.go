package service

import (
	"context"

	v1 "kratos-micro-starter/api/order/v1"
	"kratos-micro-starter/app/order/internal/biz"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// OrderService 订单服务实现
type OrderService struct {
	v1.UnimplementedOrderServiceServer

	uc *biz.OrderUsecase
}

// NewOrderService 创建订单服务
func NewOrderService(uc *biz.OrderUsecase) *OrderService {
	return &OrderService{uc: uc}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(ctx context.Context, req *v1.CreateOrderRequest) (*v1.CreateOrderReply, error) {
	if req.UserId <= 0 || req.ProductName == "" || req.Quantity <= 0 || req.Price <= 0 {
		return nil, v1.ErrorOrderInvalidArgument("user_id, product_name, quantity and price are required")
	}

	order, err := s.uc.Create(ctx, &biz.Order{
		UserID:      req.UserId,
		ProductName: req.ProductName,
		Quantity:    req.Quantity,
		Price:       req.Price,
	})
	if err != nil {
		return nil, v1.ErrorOrderCreateFailed("create order failed: %v", err)
	}

	return &v1.CreateOrderReply{
		Id:          order.ID,
		UserId:      order.UserID,
		ProductName: order.ProductName,
		Quantity:    order.Quantity,
		Price:       order.Price,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
		CreatedAt:   timestamppb.New(order.CreatedAt),
	}, nil
}

// GetOrder 获取订单详情
func (s *OrderService) GetOrder(ctx context.Context, req *v1.GetOrderRequest) (*v1.GetOrderReply, error) {
	order, err := s.uc.Get(ctx, req.Id)
	if err != nil {
		return nil, v1.ErrorOrderNotFound("order %d not found", req.Id)
	}

	return &v1.GetOrderReply{
		Id:          order.ID,
		UserId:      order.UserID,
		Username:    order.Username,
		ProductName: order.ProductName,
		Quantity:    order.Quantity,
		Price:       order.Price,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
		CreatedAt:   timestamppb.New(order.CreatedAt),
		UpdatedAt:   timestamppb.New(order.UpdatedAt),
	}, nil
}

// ListOrder 获取订单列表
func (s *OrderService) ListOrder(ctx context.Context, req *v1.ListOrderRequest) (*v1.ListOrderReply, error) {
	orders, total, err := s.uc.List(ctx, req.UserId, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, v1.ErrorOrderCreateFailed("list orders failed: %v", err)
	}

	items := make([]*v1.GetOrderReply, 0, len(orders))
	for _, o := range orders {
		items = append(items, &v1.GetOrderReply{
			Id:          o.ID,
			UserId:      o.UserID,
			Username:    o.Username,
			ProductName: o.ProductName,
			Quantity:    o.Quantity,
			Price:       o.Price,
			TotalAmount: o.TotalAmount,
			Status:      o.Status,
			CreatedAt:   timestamppb.New(o.CreatedAt),
			UpdatedAt:   timestamppb.New(o.UpdatedAt),
		})
	}

	return &v1.ListOrderReply{
		Orders: items,
		Total:  int32(total),
	}, nil
}
