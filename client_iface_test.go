package redis

import (
	"context"
	"testing"

	goredislib "github.com/redis/go-redis/v9"
)

func TestClientInterface(t *testing.T) {
	var _ Client = (*fakeRedis)(nil)
}

type fakeRedis struct {
	goredislib.Cmdable
	closed bool
}

func TestFakeRedis_Close(t *testing.T) {
	f := &fakeRedis{}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if !f.closed {
		t.Fatal("expected closed")
	}
}

func (f *fakeRedis) PingWithRetry(ctx context.Context) error { return nil }
func (f *fakeRedis) Close() error {
	f.closed = true
	return nil
}
func (f *fakeRedis) Redis() *goredislib.Client             { return nil }
func (f *fakeRedis) Universal() goredislib.UniversalClient { return nil }

var _ Client = (*fakeRedis)(nil)
