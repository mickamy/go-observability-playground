package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	postv1 "github.com/mickamy/go-observability-playground/microservices/gen/post/v1"
	userv1 "github.com/mickamy/go-observability-playground/microservices/gen/user/v1"
)

type Handler struct {
	users userv1.UserServiceClient
	posts postv1.PostServiceClient
}

func NewHandler(users userv1.UserServiceClient, posts postv1.PostServiceClient) Handler {
	return Handler{users: users, posts: posts}
}

func (h Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/users", h.ListUsers)
	mux.HandleFunc("GET /api/users/{id}", h.GetUser)
	mux.HandleFunc("POST /api/users", h.CreateUser)
	mux.HandleFunc("GET /api/posts", h.ListPosts)
	mux.HandleFunc("GET /api/users/{id}/posts", h.ListPostsByUser)
}

func (h Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	resp, err := h.users.ListUsers(r.Context(), &userv1.ListUsersRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp.GetUsers())
}

func (h Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	resp, err := h.users.GetUser(r.Context(), &userv1.GetUserRequest{Id: id})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp.GetUser())
}

func (h Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.users.CreateUser(r.Context(), &userv1.CreateUserRequest{
		Name:  body.Name,
		Email: body.Email,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp.GetUser())
}

func (h Handler) ListPosts(w http.ResponseWriter, r *http.Request) {
	resp, err := h.posts.ListPosts(r.Context(), &postv1.ListPostsRequest{})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp.GetPosts())
}

func (h Handler) ListPostsByUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	resp, err := h.posts.ListPostsByUser(r.Context(), &postv1.ListPostsByUserRequest{
		UserId: id,
	})
	if err != nil {
		writeGRPCError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp.GetPosts())
}

func writeJSON(w http.ResponseWriter, statusCode int, v any) {
	buf, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_, _ = w.Write(buf)
}

func writeError(w http.ResponseWriter, statusCode int, msg string) {
	writeJSON(w, statusCode, map[string]string{"error": msg})
}

func writeGRPCError(w http.ResponseWriter, err error) {
	st, ok := status.FromError(err)
	if !ok {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	httpStatus := grpcToHTTPStatus(st.Code())
	writeError(w, httpStatus, fmt.Sprintf("%s: %s", st.Code(), st.Message()))
}

func grpcToHTTPStatus(code codes.Code) int {
	switch code { //nolint:exhaustive // only map common codes, rest falls to default
	case codes.OK:
		return http.StatusOK
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int32, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id < 0 || id > math.MaxInt32 {
		writeError(w, http.StatusBadRequest, "invalid id")
		return 0, false
	}
	return int32(id), true
}
