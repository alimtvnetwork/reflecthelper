package reflectfield_test

import (
	"reflect"
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"gitlab.com/evatix-go/reflecthelper/reflectfield"
)

// TODO: where to keep these
const (
	LevelAll = -1
	Level1   = 1
	Level2   = 2
	Level3   = 3
	Level4   = 4
)

// TODO: need to organize
// It's quite hard to organize properly,
// we're checking different things each time
func Test_NotAStruct(t *testing.T) {
	value := 75

	fm := reflectfield.NewFieldsMap(value, LevelAll)

	Convey("Not a struct", t, func() {
		Convey("Should not be valid", func() {
			So(fm.IsValid, ShouldBeFalse)
		})

		Convey("Should not be nil", func() {
			So(fm.IsNil, ShouldBeFalse)
		})

		Convey("Length should be 0", func() {
			So(fm.Length, ShouldEqual, 0)
		})
	})
}

func Test_StructWithNoFields(t *testing.T) {
	type EmptyStruct struct{}

	es := EmptyStruct{}

	fm := reflectfield.NewFieldsMap(es, Level1)

	Convey("Empty struct with no fields", t, func() {
		Convey("Should be invalid", func() {
			So(fm.IsValid, ShouldBeFalse)
			So(fm.Kind, ShouldEqual, reflect.Struct)
			So(fm.IsEmpty(), ShouldBeTrue)
			So(fm.HasItems(), ShouldBeFalse)
			So(fm.HasField("any"), ShouldBeFalse)
			So(fm.HasFields("one", "two", "three"), ShouldBeFalse)
			So(fm.HasFieldsByPublicNames("PublicName1", "PublicName2"), ShouldBeFalse)
			So(fm.HasFieldsByPrivateNames("privateName1", "privateName2"), ShouldBeFalse)
			So(fm.GetWrapper("fieldName"), ShouldBeNil)
			So(fm.NullFields(), ShouldHaveLength, 0)
		})
	})
}

func Test_StructWithPtrField(t *testing.T) {
	type MyStruct struct {
		p *int
	}

	es := MyStruct{new(int)}

	fm := reflectfield.NewFieldsMap(&es, Level1)

	Convey("Empty struct with no fields", t, func() {
		Convey("Should be invalid", func() {
			So(fm.IsValid, ShouldBeTrue)
			// TODO: need to think about this
			// because reduction makes it struct
			So(fm.Kind, ShouldEqual, reflect.Struct)
		})

		Convey("Methods should work properly", func() {
			So(fm.IsEmpty(), ShouldBeFalse)
			So(fm.HasItems(), ShouldBeTrue)
			So(fm.HasField("p"), ShouldBeTrue)
			So(fm.HasFields("p"), ShouldBeTrue)
			So(fm.HasFieldsByPublicNames("P"), ShouldBeTrue)
			So(fm.HasFieldsByPrivateNames("p"), ShouldBeTrue)
			So(fm.GetWrapper("p"), ShouldNotBeNil)
			So(fm.NullFields(), ShouldHaveLength, 0)
		})
	})
}

func Test_StructWithNilPtrField(t *testing.T) {
	type MyStruct struct {
		p *int
	}

	es := MyStruct{nil}

	fm := reflectfield.NewFieldsMap(&es, LevelAll)

	Convey("Empty struct with 1 nil field", t, func() {
		Convey("Should be invalid", func() {
			So(fm.IsValid, ShouldBeTrue)
			So(fm.Kind, ShouldEqual, reflect.Struct)
			So(fm.HasAnyNils, ShouldBeTrue)
		})

		Convey("Methods should work properly", func() {
			So(fm.NullFields(), ShouldHaveLength, 1)
		})
	})
}

func Test_StructWithOneElement(t *testing.T) {
	type MyStruct struct {
		s string
	}

	ms := MyStruct{"Hello World"}

	fm := reflectfield.NewFieldsMap(ms, Level1)

	Convey("Struct with one element", t, func() {
		Convey("Should initialize all fields", func() {
			So(fm.WrappersMap, ShouldNotBeNil)
			So(fm.FieldsMap, ShouldNotBeNil)
			So(fm.Wrappers, ShouldNotBeNil)
			So(fm.FieldNamesMap, ShouldNotBeNil)
			So(fm.TranspiledPrivateNames, ShouldNotBeNil)
			So(fm.TranspiledPublicNames, ShouldNotBeNil)
			So(fm.Length, ShouldBeGreaterThanOrEqualTo, 0)
		})

		Convey("Length should be 1", func() {
			So(fm.Length, ShouldEqual, 1)
		})

		Convey("Map and slices should be of len 1", func() {
			So(fm.Length, ShouldEqual, 1)
			So(len(*fm.WrappersMap), ShouldEqual, 1)
			So(len(*fm.FieldsMap), ShouldEqual, 1)
			So(len(*fm.Wrappers), ShouldEqual, 1)
			So(len(*fm.FieldNames), ShouldEqual, 1)
			So(len(*fm.FieldNamesMap), ShouldEqual, 1)
			So(len(*fm.TranspiledPublicNames), ShouldEqual, 1)
			So(len(*fm.TranspiledPrivateNames), ShouldEqual, 1)
		})

		Convey("Map should contain key name 's'", func() {
			So(*fm.FieldsMap, ShouldContainKey, "s")
			So(*fm.WrappersMap, ShouldContainKey, "s")
			So(*fm.FieldNamesMap, ShouldContainKey, "s")
		})
	})
}

func Test_ComplexStruct(t *testing.T) {
	type p struct {
		ptr *int64
	}

	type q struct {
		items []int
	}

	type r struct {
		x int32
		y byte
		z []string
	}

	type MyStruct struct {
		iSlice    []int
		iSlicePtr *[]int
		mp        map[string]int
		Mp        *map[string]string
	}

	ms := &MyStruct{
		iSlice:    []int{1, 2, 3},
		iSlicePtr: &[]int{42, 43, 44},
		mp: map[string]int{
			"one": 1,
			"two": 2,
		},
		Mp: &map[string]string{
			"name": "jon",
			"addr": "noland",
		},
	}

	fm := reflectfield.NewFieldsMap(ms, LevelAll)

	Convey("Complex struct with multiple fields", t, func() {
		Convey("Should initialize all fields", func() {
			So(fm.WrappersMap, ShouldNotBeNil)
			So(fm.FieldsMap, ShouldNotBeNil)
			So(fm.Wrappers, ShouldNotBeNil)
			So(fm.FieldNamesMap, ShouldNotBeNil)
			So(fm.TranspiledPrivateNames, ShouldNotBeNil)
			So(fm.TranspiledPublicNames, ShouldNotBeNil)
		})

		fieldMapExpectedLen := 4

		Convey("Map and slices should be of len 4", func() {
			So(fm.Length, ShouldEqual, fieldMapExpectedLen)
			So(len(*fm.WrappersMap), ShouldEqual, fieldMapExpectedLen)
			So(len(*fm.FieldsMap), ShouldEqual, fieldMapExpectedLen)
			So(len(*fm.Wrappers), ShouldEqual, fieldMapExpectedLen)
			So(len(*fm.FieldNames), ShouldEqual, fieldMapExpectedLen)
			So(len(*fm.FieldNamesMap), ShouldEqual, fieldMapExpectedLen)
			So(len(*fm.TranspiledPublicNames), ShouldEqual, 3)  // because of key mp -> Mp
			So(len(*fm.TranspiledPrivateNames), ShouldEqual, 3) // because of key Mp -> mp
		})

		filedNames := []string{"iSlice", "iSlicePtr", "mp", "Mp"}
		Convey("Maps should contain key names...", func() {
			for _, name := range filedNames {
				So(*fm.FieldsMap, ShouldContainKey, name)
				So(*fm.WrappersMap, ShouldContainKey, name)
				So(*fm.FieldNamesMap, ShouldContainKey, name)
				So(*fm.FieldNames, ShouldContain, name)
			}
		})
	})
}
