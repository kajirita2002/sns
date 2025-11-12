package validator

import "reflect"

func Exist(a any) bool {
	return !NotExist(a)
}

func NotExist(a any) bool {
	if a == nil {
		return true
	}
	switch reflect.TypeOf(a).Kind() { //nolint:exhaustive
	case reflect.Ptr, reflect.Map, reflect.Array, reflect.Chan, reflect.Slice:
		return reflect.ValueOf(a).IsNil()
	}
	return false
}

func ListContain[T comparable](l []T, e T) bool {
	for _, v := range l {
		if v == e {
			return true
		}
	}
	return false
}
