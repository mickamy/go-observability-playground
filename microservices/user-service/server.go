package main

import (
	"context"
	"database/sql"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	userv1 "github.com/mickamy/go-observability-playground/microservices/gen/user/v1"
)

type userServer struct {
	userv1.UnimplementedUserServiceServer

	repo UserRepository
}

func NewUserServer(repo UserRepository) *userServer {
	return &userServer{repo: repo}
}

func (s *userServer) ListUsers(
	ctx context.Context, _ *userv1.ListUsersRequest,
) (*userv1.ListUsersResponse, error) {
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	pbUsers := make([]*userv1.User, len(users))
	for i, u := range users {
		pbUsers[i] = userToProto(u)
	}

	return &userv1.ListUsersResponse{Users: pbUsers}, nil
}

func (s *userServer) GetUser(
	ctx context.Context, req *userv1.GetUserRequest,
) (*userv1.GetUserResponse, error) {
	u, err := s.repo.Get(ctx, req.GetId())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Errorf(codes.NotFound, "user %d not found", req.GetId())
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &userv1.GetUserResponse{User: userToProto(u)}, nil
}

func (s *userServer) CreateUser(
	ctx context.Context, req *userv1.CreateUserRequest,
) (*userv1.CreateUserResponse, error) {
	if req.GetName() == "" || req.GetEmail() == "" {
		return nil, status.Error(codes.InvalidArgument, "name and email are required")
	}

	u, err := s.repo.Create(ctx, req.GetName(), req.GetEmail())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &userv1.CreateUserResponse{User: userToProto(u)}, nil
}

func userToProto(u User) *userv1.User {
	return &userv1.User{
		Id:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: timestamppb.New(u.CreatedAt),
	}
}
