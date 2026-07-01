package case2

import (
	c "context"
	"net/http"
)

func receive(ctx c.Context) {
	_ = ctx
}

func makeContext(ctx c.Context) c.Context {
	return c.WithValue(ctx, "key", "value")
}

func passContext(ctx c.Context) {
	receive(ctx)
}

func handler(r *http.Request) c.Context {
	ctx := r.Context()
	passContext(ctx)
	return makeContext(ctx)
}

func aliasRoot() c.Context {
	return c.TODO()
}
