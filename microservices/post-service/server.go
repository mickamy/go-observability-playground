package main

import (
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	postv1 "github.com/mickamy/go-observability-playground/microservices/gen/post/v1"
	userv1 "github.com/mickamy/go-observability-playground/microservices/gen/user/v1"
)

type postServer struct {
	postv1.UnimplementedPostServiceServer

	repo       PostRepository
	userClient userv1.UserServiceClient
}

func NewPostServer(repo PostRepository, userClient userv1.UserServiceClient) *postServer {
	return &postServer{repo: repo, userClient: userClient}
}

func (s *postServer) ListPosts(
	ctx context.Context, _ *postv1.ListPostsRequest,
) (*postv1.ListPostsResponse, error) {
	posts, err := s.repo.List(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &postv1.ListPostsResponse{Posts: postsToProto(posts)}, nil
}

func (s *postServer) ListPostsByUser(
	ctx context.Context, req *postv1.ListPostsByUserRequest,
) (*postv1.ListPostsResponse, error) {
	// Call user-service via gRPC to verify user exists.
	_, err := s.userClient.GetUser(ctx, &userv1.GetUserRequest{Id: req.GetUserId()})
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	posts, err := s.repo.ListByUser(ctx, req.GetUserId())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &postv1.ListPostsResponse{Posts: postsToProto(posts)}, nil
}

func (s *postServer) CreatePost(
	ctx context.Context, req *postv1.CreatePostRequest,
) (*postv1.CreatePostResponse, error) {
	if req.GetTitle() == "" || req.GetBody() == "" {
		return nil, status.Error(codes.InvalidArgument, "title and body are required")
	}

	// Call user-service via gRPC to verify user exists.
	_, err := s.userClient.GetUser(ctx, &userv1.GetUserRequest{Id: req.GetUserId()})
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	p, err := s.repo.Create(ctx, req.GetUserId(), req.GetTitle(), req.GetBody())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "%v", err)
	}

	return &postv1.CreatePostResponse{Post: postToProto(p)}, nil
}

func postsToProto(posts []Post) []*postv1.Post {
	pb := make([]*postv1.Post, len(posts))
	for i, p := range posts {
		pb[i] = postToProto(p)
	}
	return pb
}

func postToProto(p Post) *postv1.Post {
	return &postv1.Post{
		Id:        p.ID,
		UserId:    p.UserID,
		Title:     p.Title,
		Body:      p.Body,
		CreatedAt: timestamppb.New(p.CreatedAt),
	}
}
