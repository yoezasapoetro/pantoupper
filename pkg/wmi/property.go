package wmi

import (
	"fmt"
	"reflect"
	"strconv"

	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
)

type WMIProperty struct {
	Name  string
	Value any
}

type WMIPropertyBuilder struct {
	instance          *basewmi.WmiInstance
	instanceReference any
	errors            []error
	properties        []WMIProperty
}

func NewWMIPropertyBuilder(instance *basewmi.WmiInstance, instanceReference any) *WMIPropertyBuilder {
	return &WMIPropertyBuilder{
		instance:          instance,
		instanceReference: instanceReference,
	}
}

func (pb *WMIPropertyBuilder) convertFieldValue(value any, targetKind reflect.Kind) (any, error) {
	if value == nil {
		return nil, fmt.Errorf("cannot convert nil value")
	}

	switch targetKind {
	case reflect.Int16:
		return pb.convertNumeric(value, 16, true)
	case reflect.Uint16:
		return pb.convertNumeric(value, 16, false)
	case reflect.Uint32:
		return pb.convertNumeric(value, 32, false)
	case reflect.Uint64:
		return pb.convertNumeric(value, 64, false)
	case reflect.String:
		return fmt.Sprintf("%v", value), nil
	case reflect.Bool:
		return value, nil
	default:
		return nil, fmt.Errorf("unsupported target type: %v", targetKind)
	}
}

func (pb *WMIPropertyBuilder) convertNumeric(value any, bits int, signed bool) (any, error) {
	var val int64
	var err error

	switch v := value.(type) {
	case string:
		val, err = strconv.ParseInt(v, 10, bits)
		if err != nil {
			return nil, err
		}
	case int64:
		val = v
	case int32:
		val = int64(v)
	case int16:
		val = int64(v)
	default:
		return nil, fmt.Errorf("cannot convert %T to numeric type", value)
	}

	if signed {
		return pb.createSignedValue(val, bits)
	} else {
		return pb.createUnsignedValue(uint64(val), bits)
	}
}

func (pb *WMIPropertyBuilder) createSignedValue(val int64, bits int) (any, error) {
	switch bits {
	case 16:
		return int16(val), nil
	case 32:
		return int32(val), nil
	case 64:
		return val, nil
	default:
		return nil, fmt.Errorf("unsupported bit size: %d", bits)
	}
}

func (pb *WMIPropertyBuilder) createUnsignedValue(val uint64, bits int) (any, error) {
	switch bits {
	case 16:
		return uint16(val), nil
	case 32:
		return uint32(val), nil
	case 64:
		return val, nil
	default:
		return nil, fmt.Errorf("unsupported bit size: %d", bits)
	}
}

func (pb *WMIPropertyBuilder) getClassName() string {
	return pb.instance.GetClassName()
}

func (pb *WMIPropertyBuilder) getFieldTarget(name string) (reflect.StructField, error) {
	instanceReferenceType := reflect.TypeOf(pb.instanceReference)

	if instanceReferenceType.Kind() != reflect.Ptr {
		return reflect.StructField{}, fmt.Errorf("[%s] instance reference must be a pointer", pb.getClassName())
	}

	instanceReferenceElem := instanceReferenceType.Elem()

	if instanceReferenceElem.Kind() != reflect.Struct {
		return reflect.StructField{}, fmt.Errorf("[%s] instance reference must be a struct got %v", pb.getClassName(), instanceReferenceElem.Kind())
	}

	fieldTarget, ok := instanceReferenceElem.FieldByName(name)
	if !ok {
		return reflect.StructField{}, fmt.Errorf("[%s] field %s not found in type %s", pb.getClassName(), name, instanceReferenceType)
	}

	return fieldTarget, nil
}

func (pb *WMIPropertyBuilder) GetInstanceProperty(name string) *WMIPropertyBuilder {
	baseValue, err := pb.instance.GetProperty(name)

	if err != nil {
		pb.errors = append(pb.errors, fmt.Errorf("[%s] property (%s): %s", pb.getClassName(), name, err.Error()))
		return pb
	}

	fieldTarget, err := pb.getFieldTarget(name)
	if err != nil {
		pb.errors = append(pb.errors, fmt.Errorf("[%s] property (%s): %s", pb.getClassName(), name, err.Error()))
		return pb
	}

	targetKind := fieldTarget.Type.Kind()
	value, err := pb.convertFieldValue(baseValue, targetKind)

	if err != nil {
		pb.errors = append(pb.errors, fmt.Errorf("[%s] property (%s): %s", pb.getClassName(), name, err.Error()))
		return pb
	}

	pb.properties = append(pb.properties, WMIProperty{
		Name:  name,
		Value: value,
	})

	return pb
}

func (pb *WMIPropertyBuilder) extractError() error {
	for _, err := range pb.errors {
		return err
	}

	return nil
}

func (pb *WMIPropertyBuilder) GetProperties() ([]WMIProperty, error) {
	return pb.properties, pb.extractError()
}
