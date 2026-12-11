package rbc

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"unsafe"
)

type CreatedAtModel struct {
	CreatedAt int64 `db:"created_at"`
}

type CommonModel struct {
	CreatedAtModel
	UpdatedAt int64  `db:"updated_at"`
	DeletedAt *int64 `db:"deleted_at"`
}

type A struct {
	A1 int64 `db:"a1"`
}

type B struct {
	A
	B1 string
}

type C struct {
	*B
	C1 int64 `db:"c1"`
}

type User struct {
	Id   int64  `db:"id"`
	Name string `db:"name"`
	CommonModel
	*C
}

func newobj() (*User, unsafe.Pointer) {
	obj := &User{
		Id:   1,
		Name: "user1",
		CommonModel: CommonModel{
			CreatedAtModel: CreatedAtModel{
				CreatedAt: 100,
			},
			UpdatedAt: 2,
			DeletedAt: new(int64(33)),
		},
		C: &C{
			B: &B{
				A: A{
					A1: 1000,
				},
				B1: "b1",
			},
			C1: 2000,
		},
	}
	return obj, unsafe.Pointer(obj)
}

var (
	fieldgroup     = NewFieldGroup[User]("db")
	UpdatedAtField = fieldgroup.Field("updated_at")
	A1Field        = fieldgroup.Field("a1")
)

func init() {
	RegisterType[A]()
	RegisterType[B]()
	RegisterType[C]()
	RegisterType[User]()

	InfoFor[User]()
}

func TestUserFields(t *testing.T) {
	_, uptr := newobj()

	for _, f := range InfoFor[User]().fields {
		fmt.Println(f.Info.Name, f.GetValue(uptr), f.GetPtr(uptr))
	}

	stackobj := User{UpdatedAt: 122}

	fmt.Println(UpdatedAtField.GetValue(unsafe.Pointer(&stackobj)))

	f_created_at := MustFieldFor(func(anchor *User) *int64 { return &anchor.CreatedAt })
	fmt.Println(f_created_at)

	f_c := MustFieldFor(func(anchor *User) **C { return &anchor.C })
	fmt.Println(f_c)

	f_c1 := MustFieldFor(func(anchor *C) *int64 { return &anchor.C1 })
	fmt.Println(f_c1)

	f_c1_via_tag := InfoFor[User]().MustField("db", "c1")
	fmt.Println(f_c1_via_tag.Field, f_c1_via_tag.Field == f_c1)

	fmt.Println(f_c1_via_tag.Meta() == f_c1.Meta())
}

func TestGetValueWithAegis(t *testing.T) {
	var obj User
	obj.UpdatedAt = 121

	fmt.Println(UpdatedAtField.GetValue(unsafe.Pointer(&obj)))

	val, err := A1Field.GetValueWithAegis(
		WithOnDerefNil(
			t.Context(),
			func(ctx DerefNilContext, eletype reflect.Type) (unsafe.Pointer, error) {
				switch eletype {
				case reflect.TypeFor[B]():
					{
						tmp := new(B)
						tmp.A1 = 12121
						return unsafe.Pointer(tmp), nil
					}
				case reflect.TypeFor[C]():
					{
						tmp := new(C)
						return unsafe.Pointer(tmp), nil
					}
				}
				return unsafe.Pointer(nil), fmt.Errorf("unexpected type %s", eletype.String())
			},
		),
		unsafe.Pointer(&obj),
	)
	fmt.Println(val, err)
}

func TestPool(t *testing.T) {
	_ = WithArenaUnsafe(t.Context(), func(ctx context.Context) error {
		var obj User
		obj.UpdatedAt = 121

		fmt.Println(UpdatedAtField.GetValue(unsafe.Pointer(&obj)))
		val, err := A1Field.GetValueWithAegis(
			ctx,
			unsafe.Pointer(&obj),
		)
		fmt.Println(val, err)
		fmt.Println(obj.C)
		obj.A1 = 12345
		return nil
	})

	_ = WithArenaUnsafe(t.Context(), func(ctx context.Context) error {
		var obj User
		obj.UpdatedAt = 127
		fmt.Println(UpdatedAtField.GetValue(unsafe.Pointer(&obj)))

		val, err := A1Field.GetValueWithAegis(
			ctx,
			unsafe.Pointer(&obj),
		)
		fmt.Println(val, err)
		fmt.Println(obj.C, obj.A1)
		return nil
	})
}

func BenchmarkDirectGetValue(b *testing.B) {
	obj, _ := newobj()

	b.ResetTimer()
	for b.Loop() {
		_ = obj.UpdatedAt
	}
}

func BenchmarkDirectGetPtr(b *testing.B) {
	obj, _ := newobj()

	b.ResetTimer()
	for b.Loop() {
		_ = &obj.UpdatedAt
	}
}

func BenchmarkStdReflectGetValue(b *testing.B) {
	obj, _ := newobj()

	vv := reflect.ValueOf(obj).Elem()

	b.ResetTimer()
	for b.Loop() {
		vv.FieldByIndex(UpdatedAtField.Index).Interface()
	}
}

func BenchmarkStdReflectGetPtr(b *testing.B) {
	obj, _ := newobj()

	vv := reflect.ValueOf(obj).Elem()

	b.ResetTimer()
	for b.Loop() {
		vv.FieldByIndex(UpdatedAtField.Index).Addr().Interface()
	}
}

func BenchmarkGetValue(b *testing.B) {
	_, uptr := newobj()

	b.ResetTimer()
	for b.Loop() {
		UpdatedAtField.GetValue(uptr)
	}
}

func BenchmarkGetPtr(b *testing.B) {
	_, objuptr := newobj()
	b.ResetTimer()
	for b.Loop() {
		UpdatedAtField.GetPtr(objuptr)
	}
}

func BenchmarkGetValueWithAegis(b *testing.B) {
	_, uptr := newobj()
	b.ResetTimer()
	for b.Loop() {
		UpdatedAtField.GetValueWithAegis(b.Context(), uptr) //nolint:errcheck
	}
}

func BenchmarkGetPtrWithAegis(b *testing.B) {
	_, objuptr := newobj()

	for b.Loop() {
		UpdatedAtField.GetPtrWithAegis(b.Context(), objuptr) //nolint:errcheck
	}
}

func TestAnonymousRecursive(t *testing.T) {
	fmt.Println(os.Getpid())

	type AAA struct {
		A1 int64 `db:"a1"`
		*AAA
	}

	func() {
		defer func() {
			rv := recover()
			if err, ok := rv.(error); ok && strings.Contains(err.Error(), "is recursive") {
				return
			}
			panic(rv)
		}()
		InfoFor[AAA]()
	}()
}

func TestExportRecursive(t *testing.T) {
	fmt.Println(os.Getpid())

	type AAA struct {
		A1      int64 `db:"a1"`
		Another *AAA
	}

	fmt.Println(InfoFor[AAA]())
}

func TestMemClr(t *testing.T) {
	type AAA struct {
		a int
	}

	a := AAA{
		a: 12,
	}

	MemClr(&a)

	fmt.Println(a)
}
