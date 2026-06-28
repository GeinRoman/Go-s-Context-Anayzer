package case1

import "context"

func f() {
	ctx := context.Background() // want "call to context.Background at line"
	_ = ctx
}

func g() {
	ctx := context.TODO() // want "call to context.TODO at line"
	_ = ctx
}

func h() {
	ctx, cancel := context.WithCancel(context.Background()) // want "call to context.Background at line"
	defer cancel()
	_ = ctx
	h2()
}
