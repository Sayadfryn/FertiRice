package functional

type Either[L any, R any] struct {
	left     L
	right    R
	isRight  bool
}

func Left[L any, R any](left L) Either[L, R] {
	var zero R
	return Either[L, R]{left: left, right: zero, isRight: false}
}

func Right[L any, R any](right R) Either[L, R] {
	var zero L
	return Either[L, R]{left: zero, right: right, isRight: true}
}

func (e Either[L, R]) IsLeft() bool {
	return !e.isRight
}

func (e Either[L, R]) IsRight() bool {
	return e.isRight
}

func (e Either[L, R]) GetLeft() L {
	if e.isRight {
		panic("called GetLeft on Right either")
	}
	return e.left
}

func (e Either[L, R]) GetRight() R {
	if !e.isRight {
		panic("called GetRight on Left either")
	}
	return e.right
}

func (e Either[L, R]) UnwrapRight(defaultValue R) R {
	if !e.isRight {
		return defaultValue
	}
	return e.right
}

func (e Either[L, R]) UnwrapLeft(defaultValue L) L {
	if e.isRight {
		return defaultValue
	}
	return e.left
}


func (e Either[L, R]) Map(fn func(R) R) Either[L, R] {
	if !e.isRight {
		return e
	}
	return Right[L, R](fn(e.right))
}

func (e Either[L, R]) MapLeft(fn func(L) L) Either[L, R] {
	if e.isRight {
		return e
	}
	return Left[L, R](fn(e.left))
}


func (e Either[L, R]) FlatMap(fn func(R) Either[L, R]) Either[L, R] {
	if !e.isRight {
		return e
	}
	return fn(e.right)
}

func (e Either[L, R]) AndThen(fn func(R) Either[L, R]) Either[L, R] {
	return e.FlatMap(fn)
}


func (e Either[L, R]) Fold(onLeft func(L) R, onRight func(R) R) R {
	if e.isRight {
		return onRight(e.right)
	}
	return onLeft(e.left)
}

func (e Either[L, R]) Match(onLeft func(L), onRight func(R)) {
	if e.isRight {
		onRight(e.right)
	} else {
		onLeft(e.left)
	}
}


func (e Either[L, R]) Swap() Either[R, L] {
	if e.isRight {
		return Left[R, L](e.right)
	}
	return Right[R, L](e.left)
}


func (e Either[L, R]) ToOption() Option[R] {
	if e.isRight {
		return Some(e.right)
	}
	return None[R]()
}


func (e Either[L, R]) FilterOrElse(predicate func(R) bool, left L) Either[L, R] {
	if !e.isRight {
		return e
	}
	if predicate(e.right) {
		return e
	}
	return Left[L, R](left)
}


func FromOption[R any](opt Option[R], left error) Either[error, R] {
	if opt.IsSome() {
		return Right[error, R](opt.Unwrap())
	}
	return Left[error, R](left)
}