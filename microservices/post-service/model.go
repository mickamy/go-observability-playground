package main

import "time"

type Post struct {
	ID        int32
	UserID    int32
	Title     string
	Body      string
	CreatedAt time.Time
}
