package golang

import "go.uber.org/mock/gomock"

func Ptr[T any](v T) *T { return &v }

func Call(fn any, args ...any) *gomock.Call {
	switch fn := fn.(type) {
	case func() *gomock.Call:
		return fn()
	case func(any) *gomock.Call:
		return fn(args[0])
	case func(any, any) *gomock.Call:
		return fn(args[0], args[1])
	}
	return nil
}
