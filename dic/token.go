package dic

import "reflect"

type __I_private_dic_token_value__ interface {
	__private_dic_token_value__() (any, reflect.Type, reflect.Value)
}

var tokenValueInterfaceType = reflect.TypeFor[__I_private_dic_token_value__]()

type TokenValue[T comparable] struct {
	token T
	rtype reflect.Type
	val   reflect.Value
}

func (tv TokenValue[T]) __private_dic_token_value__() (any, reflect.Type, reflect.Value) {
	return tv.token, tv.rtype, tv.val
}

var (
	_ __I_private_dic_token_value__ = TokenValue[int]{}
)

func ValueWithToken[T comparable, V any](token T, val V) TokenValue[T] {
	rtype := reflect.TypeFor[V]()
	vv := reflect.ValueOf(val)
	if !vv.IsValid() {
		vv = reflect.Zero(rtype)
	}
	return TokenValue[T]{token: token, rtype: rtype, val: vv}
}
