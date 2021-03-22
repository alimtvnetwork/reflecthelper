package get_test

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"gitlab.com/evatix-go/reflecthelper"
)

// TODO: Need to organize tests
func TestGet_Int(t *testing.T) {
	// arrange
	var from = 17
	var to int

	// act
	err := reflecthelper.Get(&to, &from)

	Convey("Get int", t, func() {
		Convey("Error is nil", func() {
			// assert
			So(err, ShouldBeNil)
		})

		Convey("Expected should be actual", func() {
			// assert
			So(to, ShouldEqual, from)
		})
	})
}

func TestGet_SameStruct(t *testing.T) {
	type T struct {
		a int
		b string
		c []string
		d *[]int
		e *string
		f struct {
			p int
			q map[string]int
		}
	}

	msg := "One None and a hundred thousands"

	original := T{
		a: 17,
		b: "Hello World",
		c: []string{"foo", "bar", "baz"},
		d: &[]int{1757, 1855, 1901},
		e: &msg,
		f: struct {
			p int
			q map[string]int
		}{
			p: 9001,
			q: map[string]int{
				"one":   1,
				"two":   2,
				"three": 3,
			},
		},
	}

	var cpy T

	err := reflecthelper.Get(&cpy, original)

	Convey("Get from same struct", t, func() {
		Convey("Err should be nil", func() {
			So(err, ShouldBeNil)
		})
		Convey("Objects should be equal", func() {
			So(cpy, ShouldResemble, original)
		})
	})
}
