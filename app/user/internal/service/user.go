package service

import (
	"context"

	v1 "kratos-micro-starter/api/user/v1"
	"kratos-micro-starter/app/user/internal/biz"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// UserService 用户服务实现
type UserService struct {
	v1.UnimplementedUserServiceServer

	uc *biz.UserUsecase
}

// NewUserService 创建用户服务
func NewUserService(uc *biz.UserUsecase) *UserService {
	return &UserService{uc: uc}
}

// CreateUser 创建用户
func (s *UserService) CreateUser(ctx context.Context, req *v1.CreateUserRequest) (*v1.CreateUserReply, error) {
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, v1.ErrorUserInvalidArgument("username, email and password are required")
	}

	user, err := s.uc.Create(ctx, &biz.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, v1.ErrorUserAlreadyExists("user %s already exists: %v", req.Username, err)
	}

	return &v1.CreateUserReply{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: timestamppb.New(user.CreatedAt),
	}, nil
}

// GetUser 获取用户
func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	user, err := s.uc.Get(ctx, req.Id)
	if err != nil {
		return nil, v1.ErrorUserNotFound("user %d not found", req.Id)
	}

	return &v1.GetUserReply{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: timestamppb.New(user.CreatedAt),
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}, nil
}

// UpdateUser 更新用户
func (s *UserService) UpdateUser(ctx context.Context, req *v1.UpdateUserRequest) (*v1.UpdateUserReply, error) {
	user, err := s.uc.Update(ctx, &biz.User{
		ID:       req.Id,
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return nil, v1.ErrorUserNotFound("user %d not found", req.Id)
	}

	return &v1.UpdateUserReply{
		Id:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		UpdatedAt: timestamppb.New(user.UpdatedAt),
	}, nil
}

// DeleteUser 删除用户
func (s *UserService) DeleteUser(ctx context.Context, req *v1.DeleteUserRequest) (*emptypb.Empty, error) {
	if err := s.uc.Delete(ctx, req.Id); err != nil {
		return nil, v1.ErrorUserNotFound("user %d not found", req.Id)
	}
	return &emptypb.Empty{}, nil
}

// ListUser 获取用户列表
func (s *UserService) ListUser(ctx context.Context, req *v1.ListUserRequest) (*v1.ListUserReply, error) {
	users, total, err := s.uc.List(ctx, int(req.Page), int(req.PageSize))
	if err != nil {
		return nil, v1.ErrorUserInternalError("list users failed: %v", err)
	}

	items := make([]*v1.GetUserReply, 0, len(users))
	for _, u := range users {
		items = append(items, &v1.GetUserReply{
			Id:        u.ID,
			Username:  u.Username,
			Email:     u.Email,
			CreatedAt: timestamppb.New(u.CreatedAt),
			UpdatedAt: timestamppb.New(u.UpdatedAt),
		})
	}

	return &v1.ListUserReply{
		Users: items,
		Total: int32(total),
	}, nil
}
