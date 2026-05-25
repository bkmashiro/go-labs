package either_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/bkmashiro/go-labs/either"
)

// --- Either[L, R] core tests ---

func TestLeft_IsLeft(t *testing.T) {
	e := either.Left[string, int]("error")
	if !e.IsLeft() {
		t.Fatal("expected IsLeft() == true")
	}
	if e.IsRight() {
		t.Fatal("expected IsRight() == false")
	}
}

func TestRight_IsRight(t *testing.T) {
	e := either.Right[string, int](42)
	if !e.IsRight() {
		t.Fatal("expected IsRight() == true")
	}
	if e.IsLeft() {
		t.Fatal("expected IsLeft() == false")
	}
}

func TestGetLeft_Some(t *testing.T) {
	e := either.Left[string, int]("hello")
	v, ok := e.GetLeft()
	if !ok || v != "hello" {
		t.Fatalf("expected (\"hello\", true), got (%q, %v)", v, ok)
	}
}

func TestGetLeft_WhenRight(t *testing.T) {
	e := either.Right[string, int](99)
	_, ok := e.GetLeft()
	if ok {
		t.Fatal("expected GetLeft to return false when Right")
	}
}

func TestGetRight_Some(t *testing.T) {
	e := either.Right[string, int](7)
	v, ok := e.GetRight()
	if !ok || v != 7 {
		t.Fatalf("expected (7, true), got (%v, %v)", v, ok)
	}
}

func TestGetRight_WhenLeft(t *testing.T) {
	e := either.Left[string, int]("oops")
	_, ok := e.GetRight()
	if ok {
		t.Fatal("expected GetRight to return false when Left")
	}
}

func TestUnwrapLeft(t *testing.T) {
	e := either.Left[string, int]("value")
	if got := e.UnwrapLeft(); got != "value" {
		t.Fatalf("expected \"value\", got %q", got)
	}
}

func TestUnwrapLeft_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when calling UnwrapLeft on Right")
		}
	}()
	e := either.Right[string, int](1)
	e.UnwrapLeft()
}

func TestUnwrapRight(t *testing.T) {
	e := either.Right[string, int](100)
	if got := e.UnwrapRight(); got != 100 {
		t.Fatalf("expected 100, got %v", got)
	}
}

func TestUnwrapRight_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when calling UnwrapRight on Left")
		}
	}()
	e := either.Left[string, int]("err")
	e.UnwrapRight()
}

func TestFold_Left(t *testing.T) {
	e := either.Left[string, int]("hello")
	var got string
	e.Fold(func(l string) { got = l }, func(r int) { t.Fatal("rightFn should not be called") })
	if got != "hello" {
		t.Fatalf("expected \"hello\", got %q", got)
	}
}

func TestFold_Right(t *testing.T) {
	e := either.Right[string, int](42)
	var got int
	e.Fold(func(l string) { t.Fatal("leftFn should not be called") }, func(r int) { got = r })
	if got != 42 {
		t.Fatalf("expected 42, got %v", got)
	}
}

func TestString_Left(t *testing.T) {
	e := either.Left[string, int]("boom")
	want := "Left(boom)"
	if got := e.String(); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestString_Right(t *testing.T) {
	e := either.Right[string, int](5)
	want := fmt.Sprintf("Right(%v)", 5)
	if got := e.String(); got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// --- Result[T] tests ---

func TestOk(t *testing.T) {
	r := either.Ok(42)
	if !either.IsOk(r) {
		t.Fatal("expected Ok result to be Ok")
	}
}

func TestErr(t *testing.T) {
	r := either.Err[int](errors.New("something went wrong"))
	if !either.IsErr(r) {
		t.Fatal("expected Err result to be Err")
	}
}

func TestIsOk_IsErr(t *testing.T) {
	ok := either.Ok("yes")
	err := either.Err[string](errors.New("no"))
	if !either.IsOk(ok) || either.IsErr(ok) {
		t.Fatal("Ok should be IsOk and not IsErr")
	}
	if either.IsOk(err) || !either.IsErr(err) {
		t.Fatal("Err should be IsErr and not IsOk")
	}
}

func TestUnwrap_Ok(t *testing.T) {
	r := either.Ok(99)
	if got := either.Unwrap(r); got != 99 {
		t.Fatalf("expected 99, got %v", got)
	}
}

func TestUnwrap_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("expected panic when Unwrap called on Err")
		}
	}()
	r := either.Err[int](errors.New("fail"))
	either.Unwrap(r)
}

func TestUnwrapOr(t *testing.T) {
	ok := either.Ok(7)
	err := either.Err[int](errors.New("fail"))
	if got := either.UnwrapOr(ok, 0); got != 7 {
		t.Fatalf("expected 7, got %v", got)
	}
	if got := either.UnwrapOr(err, 42); got != 42 {
		t.Fatalf("expected 42 (default), got %v", got)
	}
}

// --- Free function tests ---

func TestMapRight(t *testing.T) {
	e := either.Right[string, int](3)
	mapped := either.MapRight(e, func(n int) string { return fmt.Sprintf("n=%d", n) })
	v, ok := mapped.GetRight()
	if !ok || v != "n=3" {
		t.Fatalf("expected Right(\"n=3\"), got %v", mapped)
	}

	left := either.Left[string, int]("err")
	mappedLeft := either.MapRight(left, func(n int) string { return "unused" })
	if !mappedLeft.IsLeft() {
		t.Fatal("MapRight on Left should remain Left")
	}
}

func TestFlatMapRight(t *testing.T) {
	safeDiv := func(n, d int) either.Either[string, int] {
		if d == 0 {
			return either.Left[string, int]("division by zero")
		}
		return either.Right[string, int](n / d)
	}

	r1 := either.FlatMapRight(either.Right[string, int](10), func(n int) either.Either[string, int] {
		return safeDiv(n, 2)
	})
	if v, ok := r1.GetRight(); !ok || v != 5 {
		t.Fatalf("expected Right(5), got %v", r1)
	}

	r2 := either.FlatMapRight(either.Right[string, int](10), func(n int) either.Either[string, int] {
		return safeDiv(n, 0)
	})
	if !r2.IsLeft() {
		t.Fatalf("expected Left when dividing by zero, got %v", r2)
	}

	r3 := either.FlatMapRight(either.Left[string, int]("already left"), func(n int) either.Either[string, int] {
		t.Fatal("fn should not be called on Left")
		return either.Right[string, int](0)
	})
	if !r3.IsLeft() {
		t.Fatal("FlatMapRight on Left should remain Left")
	}
}
