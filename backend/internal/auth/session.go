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

type Selection struct {
	UserID  int64
	Version int64
}

type Session struct {
	Role    string
	UserID  int64
	Version int64
}

type Sessions interface {
	CreateSelection(context.Context, Selection) (string, error)
	ConsumeSelection(context.Context, string) (Selection, error)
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
	return s.store(ctx, "session", session, ttl)
}

func (s *RedisSessions) CreateSelection(ctx context.Context, selection Selection) (string, error) {
	return s.store(ctx, "selection", selection, 2*time.Minute)
}

func (s *RedisSessions) store(ctx context.Context, namespace string, value any, ttl time.Duration) (string, error) {
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(random[:])
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	ok, err := s.client.SetNX(ctx, redisKey(namespace, token), data, ttl).Result()
	if err == nil && !ok {
		err = errors.New("colisión de identificador de sesión")
	}
	return token, err
}

func (s *RedisSessions) Get(ctx context.Context, token string) (Session, error) {
	var session Session
	err := s.read(ctx, token, "session", &session)
	return session, err
}

func (s *RedisSessions) ConsumeSelection(ctx context.Context, token string) (Selection, error) {
	var selection Selection
	err := s.read(ctx, token, "selection", &selection)
	return selection, err
}

func (s *RedisSessions) read(ctx context.Context, token, namespace string, dst any) error {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(decoded) != 32 {
		return ErrNoSession
	}
	key := redisKey(namespace, token)
	var data []byte
	if namespace == "selection" {
		// GETDEL impide que dos solicitudes consuman la misma selección.
		data, err = s.client.GetDel(ctx, key).Bytes()
	} else {
		data, err = s.client.Get(ctx, key).Bytes()
	}
	if errors.Is(err, redis.Nil) {
		return ErrNoSession
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

func (s *RedisSessions) Delete(ctx context.Context, token string) error {
	return s.client.Del(ctx, redisKey("session", token)).Err()
}
