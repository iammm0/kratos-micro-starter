package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

// Order 订单领域模型
type Order struct {
	ID          int64
	UserID      int64
	Username    string
	ProductName string
	Quantity    int32
	Price       float64
	TotalAmount float64
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// User 用户信息（跨服务调用获取）
type User struct {
	ID       int64
	Username string
	Email    string
}

// OrderRepo 订单数据仓库接口
type OrderRepo interface {
	Create(ctx context.Context, order *Order) (*Order, error)
	Get(ctx context.Context, id int64) (*Order, error)
	List(ctx context.Context, userID int64, page, pageSize int) ([]*Order, int, error)
}

// UserReader 用户信息读取接口（通过 gRPC 调用 User 服务）
type UserReader interface {
	GetUser(ctx context.Context, id int64) (*User, error)
}

// EventSender 事件发送接口（通过 Kafka 发送订单事件）
type EventSender interface {
	SendOrderCreated(ctx context.Context, order *Order) error
}

// OrderUsecase 订单业务逻辑
type OrderUsecase struct {
	repo   OrderRepo
	user   UserReader
	event  EventSender
	log    *log.Helper
}

// NewOrderUsecase 创建订单业务逻辑实例
func NewOrderUsecase(repo OrderRepo, user UserReader, event EventSender, logger log.Logger) *OrderUsecase {
	return &OrderUsecase{
		repo:  repo,
		user:  user,
		event: event,
		log:   log.NewHelper(logger),
	}
}

// Create 创建订单
func (uc *OrderUsecase) Create(ctx context.Context, order *Order) (*Order, error) {
	uc.log.WithContext(ctx).Infof("CreateOrder: user_id=%d, product=%s", order.UserID, order.ProductName)

	// 验证用户是否存在
	user, err := uc.user.GetUser(ctx, order.UserID)
	if err != nil {
		return nil, err
	}
	order.Username = user.Username

	// 计算总金额
	order.TotalAmount = order.Price * float64(order.Quantity)
	order.Status = "pending"

	// 保存订单
	result, err := uc.repo.Create(ctx, order)
	if err != nil {
		return nil, err
	}

	// 异步发送订单创建事件到 Kafka
	go func() {
		if err := uc.event.SendOrderCreated(context.Background(), result); err != nil {
			uc.log.Errorf("send order created event error: %v", err)
		}
	}()

	return result, nil
}

// Get 获取订单详情（附带用户信息）
func (uc *OrderUsecase) Get(ctx context.Context, id int64) (*Order, error) {
	order, err := uc.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// 获取用户信息
	user, err := uc.user.GetUser(ctx, order.UserID)
	if err != nil {
		uc.log.WithContext(ctx).Warnf("get user info error: %v", err)
	} else {
		order.Username = user.Username
	}

	return order, nil
}

// List 获取订单列表
func (uc *OrderUsecase) List(ctx context.Context, userID int64, page, pageSize int) ([]*Order, int, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return uc.repo.List(ctx, userID, page, pageSize)
}
