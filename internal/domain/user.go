package domain

import "time"

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` 
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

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

func (r Result[T]) Map(f func(T) T) Result[T] {
	if r.Error != nil {
		return r
	}
	return NewSuccess(f(r.Value))
}

func (r Result[T]) FlatMap(f func(T) Result[T]) Result[T] {
	if r.Error != nil {
		return r
	}
	return f(r.Value)
}