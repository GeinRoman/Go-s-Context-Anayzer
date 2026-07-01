package case1

import "context"

func f() {
	ctx := context.Background()
	_ = ctx
}

func g() {
	ctx := context.TODO()
	_ = ctx
}

func h() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = ctx
	h2()
}
