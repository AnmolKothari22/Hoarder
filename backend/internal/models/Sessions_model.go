package models

import "time"

type Session struct {
    TokenHash []byte
    UserID    string
    CreatedAt time.Time
    ExpireAt  time.Time
}