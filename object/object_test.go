package object_test

import (
	"testing"

	"grol.io/grol/object"
)

func TestStringMapKey(t *testing.T) {
	hello1 := object.String{Value: "Hello World"}
	hello2 := object.String{Value: "Hello World"}
	diff1 := object.String{Value: "My name is johnny"}
	diff2 := object.String{Value: "My name is johnny"}
	if &hello1 == &hello2 {
		t.Errorf("strings pointer somehow same, unexpected")
	}

	m := object.NewMap()
	m = m.Set(hello1, diff1)

	v, ok := m.Get(hello2)
	if !ok {
		t.Errorf("no value found for key %v", hello2)
	}
	if v != diff1 {
		t.Errorf("value for key %v is %v, expected %v", hello2, v, diff1)
	}
	if !object.Equals(diff1, diff2) {
		t.Errorf("values aren't equal, unexpected")
	}
}

func TestMapStorageTransitionsAndHashability(t *testing.T) {
	m := object.NewMap()
	for i := 1; i <= object.MaxSmallMap; i++ {
		value := object.Integer{Value: int64(i)}
		m = m.Set(value, value)
	}
	if _, ok := m.(object.SmallMap); !ok || !object.Hashable(m) {
		t.Fatalf("map at the small-map limit is %T, hashable = %v", m, object.Hashable(m))
	}

	last := object.Integer{Value: int64(object.MaxSmallMap + 1)}
	big := m.Set(last, last)
	if _, ok := big.(*object.BigMap); !ok || object.Hashable(big) {
		t.Fatalf("map above the small-map limit is %T, hashable = %v", big, object.Hashable(big))
	}
	if value, ok := big.Get(last); !ok || value != last {
		t.Fatalf("new entry after growing = %v, %v", value, ok)
	}
	if _, ok := m.Get(last); ok {
		t.Fatal("growing the map modified the original small map")
	}

	rest := big.Rest()
	if _, ok := rest.(object.SmallMap); !ok || !object.Hashable(rest) {
		t.Fatalf("rest at the small-map limit is %T, hashable = %v", rest, object.Hashable(rest))
	}
	shrunk := rest.(object.SmallMap)
	if value, ok := shrunk.Get(last); !ok || value != last {
		t.Fatalf("last entry after shrinking = %v, %v", value, ok)
	}
	if _, ok := shrunk.Get(object.Integer{Value: 1}); ok {
		t.Fatal("rest kept the first entry")
	}
}

func TestExtensionUsage(t *testing.T) {
	cmd := object.Extension{
		Name: "cmdname",
		ArgTypes: []object.Type{
			object.INTEGER,
			object.FLOAT,
			object.STRING,
		},
		MinArgs: 3,
		MaxArgs: 6,
	}
	actual := cmd.Inspect()
	expected := "cmdname(integer, float, string, arg4..arg6)"
	if actual != expected {
		t.Errorf("cmd.Inspect() test 3-6 args got %q, expected %q", actual, expected)
	}
	cmd.MaxArgs = -1
	actual = cmd.Inspect()
	expected = "cmdname(integer, float, string, ..)"
	if actual != expected {
		t.Errorf("cmd.Inspect() test unlimited args got %q, expected %q", actual, expected)
	}
}

func TestIsConstantIdentifier(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"PI", true},
		{"FOO_BAR", true},
		{"_FOO_BAR", false},
		{"Foo", false},
		{"E", true},
		{"PI2", true},
		{"P2P", true},
		{"2PI", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := object.Constant(tt.name)
			if actual != tt.expected {
				t.Errorf("object.IsConstantIdentifier(%q) got %v, expected %v", tt.name, actual, tt.expected)
			}
		})
	}
}
