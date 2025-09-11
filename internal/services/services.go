package services

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/instance"
	"github.com/microsoft/wmi/pkg/base/query"
	"github.com/microsoft/wmi/pkg/constant"
	wmi "github.com/microsoft/wmi/pkg/wmiinstance"
)

type MetricService interface {
	GetMemories()
	GetDisks()
	GetProcessors()
}

type metrics struct {
	whost *host.WmiHost
}

func New(whost *host.WmiHost) *metrics {
	return &metrics{whost: whost}
}

func (m *metrics) GetMemories() (*Memory, error) {
	return GetMemory(m.whost)
}

func (m *metrics) GetDisks() ([]*DiskUsage, error) {
	return GetLogicalDisks(m.whost)
}

func (m *metrics) GetProcessors() (uint64, error) {
	return GetProcessor(m.whost)
}

// func (m *metrics) GetSystems() (*Systems, error) {
// 	return GetSystems(m.whost)
// }

// func (m *metrics) GetNetworks() {
// 	// Implementation for getting networks
// }

func instanceHandler(whost *host.WmiHost, inquery *query.WmiQuery) (instances wmi.WmiInstanceCollection, err error) {
	instances, err = instance.GetWmiInstancesFromHost(whost, string(constant.CimV2), inquery)

	return
}

type ErrInstanceProperty struct {
	PropertyName string
	Err          error
}

type ErrInstances struct {
	Instance string
	Errors   []ErrInstanceProperty
}

func createErrorHandlerFor(instanceName string) *ErrInstances {
	instance := &ErrInstances{
		Instance: instanceName,
		Errors:   make([]ErrInstanceProperty, 0),
	}

	return instance
}

func (eip *ErrInstances) ErrorAppend(err error, reason string) {
	errString := fmt.Errorf("[%s]: (%s): %+v", eip.Instance, reason, err)

	eip.Errors = append(eip.Errors, ErrInstanceProperty{PropertyName: "Init", Err: errString})
}

func (eip *ErrInstances) ErrorPropertyAppend(propName string, err error) {
	errString := fmt.Errorf("[%s]: Property (%s): %+v", eip.Instance, propName, err)

	eip.Errors = append(eip.Errors, ErrInstanceProperty{PropertyName: propName, Err: errString})
}

// TypeConverter handles type conversions for WMI field values
type TypeConverter struct{}

// ConvertFieldValue converts a WMI field value to the target type
func (c *TypeConverter) ConvertFieldValue(value any, targetKind reflect.Kind) (reflect.Value, error) {
	if value == nil {
		return reflect.Value{}, fmt.Errorf("cannot convert nil value")
	}

	switch targetKind {
	case reflect.Int16:
		return c.convertNumeric(value, 16, true)
	case reflect.Uint16:
		return c.convertNumeric(value, 16, false)
	case reflect.Uint32:
		return c.convertNumeric(value, 32, false)
	case reflect.Uint64:
		return c.convertNumeric(value, 64, false)
	case reflect.String:
		return reflect.ValueOf(fmt.Sprintf("%v", value)), nil
	case reflect.Bool:
		return reflect.ValueOf(value), nil
	default:
		return reflect.Value{}, fmt.Errorf("unsupported target type: %v", targetKind)
	}
}

// convertNumeric handles all numeric conversions with a single method
func (c *TypeConverter) convertNumeric(value interface{}, bits int, signed bool) (reflect.Value, error) {
	switch v := value.(type) {
	case string:
		if signed {
			val, err := strconv.ParseInt(v, 10, bits)
			if err != nil {
				return reflect.Value{}, err
			}
			return c.createSignedValue(val, bits)
		} else {
			val, err := strconv.ParseUint(v, 10, bits)
			if err != nil {
				return reflect.Value{}, err
			}
			return c.createUnsignedValue(val, bits)
		}
	case int64, int32, int16:
		val := reflect.ValueOf(value).Int()
		if signed {
			return c.createSignedValue(val, bits)
		} else {
			return c.createUnsignedValue(uint64(val), bits)
		}
	default:
		return reflect.Value{}, fmt.Errorf("cannot convert %T to numeric type", value)
	}
}

// createSignedValue creates a properly typed signed value
func (c *TypeConverter) createSignedValue(val int64, bits int) (reflect.Value, error) {
	switch bits {
	case 16:
		return reflect.ValueOf(int16(val)), nil
	case 32:
		return reflect.ValueOf(int32(val)), nil
	case 64:
		return reflect.ValueOf(val), nil
	default:
		return reflect.Value{}, fmt.Errorf("unsupported bit size: %d", bits)
	}
}

// createUnsignedValue creates a properly typed unsigned value
func (c *TypeConverter) createUnsignedValue(val uint64, bits int) (reflect.Value, error) {
	switch bits {
	case 16:
		return reflect.ValueOf(uint16(val)), nil
	case 32:
		return reflect.ValueOf(uint32(val)), nil
	case 64:
		return reflect.ValueOf(val), nil
	default:
		return reflect.Value{}, fmt.Errorf("unsupported bit size: %d", bits)
	}
}

// getPropertyValue retrieves a property value from a WMI instance
func getPropertyValue(instance reflect.Value, fieldName string) (any, error) {
	method := instance.MethodByName("GetProperty")
	if !method.IsValid() {
		return nil, fmt.Errorf("GetProperty method not found")
	}

	results := method.Call([]reflect.Value{reflect.ValueOf(fieldName)})
	if len(results) != 2 {
		return nil, fmt.Errorf("GetProperty returned unexpected number of results")
	}

	value := results[0].Interface()
	err := results[1].Interface()

	if err != nil {
		return nil, err.(error)
	}

	return value, nil
}

// setFieldValue sets a field value on the target struct using reflection
func setFieldValue(target reflect.Value, fieldName string, value interface{}, converter *TypeConverter) error {
	methodName := "Set" + fieldName
	method := target.MethodByName(methodName)

	if !method.IsValid() {
		return fmt.Errorf("method %s not found", methodName)
	}

	elem := target.Elem()
	field, ok := elem.Type().FieldByName(fieldName)
	if !ok {
		return fmt.Errorf("field %s not found", fieldName)
	}

	convertedValue, err := converter.ConvertFieldValue(value, field.Type.Kind())
	if err != nil {
		return fmt.Errorf("failed to convert field %s: %w", fieldName, err)
	}

	method.Call([]reflect.Value{convertedValue})
	return nil
}

// processSingleField handles the processing of a single field
func processSingleField(baseInstance, targetInstance reflect.Value, fieldName string, converter *TypeConverter, errorBag *ErrInstances) {
	value, err := getPropertyValue(baseInstance, fieldName)
	if err != nil {
		errorBag.ErrorPropertyAppend(fieldName, err)
		return
	}

	err = setFieldValue(targetInstance, fieldName, value, converter)
	if err != nil {
		errorBag.ErrorPropertyAppend(fieldName, err)
		return
	}
}

func instanceFieldsDeserialization(fields []string, instance any, instanceStruct any, errorBag *ErrInstances) {
	// Basic validation
	if instance == nil || instanceStruct == nil {
		return
	}

	instanceValue := reflect.ValueOf(instanceStruct)
	baseInstanceValue := reflect.ValueOf(instance)

	// Create type converter
	converter := &TypeConverter{}

	for _, field := range fields {
		if baseInstanceValue.Kind() == reflect.Ptr && instanceValue.Kind() == reflect.Ptr {
			processSingleField(baseInstanceValue, instanceValue, field, converter, errorBag)
		}
	}
}
