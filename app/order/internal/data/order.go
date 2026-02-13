package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	userv1 "kratos-micro-starter/api/user/v1"
	"kratos-micro-starter/app/order/internal/biz"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
)

// OrderModel GORM 订单模型
type OrderModel struct {
	ID          int64   `gorm:"primaryKey;autoIncrement"`
	UserID      int64   `gorm:"index;not null"`
	ProductName string  `gorm:"size:256;not null"`
	Quantity    int32   `gorm:"not null"`
	Price       float64 `gorm:"not null"`
	TotalAmount float64 `gorm:"not null"`
	Status      string  `gorm:"size:32;not null;default:'pending'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName 表名
func (OrderModel) TableName() string {
	return "orders"
}

// --- OrderRepo 实现 ---

type orderRepo struct {
	data *Data
	log  *log.Helper
}

// NewOrderRepo 创建订单仓库
func NewOrderRepo(data *Data, logger log.Logger) biz.OrderRepo {
	return &orderRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *orderRepo) Create(ctx context.Context, order *biz.Order) (*biz.Order, error) {
	model := &OrderModel{
		UserID:      order.UserID,
		ProductName: order.ProductName,
		Quantity:    order.Quantity,
		Price:       order.Price,
		TotalAmount: order.TotalAmount,
		Status:      order.Status,
	}
	if err := r.data.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, err
	}
	return modelToOrder(model), nil
}

func (r *orderRepo) Get(ctx context.Context, id int64) (*biz.Order, error) {
	// 先查缓存
	cacheKey := orderCacheKey(id)
	cached, err := r.data.rdb.Get(ctx, cacheKey).Bytes()
	if err == nil {
		var order biz.Order
		if json.Unmarshal(cached, &order) == nil {
			return &order, nil
		}
	}

	var model OrderModel
	if err := r.data.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, err
	}

	order := modelToOrder(&model)

	// 写入缓存
	if data, err := json.Marshal(order); err == nil {
		r.data.rdb.Set(ctx, cacheKey, data, 15*time.Minute)
	}

	return order, nil
}

func (r *orderRepo) List(ctx context.Context, userID int64, page, pageSize int) ([]*biz.Order, int, error) {
	var models []OrderModel
	var total int64

	db := r.data.db.WithContext(ctx).Model(&OrderModel{})
	if userID > 0 {
		db = db.Where("user_id = ?", userID)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&models).Error; err != nil {
		return nil, 0, err
	}

	orders := make([]*biz.Order, 0, len(models))
	for _, m := range models {
		orders = append(orders, modelToOrder(&m))
	}

	return orders, int(total), nil
}

// --- UserReader 实现 (gRPC 调用 User 服务) ---

type userReader struct {
	data *Data
	log  *log.Helper
}

// NewUserReader 创建用户信息读取器（通过 gRPC）
func NewUserReader(data *Data, logger log.Logger) biz.UserReader {
	return &userReader{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userReader) GetUser(ctx context.Context, id int64) (*biz.User, error) {
	if r.data.userClient == nil {
		return &biz.User{ID: id, Username: "unknown"}, nil
	}

	reply, err := r.data.userClient.GetUser(ctx, &userv1.GetUserRequest{Id: id})
	if err != nil {
		return nil, fmt.Errorf("get user %d from user service: %w", id, err)
	}

	return &biz.User{
		ID:       reply.Id,
		Username: reply.Username,
		Email:    reply.Email,
	}, nil
}

// --- EventSender 实现 (Kafka) ---

type eventSender struct {
	data *Data
	log  *log.Helper
}

// NewEventSender 创建事件发送器（通过 Kafka）
func NewEventSender(data *Data, logger log.Logger) biz.EventSender {
	return &eventSender{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (s *eventSender) SendOrderCreated(ctx context.Context, order *biz.Order) error {
	if s.data.kafka == nil {
		s.log.WithContext(ctx).Warn("kafka producer not available, skip sending event")
		return nil
	}

	payload, err := json.Marshal(map[string]interface{}{
		"event":        "order_created",
		"order_id":     order.ID,
		"user_id":      order.UserID,
		"product_name": order.ProductName,
		"total_amount": order.TotalAmount,
		"status":       order.Status,
		"created_at":   order.CreatedAt,
	})
	if err != nil {
		return err
	}

	msg := &sarama.ProducerMessage{
		Topic: s.data.kafkaTopic,
		Key:   sarama.StringEncoder(fmt.Sprintf("order-%d", order.ID)),
		Value: sarama.ByteEncoder(payload),
	}

	_, _, err = s.data.kafka.SendMessage(msg)
	if err != nil {
		return fmt.Errorf("send kafka message: %w", err)
	}

	s.log.WithContext(ctx).Infof("order created event sent: order_id=%d", order.ID)
	return nil
}

// --- 辅助函数 ---

func orderCacheKey(id int64) string {
	return fmt.Sprintf("order:info:%d", id)
}

func modelToOrder(m *OrderModel) *biz.Order {
	return &biz.Order{
		ID:          m.ID,
		UserID:      m.UserID,
		ProductName: m.ProductName,
		Quantity:    m.Quantity,
		Price:       m.Price,
		TotalAmount: m.TotalAmount,
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
