package case3

import "context"

func condition(val bool) context.Context {
	if val {
		return context.Background()
	} else {
		return context.TODO()
	}
}

func f() {
	ctx1 := condition(true)
	ctx2 := condition(false)
	_, _ = ctx1, ctx2
}
