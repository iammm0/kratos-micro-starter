package data

import (
	"context"

	userv1 "kratos-micro-starter/api/user/v1"
	"kratos-micro-starter/app/order/internal/conf"

	"github.com/IBM/sarama"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	gormPG "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewOrderRepo, NewUserReader, NewEventSender)

// Data 数据层封装
type Data struct {
	db         *gorm.DB
	rdb        *redis.Client
	kafka      sarama.SyncProducer
	kafkaTopic string
	userClient userv1.UserServiceClient
}

// NewData 创建数据层实例（PostgreSQL + Redis + Kafka + User gRPC Client）
func NewData(c *conf.Data, dis registry.Discovery, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(logger)

	// PostgreSQL
	db, err := gorm.Open(gormPG.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		helper.Errorf("failed to connect database: %v", err)
		return nil, nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	// AutoMigrate
	if err := db.AutoMigrate(&OrderModel{}); err != nil {
		helper.Errorf("failed to auto migrate: %v", err)
		return nil, nil, err
	}

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:         c.Redis.Addr,
		Password:     c.Redis.Password,
		DB:           int(c.Redis.Db),
		ReadTimeout:  c.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: c.Redis.WriteTimeout.AsDuration(),
	})

	// Kafka Producer
	kafkaConfig := sarama.NewConfig()
	kafkaConfig.Producer.Return.Successes = true
	kafkaConfig.Producer.RequiredAcks = sarama.WaitForAll
	kafkaConfig.Producer.Retry.Max = 3

	var producer sarama.SyncProducer
	kafkaTopic := "order-events"
	if c.Kafka != nil && len(c.Kafka.Brokers) > 0 {
		producer, err = sarama.NewSyncProducer(c.Kafka.Brokers, kafkaConfig)
		if err != nil {
			helper.Warnf("failed to connect kafka: %v, continuing without kafka", err)
		}
		if c.Kafka.Topic != "" {
			kafkaTopic = c.Kafka.Topic
		}
	}

	// User Service gRPC Client（通过 Etcd 服务发现）
	var userClient userv1.UserServiceClient
	if dis != nil {
		conn, err := grpc.DialInsecure(
			context.Background(),
			grpc.WithEndpoint("discovery:///user.service"),
			grpc.WithDiscovery(dis),
			grpc.WithMiddleware(
				tracing.Client(),
				recovery.Recovery(),
			),
		)
		if err != nil {
			helper.Warnf("failed to connect user service: %v", err)
		} else {
			userClient = userv1.NewUserServiceClient(conn)
		}
	}

	cleanup := func() {
		helper.Info("closing the data resources")
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
		_ = rdb.Close()
		if producer != nil {
			_ = producer.Close()
		}
	}

	return &Data{
		db:         db,
		rdb:        rdb,
		kafka:      producer,
		kafkaTopic: kafkaTopic,
		userClient: userClient,
	}, cleanup, nil
}
