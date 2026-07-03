package case4

import "context"

type Wrapper struct{}

func base(ctx context.Context) context.Context {
	return ctx
}

func (Wrapper) Wrap(ctx context.Context) context.Context {
	return context.WithValue(ctx, "wrapped", true)
}

func callFn(ctx context.Context, fn func(context.Context) context.Context) context.Context {
	return fn(ctx)
}

func useClosures(seed context.Context) context.Context {
	local := func(ctx context.Context) context.Context {
		child, cancel := context.WithCancel(ctx)
		defer cancel()
		return child
	}

	ctx := local(seed)
	captured := func() context.Context {
		return context.WithValue(ctx, "captured", true)
	}

	return callFn(captured(), func(ctx context.Context) context.Context {
		return Wrapper{}.Wrap(ctx)
	})
}

func factory() func(context.Context) context.Context {
	return func(ctx context.Context) context.Context {
		return context.WithValue(ctx, "factory", true)
	}
}

func useFactory() context.Context {
	fn := factory()
	return fn(context.Background())
}

func useMethod(ctx context.Context) context.Context {
	return Wrapper{}.Wrap(base(ctx))
}
