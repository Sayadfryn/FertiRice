package functional

type Result[T any] struct {
	Value T
	Error error
}

func NewSuccess[T any](value T) Result[T] {
	return Result[T]{Value: value, Error: nil}
}

func NewError[T any](err error) Result[T] {
	var zero T
	return Result[T]{Value: zero, Error: err}
}

func (r Result[T]) IsSuccess() bool {
	return r.Error == nil
}

func (r Result[T]) IsError() bool {
	return r.Error != nil
}

func (r Result[T]) Unwrap() T {
	if r.Error != nil {
		panic("called Unwrap on Error result: " + r.Error.Error())
	}
	return r.Value
}

func (r Result[T]) UnwrapOr(defaultValue T) T {
	if r.Error != nil {
		return defaultValue
	}
	return r.Value
}

func (r Result[T]) Map(fn func(T) T) Result[T] {
	if r.Error != nil {
		return r
	}
	return NewSuccess(fn(r.Value))
}

func (r Result[T]) MapError(fn func(error) error) Result[T] {
	if r.Error != nil {
		return NewError[T](fn(r.Error))
	}
	return r
}


func (r Result[T]) FlatMap(fn func(T) Result[T]) Result[T] {
	if r.Error != nil {
		return r
	}
	return fn(r.Value)
}

func (r Result[T]) AndThen(fn func(T) Result[T]) Result[T] {
	return r.FlatMap(fn)
}


func (r Result[T]) GetValue() (T, bool) {
	if r.Error != nil {
		var zero T
		return zero, false
	}
	return r.Value, true
}


type Pipeline[T any] struct {
	value T
	err   error
}

func NewPipeline[T any](value T) Pipeline[T] {
	return Pipeline[T]{value: value, err: nil}
}

func (p Pipeline[T]) Then(fn func(T) (T, error)) Pipeline[T] {
	if p.err != nil {
		return p
	}
	value, err := fn(p.value)
	return Pipeline[T]{value: value, err: err}
}

func (p Pipeline[T]) Map(fn func(T) T) Pipeline[T] {
	if p.err != nil {
		return p
	}
	return Pipeline[T]{value: fn(p.value), err: nil}
}

func (p Pipeline[T]) Validate(predicate func(T) bool, err error) Pipeline[T] {
	if p.err != nil {
		return p
	}
	if !predicate(p.value) {
		return Pipeline[T]{value: p.value, err: err}
	}
	return p
}

func (p Pipeline[T]) TapError(fn func(error)) Pipeline[T] {
	if p.err != nil {
		fn(p.err)
	}
	return p
}

func (p Pipeline[T]) Tap(fn func(T)) Pipeline[T] {
	if p.err == nil {
		fn(p.value)
	}
	return p
}

func (p Pipeline[T]) Get() Result[T] {
	if p.err != nil {
		return NewError[T](p.err)
	}
	return NewSuccess(p.value)
}

func (p Pipeline[T]) Unwrap() T {
	if p.err != nil {
		panic("pipeline error: " + p.err.Error())
	}
	return p.value
}

func (p Pipeline[T]) UnwrapOr(defaultValue T) T {
	if p.err != nil {
		return defaultValue
	}
	return p.value
}


type Lazy[T any] struct {
	fn       func() T
	computed bool
	value    T
}

func NewLazy[T any](fn func() T) *Lazy[T] {
	return &Lazy[T]{
		fn:       fn,
		computed: false,
	}
}

func (l *Lazy[T]) Force() T {
	if !l.computed {
		l.value = l.fn()
		l.computed = true
	}
	return l.value
}

func (l *Lazy[T]) Map(fn func(T) T) *Lazy[T] {
	return NewLazy(func() T {
		return fn(l.Force())
	})
}

func (l *Lazy[T]) FlatMap(fn func(T) *Lazy[T]) *Lazy[T] {
	return NewLazy(func() T {
		return fn(l.Force()).Force()
	})
}


func Compose[A, B, C any](f func(B) C, g func(A) B) func(A) C {
	return func(a A) C {
		return f(g(a))
	}
}

func Pipe[A, B, C any](f func(A) B, g func(B) C) func(A) C {
	return func(a A) C {
		return g(f(a))
	}
}

func Curry[A, B, C any](f func(A, B) C) func(A) func(B) C {
	return func(a A) func(B) C {
		return func(b B) C {
			return f(a, b)
		}
	}
}

func Partial[A, B, C any](f func(A, B) C, a A) func(B) C {
	return func(b B) C {
		return f(a, b)
	}
}