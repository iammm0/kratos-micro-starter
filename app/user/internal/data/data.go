package data

import (
	"kratos-micro-starter/app/user/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo)

// Data 数据层封装
type Data struct {
	db  *gorm.DB
	rdb *redis.Client
}

// NewData 创建数据层实例（PostgreSQL + Redis）
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	helper := log.NewHelper(logger)

	// PostgreSQL
	db, err := gorm.Open(postgres.Open(c.Database.Source), &gorm.Config{})
	if err != nil {
		helper.Errorf("failed to connect database: %v", err)
		return nil, nil, err
	}

	// 设置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	// AutoMigrate
	if err := db.AutoMigrate(&UserModel{}); err != nil {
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

	cleanup := func() {
		helper.Info("closing the data resources")
		if sqlDB != nil {
			_ = sqlDB.Close()
		}
		_ = rdb.Close()
	}

	return &Data{db: db, rdb: rdb}, cleanup, nil
}
