package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrNoSession = errors.New("sesión no válida")

type Session struct {
	UserID  int64
	Version int64
}

type Sessions interface {
	AllowLogin(context.Context, string, string) (bool, error)
	Create(context.Context, Session, time.Duration) (string, error)
	Get(context.Context, string) (Session, error)
	Delete(context.Context, string) error
}

type RedisSessions struct{ client *redis.Client }

func NewRedisSessions(client *redis.Client) *RedisSessions { return &RedisSessions{client: client} }

func redisKey(namespace, value string) string {
	digest := sha256.Sum256([]byte(value))
	return "monitor-red:" + namespace + ":" + hex.EncodeToString(digest[:])
}

var loginWindow = redis.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1]) end
return count
`)

func (s *RedisSessions) AllowLogin(ctx context.Context, ip, email string) (bool, error) {
	count, err := loginWindow.Run(ctx, s.client, []string{redisKey("login-ip", ip)}, 60).Int64()
	if err != nil || count > 20 {
		return false, err
	}
	count, err = loginWindow.Run(ctx, s.client, []string{redisKey("login-pair", ip+"\x00"+email)}, 60).Int64()
	return err == nil && count <= 5, err
}

func (s *RedisSessions) Create(ctx context.Context, session Session, ttl time.Duration) (string, error) {
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(random[:])
	data, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	ok, err := s.client.SetNX(ctx, redisKey("session", token), data, ttl).Result()
	if err == nil && !ok {
		err = errors.New("colisión de identificador de sesión")
	}
	return token, err
}

func (s *RedisSessions) Get(ctx context.Context, token string) (Session, error) {
	var session Session
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(decoded) != 32 {
		return session, ErrNoSession
	}
	data, err := s.client.Get(ctx, redisKey("session", token)).Bytes()
	if errors.Is(err, redis.Nil) {
		return session, ErrNoSession
	}
	if err != nil {
		return session, err
	}
	err = json.Unmarshal(data, &session)
	return session, err
}

func (s *RedisSessions) Delete(ctx context.Context, token string) error {
	return s.client.Del(ctx, redisKey("session", token)).Err()
}
