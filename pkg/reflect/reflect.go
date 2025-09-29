package reflect

import (
	"errors"
	goreflect "reflect"
)

var (
	ErrReflectReferenceNil              = errors.New("reference is nil")
	ErrReflectReferenceNotPointer       = errors.New("reference is not pointer")
	ErrReflectReferenceNotStruct        = errors.New("reference is must be struct")
	ErrReflectReferenceFieldNotSettable = errors.New("reference field is not settable")
	ErrReflectReferenceFieldNotFound    = errors.New("reference field not found")
	ErrReflectReferenceMethodNotFound   = errors.New("reference method not found")
)

type Reflect struct {
	currentReference interface{}
	currentValue     goreflect.Value
}

func New(reference interface{}) *Reflect {
	return &Reflect{
		currentReference: reference,
		currentValue:     goreflect.ValueOf(reference),
	}
}

func (r *Reflect) validate() error {
	if r.currentReference == nil {
		return ErrReflectReferenceNil
	}

	kind := r.currentValue.Kind()

	if kind != goreflect.Ptr {
		return ErrReflectReferenceNotPointer
	}

	if r.currentValue.IsNil() {
		return ErrReflectReferenceNil
	}

	return nil
}

func (r *Reflect) getRaw() (goreflect.Value, error) {
	if err := r.validate(); err != nil {
		return goreflect.Value{}, err
	}

	return r.currentValue, nil
}

func (r *Reflect) Get() (ref goreflect.Value, err error) {
	ref, err = r.getRaw()
	if err != nil {
		return goreflect.Value{}, err
	}

	ref = ref.Elem()

	if ref.Kind() != goreflect.Struct {
		return goreflect.Value{}, ErrReflectReferenceNotStruct
	}

	return
}

func (r *Reflect) getField(fieldName string) (goreflect.Value, error) {
	ref, err := r.Get()
	if err != nil {
		return goreflect.Value{}, err
	}

	field := ref.FieldByName(fieldName)
	if !field.IsValid() {
		return goreflect.Value{}, ErrReflectReferenceFieldNotFound
	}

	return field, nil
}

func (r *Reflect) GetFieldsName() ([]string, error) {
	ref, err := r.Get()
	if err != nil {
		return nil, err
	}

	refType := ref.Type()

	var names []string

	for i := 0; i < ref.NumField(); i++ {
		field := refType.Field(i)
		name := field.Name
		names = append(names, name)
	}

	return names, nil
}

func (r *Reflect) Field(fieldName string) (ReflectField, error) {
	field, err := r.getField(fieldName)
	if err != nil {
		return ReflectField{
			field: goreflect.Value{},
		}, err
	}

	return ReflectField{
		field: field,
	}, nil
}

func (r *Reflect) Method(methodName string) (ReflectMethod, error) {
	method := r.currentValue.MethodByName(methodName)

	if method.Kind() != goreflect.Func {
		return ReflectMethod{
			method: goreflect.Value{},
		}, ErrReflectReferenceMethodNotFound
	}

	return ReflectMethod{
		method: method,
	}, nil
}

type ReflectField struct {
	field goreflect.Value
}

func (rf *ReflectField) IsValid() bool {
	return rf.field.IsValid()
}

func (rf *ReflectField) CanSet() bool {
	return rf.field.CanSet()
}

func (rf *ReflectField) Type() goreflect.Type {
	return rf.field.Type()
}

func (rf *ReflectField) Kind() goreflect.Kind {
	return rf.field.Kind()
}

func (rf *ReflectField) GetValue() (goreflect.Value, error) {
	if !rf.field.IsValid() {
		return goreflect.Value{}, ErrReflectReferenceFieldNotFound
	}

	return rf.field, nil
}

func (rf *ReflectField) SetValue(value interface{}) error {
	field, err := rf.GetValue()
	if err != nil {
		return err
	}

	if !field.CanSet() {
		return ErrReflectReferenceFieldNotSettable
	}

	field.Set(goreflect.ValueOf(value))
	return nil
}

type ReflectMethod struct {
	method goreflect.Value
}

func (rm *ReflectMethod) buildParameters(args ...interface{}) ([]goreflect.Value, error) {
	params := make([]goreflect.Value, len(args))
	for i, arg := range args {
		params[i] = goreflect.ValueOf(arg)
	}

	return params, nil
}

func (rm *ReflectMethod) invoke(args ...interface{}) ([]interface{}, error) {
	if rm.method.IsNil() || !rm.method.IsValid() {
		return nil, ErrReflectReferenceMethodNotFound
	}

	var results []goreflect.Value

	if len(args) == 0 {
		results = rm.method.Call([]goreflect.Value{})
	} else {
		params, err := rm.buildParameters(args...)
		if err != nil {
			return nil, err
		}

		results = rm.method.Call(params)
	}

	resultValues := make([]interface{}, len(results))
	for i, result := range results {
		resultValues[i] = result.Interface()
	}

	return resultValues, nil
}

func (rm *ReflectMethod) Invoke(args ...interface{}) (interface{}, error) {
	results, err := rm.invoke(args...)
	if err != nil {
		return nil, err
	}

	result := results[0]
	errRaw := results[1]

	if errRaw != nil {
		return nil, errRaw.(error)
	}

	return result, nil
}
