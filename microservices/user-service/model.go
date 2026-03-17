package main

import "time"

type User struct {
	ID        int32
	Name      string
	Email     string
	CreatedAt time.Time
}
