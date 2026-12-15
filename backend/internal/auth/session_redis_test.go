package auth

import (
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestRedisSelection(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("define TEST_REDIS_URL para las pruebas con Redis")
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal("URL de Redis inválida")
	}
	client := redis.NewClient(opts)
	defer client.Close()
	s := NewRedisSessions(client)
	ctx := t.Context()
	want := Selection{UserID: 7, Version: 3}
	token, err := s.CreateSelection(ctx, want)
	if err != nil {
		t.Fatal(err)
	}
	key := redisKey("selection", token)
	if ttl, err := client.PTTL(ctx, key).Result(); err != nil || ttl > 2*time.Minute || ttl < 119*time.Second {
		t.Fatalf("vigencia: %v, %v", ttl, err)
	}
	if _, err := s.Get(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatal("una selección no debe autenticar")
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for range cap(results) {
		wg.Go(func() {
			got, err := s.ConsumeSelection(ctx, token)
			if err == nil && got != want {
				t.Error("selección de otro usuario o versión")
			}
			results <- err
		})
	}
	wg.Wait()
	close(results)
	wins := 0
	for err := range results {
		if err == nil {
			wins++
		} else if !errors.Is(err, ErrNoSession) {
			t.Fatal(err)
		}
	}
	if wins != 1 {
		t.Fatalf("consumos exitosos: %d", wins)
	}
	token, err = s.CreateSelection(ctx, want)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.PExpire(ctx, redisKey("selection", token), time.Millisecond).Err(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if _, err := s.ConsumeSelection(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatal("aceptó token vencido")
	}
	session := Session{UserID: 7, Version: 3, Role: Reader}
	token, err = s.Create(ctx, session, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Delete(ctx, token)
	if _, err := s.ConsumeSelection(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Fatal("una sesión no debe permitir otra selección")
	}
	if got, err := s.Get(ctx, token); err != nil || got != session {
		t.Fatalf("sesión: %+v, %v", got, err)
	}
}
