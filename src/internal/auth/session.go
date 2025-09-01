package auth

import (
	"hackathon-unn/src/config"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2/middleware/session"
	redisstore "github.com/gofiber/storage/redis"
)

var store *session.Store

func InitSessionStore() {
	cfg := config.GetRedisConfig()
	port, err := strconv.Atoi(cfg.Port)
	if err != nil {
		port = 6379 // default Redis port
	}
	redis := redisstore.New(redisstore.Config{
		Host:     cfg.Host,
		Port:     port,
		Password: cfg.Password,
		Database: cfg.Database,
		Reset:    false,
	})

	store = session.New(session.Config{
		Storage:        redis,
		Expiration:     24 * time.Hour,
		CookieSecure:   true,
		CookieHTTPOnly: true,
		CookieSameSite: "Lax",
	})
}
