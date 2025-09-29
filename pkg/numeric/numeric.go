package numeric

import (
	"errors"
	"fmt"
	goreflect "reflect"
	"strconv"
)

var (
	ErrNumericConversionUnsupportedType            = errors.New("unsupported target type")
	ErrNumericConversionUnableConvertToNumericType = errors.New("unable to convert to numeric type")
	ErrNumericConversionUnsupportedBitSize         = errors.New("unsupported bit size")
)

type NumericConverter struct {
	value interface{}
}

func NewNumericConverter(value interface{}) *NumericConverter {
	return &NumericConverter{
		value: value,
	}
}

func (nc *NumericConverter) To(targetKind goreflect.Kind) (any, error) {
	if nc.value == nil {
		return nil, nil
	}

	switch targetKind {
	case goreflect.Int16:
		return nc.convertNumeric(16, true)
	case goreflect.Uint16:
		return nc.convertNumeric(16, false)
	case goreflect.Uint32:
		return nc.convertNumeric(32, false)
	case goreflect.Uint64:
		return nc.convertNumeric(64, false)
	case goreflect.String:
		return fmt.Sprintf("%v", nc.value), nil
	case goreflect.Bool:
		return nc.value, nil
	default:
		return nil, ErrNumericConversionUnsupportedType
	}
}

func (nc *NumericConverter) convertNumeric(bits int, signed bool) (any, error) {
	var val int64
	var err error

	switch v := nc.value.(type) {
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
		return nil, ErrNumericConversionUnableConvertToNumericType
	}

	if signed {
		return nc.createSignedValue(val, bits)
	} else {
		return nc.createUnsignedValue(uint64(val), bits)
	}
}

func (nc *NumericConverter) createSignedValue(val int64, bits int) (any, error) {
	switch bits {
	case 16:
		return int16(val), nil
	case 32:
		return int32(val), nil
	case 64:
		return val, nil
	default:
		return nil, ErrNumericConversionUnsupportedBitSize
	}
}

func (nc *NumericConverter) createUnsignedValue(val uint64, bits int) (any, error) {
	switch bits {
	case 16:
		return uint16(val), nil
	case 32:
		return uint32(val), nil
	case 64:
		return val, nil
	default:
		return nil, ErrNumericConversionUnsupportedBitSize
	}
}
