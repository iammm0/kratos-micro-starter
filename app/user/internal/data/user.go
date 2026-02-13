package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"kratos-micro-starter/app/user/internal/biz"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
)

// UserModel GORM 用户模型
type UserModel struct {
	ID        int64  `gorm:"primaryKey;autoIncrement"`
	Username  string `gorm:"uniqueIndex;size:64;not null"`
	Email     string `gorm:"uniqueIndex;size:128;not null"`
	Password  string `gorm:"size:256;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName 表名
func (UserModel) TableName() string {
	return "users"
}

type userRepo struct {
	data *Data
	log  *log.Helper
}

// NewUserRepo 创建用户仓库实例
func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) Create(ctx context.Context, user *biz.User) (*biz.User, error) {
	model := &UserModel{
		Username: user.Username,
		Email:    user.Email,
		Password: user.Password,
	}
	if err := r.data.db.WithContext(ctx).Create(model).Error; err != nil {
		return nil, err
	}
	return modelToUser(model), nil
}

func (r *userRepo) Get(ctx context.Context, id int64) (*biz.User, error) {
	// 先查 Redis 缓存
	cacheKey := userCacheKey(id)
	cached, err := r.data.rdb.Get(ctx, cacheKey).Bytes()
	if err == nil {
		var user biz.User
		if json.Unmarshal(cached, &user) == nil {
			return &user, nil
		}
	}

	// 缓存未命中，查数据库
	var model UserModel
	if err := r.data.db.WithContext(ctx).First(&model, id).Error; err != nil {
		return nil, err
	}

	user := modelToUser(&model)

	// 写入缓存
	if data, err := json.Marshal(user); err == nil {
		r.data.rdb.Set(ctx, cacheKey, data, 30*time.Minute)
	}

	return user, nil
}

func (r *userRepo) Update(ctx context.Context, user *biz.User) (*biz.User, error) {
	updates := map[string]interface{}{}
	if user.Username != "" {
		updates["username"] = user.Username
	}
	if user.Email != "" {
		updates["email"] = user.Email
	}
	if user.Password != "" {
		updates["password"] = user.Password
	}

	if err := r.data.db.WithContext(ctx).Model(&UserModel{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 删除缓存
	r.data.rdb.Del(ctx, userCacheKey(user.ID))

	// 查询更新后的记录
	var model UserModel
	if err := r.data.db.WithContext(ctx).First(&model, user.ID).Error; err != nil {
		return nil, err
	}

	return modelToUser(&model), nil
}

func (r *userRepo) Delete(ctx context.Context, id int64) error {
	// 删除缓存
	r.data.rdb.Del(ctx, userCacheKey(id))

	return r.data.db.WithContext(ctx).Delete(&UserModel{}, id).Error
}

func (r *userRepo) List(ctx context.Context, page, pageSize int) ([]*biz.User, int, error) {
	var models []UserModel
	var total int64

	db := r.data.db.WithContext(ctx).Model(&UserModel{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("id DESC").Find(&models).Error; err != nil {
		return nil, 0, err
	}

	users := make([]*biz.User, 0, len(models))
	for _, m := range models {
		users = append(users, modelToUser(&m))
	}

	return users, int(total), nil
}

func (r *userRepo) FindByUsername(ctx context.Context, username string) (*biz.User, error) {
	var model UserModel
	if err := r.data.db.WithContext(ctx).Where("username = ?", username).First(&model).Error; err != nil {
		return nil, err
	}
	return modelToUser(&model), nil
}

// ignore Redis errors for cache operations
var _ = redis.Nil

func userCacheKey(id int64) string {
	return fmt.Sprintf("user:info:%d", id)
}

func modelToUser(m *UserModel) *biz.User {
	return &biz.User{
		ID:        m.ID,
		Username:  m.Username,
		Email:     m.Email,
		Password:  m.Password,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
