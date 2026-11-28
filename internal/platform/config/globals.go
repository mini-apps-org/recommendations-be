package config

type ContextKey string

const (
	ContextKeyAppID     ContextKey = "app_id"
	ContextKeyUserID    ContextKey = "user_id"
	ContextKeyRequestID ContextKey = "request_id"
)

const HeaderRequestID = "X-Request-Id"
