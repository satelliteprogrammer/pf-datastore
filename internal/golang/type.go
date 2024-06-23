package golang

import "go.uber.org/mock/gomock"

func StrPtr(s string) *string { return &s }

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
