package wmi

import (
	"fmt"
	goreflect "reflect"

	"github.com/microsoft/wmi/pkg/base/host"
	"github.com/microsoft/wmi/pkg/base/instance"
	"github.com/microsoft/wmi/pkg/base/query"
	"github.com/microsoft/wmi/pkg/constant"
	basewmi "github.com/microsoft/wmi/pkg/wmiinstance"
	"github.com/yoezasapoetro/pantoupper/pkg/reflect"
)

// WMIQueryFilters represents a collection of WMI query filters
type WMIQueryFilters []*query.WmiQueryFilter

// WMIQuerySelectFields represents selected fields for WMI query
type WMIQuerySelectFields []string

type ComponentQueryBuilder interface {
	Create(className string) *ComponentQueryBuilder
	WithFilter(prop string, value string) *ComponentQueryBuilder
	WithFilterComparator(prop string, value string, comparer query.CompareOperator) *ComponentQueryBuilder
	WithSelectedFields(fields ...string) *ComponentQueryBuilder
	Build() (*query.WmiQuery, error)
}

// wmiComponentQueryBuilder implements the WmiComponentQueryBuilder interface
type WmiComponentQueryBuilder struct {
	className    string
	filters      WMIQueryFilters
	selectFields WMIQuerySelectFields
}

// newWmiComponentQueryBuilder creates a new query builder (Factory Pattern)
func newWmiComponentQueryBuilder() *WmiComponentQueryBuilder {
	return &WmiComponentQueryBuilder{
		className:    "",
		filters:      []*query.WmiQueryFilter{},
		selectFields: []string{},
	}
}

// Create sets the WMI class name for the query
func (qb *WmiComponentQueryBuilder) Create(className string) *WmiComponentQueryBuilder {
	qb.className = className
	return qb
}

// WithFilter adds a simple equality filter
func (qb *WmiComponentQueryBuilder) WithFilter(prop string, value string) *WmiComponentQueryBuilder {
	qb.WithFilterComparator(prop, value, query.Equals)
	return qb
}

// WithFilterComparator adds a filter with custom comparison operator
func (qb *WmiComponentQueryBuilder) WithFilterComparator(prop string, value string, comparer query.CompareOperator) *WmiComponentQueryBuilder {
	qb.filters = append(qb.filters, query.NewWmiQueryFilter(prop, value, comparer))
	return qb
}

// WithSelectedFields sets the fields to select in the query
func (qb *WmiComponentQueryBuilder) WithSelectedFields(fields ...string) *WmiComponentQueryBuilder {
	qb.selectFields = fields
	return qb
}

// Build creates the final WMI query
func (qb *WmiComponentQueryBuilder) Build() (*query.WmiQuery, error) {
	if qb.className == "" {
		return nil, fmt.Errorf("class name cannot be empty")
	}

	wmiQuery := query.NewWmiQuery(qb.className)

	// Add filters
	for _, filter := range qb.filters {
		wmiQuery.AddFilter(filter.Name, filter.Value)
	}

	// Add selected fields
	if len(qb.selectFields) > 0 {
		wmiQuery.SelectList = qb.selectFields
	}

	return wmiQuery, nil
}

// WmiComponentBuilderFunc defines the strategy pattern for configuring queries
type WmiComponentQueryBuilderFunc func(builder *WmiComponentQueryBuilder) *WmiComponentQueryBuilder

// WmiComponentInstanceFunc defines the strategy pattern for processing WMI instances
type WmiComponentInstanceFunc func(instance *basewmi.WmiInstance) (interface{}, error)

// WmiComponentStructReferenceFunc defines the strategy pattern for handling results
type WmiComponentStructReferenceFunc func(reference interface{}) *WmiComponentQueryBuilder

// WmiComponentBuilder implements the Builder pattern for WMI operations
type WmiComponentBuilder struct {
	whost           *host.WmiHost
	builder         *WmiComponentQueryBuilder
	instanceFunc    WmiComponentInstanceFunc
	result          interface{}
	queryConfigFunc WmiComponentQueryBuilderFunc
}

// NewWmiComponentBuilder creates a new WMI component builder (Factory Pattern)
func NewWmiComponentBuilder(whost *host.WmiHost) *WmiComponentBuilder {
	return &WmiComponentBuilder{
		whost:   whost,
		builder: newWmiComponentQueryBuilder(),
	}
}

// WithQuery configures the WMI query using the strategy pattern
func (b *WmiComponentBuilder) WithQuery(className string, callback WmiComponentQueryBuilderFunc) *WmiComponentBuilder {
	b.builder.Create(className)
	if callback != nil {
		b.queryConfigFunc = callback
		callback(b.builder)
	}
	return b
}

// WithComponentInstance sets the instance processing function (Strategy Pattern)
func (b *WmiComponentBuilder) WithComponentInstance(instance WmiComponentInstanceFunc) *WmiComponentBuilder {
	b.instanceFunc = instance
	return b
}

// WithResults sets the target struct for results (Strategy Pattern)
func (b *WmiComponentBuilder) WithResults(result interface{}) *WmiComponentBuilder {
	b.result = result
	return b
}

func (b *WmiComponentBuilder) hostInstance(wmiQuery *query.WmiQuery) (basewmi.WmiInstanceCollection, error) {
	instances, err := instance.GetWmiInstancesFromHost(b.whost, string(constant.CimV2), wmiQuery)
	if err != nil {
		return nil, err
	}

	return instances, nil
}

// Build executes the WMI query and processes results (Builder Pattern completion)
func (b *WmiComponentBuilder) Build() error {
	if b.builder.className == "" {
		return fmt.Errorf("query class name not specified")
	}

	// Build the WMI query
	wmiQuery, err := b.builder.Build()
	if err != nil {
		return fmt.Errorf("failed to build WMI query: %w", err)
	}

	// Execute the query
	instances, err := b.hostInstance(wmiQuery)
	if err != nil {
		return fmt.Errorf("failed to execute WMI query: %w", err)
	}
	defer instances.Close()

	// Process results
	if b.result != nil {
		return b.processResults(instances)
	}

	b.reset()

	return nil
}

// processResults handles the extraction of data from WMI instances
func (b *WmiComponentBuilder) processResults(instances basewmi.WmiInstanceCollection) error {
	result := reflect.New(b.result)

	// Process each instance
	for _, instance := range instances {
		var processedInstance interface{}
		var err error

		// Apply instance processing function if provided
		if b.instanceFunc != nil {
			processedInstance, err = b.instanceFunc(instance)
			if err != nil {
				panic("failed to process instance: " + err.Error())
			}
		}

		// Extract properties to result struct
		if err := b.extractProperties(processedInstance, result); err != nil {
			return fmt.Errorf("failed to extract properties: %w", err)
		}

		// For single result scenarios, break after first instance
		if !b.isSliceResult() {
			break
		}
	}

	return nil
}

// extractProperties copies properties from WMI instance to result struct
func (b *WmiComponentBuilder) extractProperties(source interface{}, target *reflect.Reflect) error {
	sourceValue := reflect.New(source)

	method, err := sourceValue.Method("GetProperty")
	if err != nil {
		return err
	}

	fieldNames, err := target.GetFieldsName()
	if err != nil {
		return err
	}

	for _, fieldName := range fieldNames {
		result, err := method.Invoke(fieldName)
		if err != nil {
			return err
		}

		targetField, err := target.Field(fieldName)
		if err != nil {
			continue
		}

		sourceField := goreflect.ValueOf(result)

		if sourceField.Type().AssignableTo(targetField.Type()) {
			targetField.SetValue(result)
		} else if sourceField.Kind() == targetField.Kind() {
			switch sourceField.Kind() {
			case goreflect.String:
				targetField.SetValue(result)
			case goreflect.Int, goreflect.Int8, goreflect.Int16, goreflect.Int32, goreflect.Int64:
				targetField.SetValue(result)
			case goreflect.Uint, goreflect.Uint8, goreflect.Uint16, goreflect.Uint32, goreflect.Uint64:
				targetField.SetValue(result)
			case goreflect.Float32, goreflect.Float64:
				targetField.SetValue(result)
			case goreflect.Bool:
				targetField.SetValue(result)
			}
		}
	}

	/*
		sourceValue := reflect.ValueOf(source)
		if sourceValue.Kind() == reflect.Ptr {
			sourceValue = sourceValue.Elem()
		}

		sourceType := sourceValue.Type()

		// Iterate through source struct fields
		for i := 0; i < sourceValue.NumField(); i++ {
			sourceField := sourceValue.Field(i)
			sourceFieldName := sourceType.Field(i).Name

			// Find matching field in target struct
			targetField := target.FieldByName(sourceFieldName)
			if !targetField.IsValid() || !targetField.CanSet() {
				continue
			}

			// Type-compatible assignment
			if sourceField.Type().AssignableTo(targetField.Type()) {
				targetField.Set(sourceField)
			} else if sourceField.Kind() == targetField.Kind() {
				// Same kind but different types - attempt conversion
				switch sourceField.Kind() {
				case reflect.String:
					targetField.SetString(sourceField.String())
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					targetField.SetInt(sourceField.Int())
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					targetField.SetUint(sourceField.Uint())
				case reflect.Float32, reflect.Float64:
					targetField.SetFloat(sourceField.Float())
				case reflect.Bool:
					targetField.SetBool(sourceField.Bool())
				}
			}
		}
	*/

	return nil
}

// isSliceResult checks if the result is a slice (for multiple instances)
func (b *WmiComponentBuilder) isSliceResult() bool {
	resultValue := goreflect.ValueOf(b.result)
	if resultValue.Kind() == goreflect.Ptr {
		resultValue = resultValue.Elem()
	}
	return resultValue.Kind() == goreflect.Slice
}

// Reset clears the builder state for reuse
func (b *WmiComponentBuilder) reset() *WmiComponentBuilder {
	b.builder = newWmiComponentQueryBuilder()
	b.instanceFunc = nil
	b.result = nil
	b.queryConfigFunc = nil
	return b
}
