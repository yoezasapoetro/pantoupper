package reflect_test

import (
	"errors"
	"testing"

	goreflect "reflect"

	"github.com/stretchr/testify/assert"
	reflect "github.com/yoezasapoetro/pantoupper/pkg/reflect"
)

type AStruct struct {
	Name string
}

type BStruct struct {
	*AStruct
}

func (bb *BStruct) CallMe() (string, error) {
	return "Hello, I call you baby!", nil
}

func (bb *BStruct) CallMeByYourMomName(yourMomName string) (string, error) {
	return "Hello, I'm your dad now!", nil
}

// Test structs for comprehensive testing
type TestStruct struct {
	StringField string
	IntField    int
	BoolField   bool
	Private     string // private field for testing non-settable scenarios
}

type MethodTestStruct struct{}

func (m *MethodTestStruct) NoParams() (string, error) {
	return "no_params_result", nil
}

func (m *MethodTestStruct) WithParams(param1 string, param2 int) (string, error) {
	return param1 + "_" + string(rune(param2)), nil
}

func (m *MethodTestStruct) ReturnsError() (string, error) {
	return "", errors.New("test error")
}

func TestEmbeddedStruct(t *testing.T) {
	assert := assert.New(t)

	// Test setup with embedded struct
	a := &AStruct{
		Name: "test",
	}

	b := &BStruct{a}

	// Test 1: Create reflect instance and validate it's not nil
	ref := reflect.New(b)
	assert.NotNil(ref, "Reflect instance should not be nil")

	// Test 2: Test Get method with embedded struct
	value, err := ref.Get()
	assert.Nil(err, "Get should not return error for valid embedded struct")
	assert.True(value.IsValid(), "Returned value should be valid")
	assert.Equal(goreflect.Struct, value.Kind(), "Returned value should be a struct")

	// Test 3: Test Field access on embedded struct field
	field, err := ref.Field("Name")
	assert.Nil(err, "Field access should not return error for existing embedded field")
	assert.NotNil(field, "Field should not be nil")

	// Test 4: Test field value modification
	err = field.SetValue("test1")
	assert.Nil(err, "SetFieldValue should not return error for valid field")
	assert.Equal("test1", b.Name, "Embedded struct field should be modified")
	assert.Equal("test1", a.Name, "Original struct field should also be modified")

	// Test 5: Test method invocation with no parameters
	method, err := ref.Method("CallMe")
	assert.Nil(err, "Method access should not return error for existing method")
	assert.NotNil(method, "Method should not be nil")

	result1, err := method.Invoke()
	assert.Nil(err, "Method invocation should not return error for valid method")
	assert.NotNil(result1, "Method result should not be nil")
	assert.Equal("Hello, I call you baby!", result1.(string), "Method result should match expected value")

	// Test 6: Test method invocation with parameters
	method, err = ref.Method("CallMeByYourMomName")
	assert.Nil(err, "Method access should not return error for existing method")
	assert.NotNil(method, "Method should not be nil")

	result2, err := method.Invoke("Eve")
	assert.Nil(err, "Method invocation with parameters should not return error")
	assert.NotNil(result2, "Method result with parameters should not be nil")
	assert.Equal("Hello, I'm your dad now!", result2.(string), "Method result with parameters should match expected value")

	// Test 7: Test field access after modification
	field, err = ref.Field("Name")
	assert.Nil(err, "Field access should still work after modification")

	// Test 8: Test accessing non-existing field on embedded struct
	_, err = ref.Field("NonExistentField")
	assert.NotNil(err, "Field access should return error for non-existing field")
	assert.Equal(reflect.ErrReflectReferenceFieldNotFound, err, "Should return correct error for non-existing field")

	// Test 9: Test accessing non-existing method on embedded struct
	_, err = ref.Method("NonExistentMethod")
	assert.NotNil(err, "Method access should return error for non-existing method")
	assert.Equal(reflect.ErrReflectReferenceMethodNotFound, err, "Should return correct error for non-existing method")

	// Test 10: Test multiple field modifications
	modifications := []string{"modified1", "modified2", "final_value"}
	for i, expectedValue := range modifications {
		field, err := ref.Field("Name")
		assert.Nil(err, "Field access should not fail during iteration %d", i)

		err = field.SetValue(expectedValue)
		assert.Nil(err, "Field modification should not fail during iteration %d", i)
		assert.Equal(expectedValue, b.Name, "Field value should match expected value during iteration %d", i)
		assert.Equal(expectedValue, a.Name, "Original struct field should match during iteration %d", i)
	}

	// Test 11: Test final state validation
	assert.Equal("final_value", b.Name, "Final embedded struct field value should be correct")
	assert.Equal("final_value", a.Name, "Final original struct field value should be correct")

	// Test 12: Test method invocation with different parameters
	testCases := []struct {
		param    string
		expected string
	}{
		{"Alice", "Hello, I'm your dad now!"},
		{"Bob", "Hello, I'm your dad now!"},
		{"Charlie", "Hello, I'm your dad now!"},
	}

	for _, tc := range testCases {
		method, err := ref.Method("CallMeByYourMomName")
		assert.Nil(err, "Method access should not return error for existing method")
		assert.NotNil(method, "Method should not be nil")

		result, err := method.Invoke(tc.param)
		assert.Nil(err, "Method invocation should not fail with parameter: %s", tc.param)
		assert.Equal(tc.expected, result.(string), "Method result should match expected for parameter: %s", tc.param)
	}
}

// Test New function
func TestNew(t *testing.T) {
	assert := assert.New(t)

	// Test with valid struct pointer
	testStruct := &TestStruct{StringField: "test"}
	ref := reflect.New(testStruct)
	assert.NotNil(ref)

	// Test with nil reference
	ref = reflect.New(nil)
	assert.NotNil(ref) // New should still return a Reflect instance even with nil

	// Test with non-pointer reference
	nonPointer := TestStruct{StringField: "test"}
	ref = reflect.New(nonPointer)
	assert.NotNil(ref) // New should still return a Reflect instance
}

// Test Get method
func TestGet(t *testing.T) {
	assert := assert.New(t)

	// Test with valid struct pointer
	testStruct := &TestStruct{StringField: "test"}
	ref := reflect.New(testStruct)

	value, err := ref.Get()
	assert.Nil(err)
	assert.True(value.IsValid())
	assert.Equal(goreflect.Struct, value.Kind())
	assert.Equal("test", value.FieldByName("StringField").String())

	// Test with nil reference
	ref = reflect.New(nil)
	value, err = ref.Get()
	assert.NotNil(err)
	assert.Equal(reflect.ErrReflectReferenceNil, err)
	assert.False(value.IsValid())

	// Test with non-pointer reference
	nonPointer := TestStruct{StringField: "test"}
	ref = reflect.New(nonPointer)
	value, err = ref.Get()
	assert.NotNil(err)
	assert.Equal(reflect.ErrReflectReferenceNotPointer, err)
	assert.False(value.IsValid())

	// Test with pointer to non-struct
	intPtr := 42
	ref = reflect.New(&intPtr)
	value, err = ref.Get()
	assert.NotNil(err)
	assert.Equal(reflect.ErrReflectReferenceNotStruct, err)
	assert.False(value.IsValid())
}
