# go-redis

Thin, testable Redis client wrapper (package `redis`).

## Install

```bash
go get github.com/andywang2011/go-redis@latest
```

## Quick start

```go
import (
	"context"
	"fmt"

	"github.com/alicebob/miniredis/v2"
	"github.com/andywang2011/go-redis"
)

mr, err := miniredis.Run()
if err != nil {
	fmt.Println("redis error")
	return
}
defer mr.Close()

cfg := redis.Config{Address: mr.Addr()}
cli, err := redis.NewClient(context.Background(), cfg)
if err != nil {
	fmt.Println("client error")
	return
}
defer cli.Close()

err = cli.Set(context.Background(), "key", "value", 0).Err()
fmt.Println(err == nil)
```

## Examples

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev: see `ExampleNewClient`, `ExampleNewClient_sentinel` and the other `Example*` functions. Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).
