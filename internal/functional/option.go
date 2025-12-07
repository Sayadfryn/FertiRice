package functional

type Option[T any] struct {
	value   T
	hasValue bool
}

func Some[T any](value T) Option[T] {
	return Option[T]{value: value, hasValue: true}
}

func None[T any]() Option[T] {
	var zero T
	return Option[T]{value: zero, hasValue: false}
}

func (o Option[T]) IsSome() bool {
	return o.hasValue
}

func (o Option[T]) IsNone() bool {
	return !o.hasValue
}

func (o Option[T]) Unwrap() T {
	if !o.hasValue {
		panic("called Unwrap on None option")
	}
	return o.value
}

func (o Option[T]) UnwrapOr(defaultValue T) T {
	if !o.hasValue {
		return defaultValue
	}
	return o.value
}

func (o Option[T]) UnwrapOrElse(fn func() T) T {
	if !o.hasValue {
		return fn()
	}
	return o.value
}


func (o Option[T]) Map(fn func(T) T) Option[T] {
	if !o.hasValue {
		return None[T]()
	}
	return Some(fn(o.value))
}


func (o Option[T]) FlatMap(fn func(T) Option[T]) Option[T] {
	if !o.hasValue {
		return None[T]()
	}
	return fn(o.value)
}

func (o Option[T]) AndThen(fn func(T) Option[T]) Option[T] {
	return o.FlatMap(fn)
}


func (o Option[T]) Filter(predicate func(T) bool) Option[T] {
	if !o.hasValue {
		return None[T]()
	}
	if predicate(o.value) {
		return o
	}
	return None[T]()
}


func (o Option[T]) Or(other Option[T]) Option[T] {
	if o.hasValue {
		return o
	}
	return other
}

func (o Option[T]) OrElse(fn func() Option[T]) Option[T] {
	if o.hasValue {
		return o
	}
	return fn()
}


func (o Option[T]) ToPointer() *T {
	if !o.hasValue {
		return nil
	}
	return &o.value
}