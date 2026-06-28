package case1

import c "context"

func h2() {
	_ = c.Background() // want "call to context.Background at line"
}
