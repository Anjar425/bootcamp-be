package model

import "errors"

type Claim struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"peran"`
	Exp      int64  `json:"exp"`
}

var (
	ErrTokenRusak       = errors.New("token rusak")
	ErrTokenKedaluwarsa = errors.New("token kedaluwarsa")
)