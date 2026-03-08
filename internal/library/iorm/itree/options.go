package itree

// WithIdGetter 设置ID获取函数
func WithIdGetter[T any](getter func(T) any) func(*TreeOption[T]) {
	return func(opt *TreeOption[T]) { opt.IdGetter = getter }
}

// WithPidGetter 设置父ID获取函数
func WithPidGetter[T any](getter func(T) any) func(*TreeOption[T]) {
	return func(opt *TreeOption[T]) { opt.PidGetter = getter }
}

// WithChildrenGetter 设置子节点获取函数
func WithChildrenGetter[T any](getter func(T) []T) func(*TreeOption[T]) {
	return func(opt *TreeOption[T]) { opt.ChildrenGetter = getter }
}

// WithChildrenSetter 设置子节点设置函数
func WithChildrenSetter[T any](setter func(T, []T)) func(*TreeOption[T]) {
	return func(opt *TreeOption[T]) { opt.ChildrenSetter = setter }
}
