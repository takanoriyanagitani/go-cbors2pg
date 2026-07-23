package cbors2pg

import (
	"errors"
	"iter"
	"maps"
	"strings"
	"time"
)

var (
	ErrNotBool    error = errors.New("not a bool")
	ErrNotUint64        = errors.New("not a uint64")
	ErrNotInt64         = errors.New("not an int64")
	ErrNotFloat64       = errors.New("not a float64")
	ErrNotBytes         = errors.New("not []byte")
	ErrNotString        = errors.New("not string")
	ErrNotAny           = errors.New("not []any")
	ErrNotTime          = errors.New("not time")

	ErrNotUUID = errors.New("not uuid")
)

type AnyVal struct{ raw any }

// ToBool converts AnyVal to bool.
func (a AnyVal) ToBool() (bool, error) {
	switch bval := a.raw.(type) {
	case bool:
		return bval, nil
	default:
		return false, ErrNotBool
	}
}

// ToUint64 converts AnyVal to uint64.
func (a AnyVal) ToUint64() (uint64, error) {
	switch bval := a.raw.(type) {
	case uint64:
		return bval, nil
	default:
		return 0, ErrNotUint64
	}
}

// ToInt64 converts AnyVal to int64.
func (a AnyVal) ToInt64() (int64, error) {
	switch bval := a.raw.(type) {
	case int64:
		return bval, nil
	default:
		return 0, ErrNotInt64
	}
}

// ToFloat64 converts AnyVal to float64.
func (a AnyVal) ToFloat64() (float64, error) {
	switch bval := a.raw.(type) {
	case float64:
		return bval, nil
	default:
		return 0, ErrNotFloat64
	}
}

// ToBytes converts AnyVal to []byte.
func (a AnyVal) ToBytes() ([]byte, error) {
	switch bval := a.raw.(type) {
	case []byte:
		return bval, nil
	default:
		return nil, ErrNotBytes
	}
}

// ToString converts AnyVal to string.
func (a AnyVal) ToString() (string, error) {
	switch bval := a.raw.(type) {
	case string:
		return bval, nil
	default:
		return "", ErrNotString
	}
}

// AsAny converts AnyVal to any.
func (a AnyVal) AsAny() (any, error) {
	return a.raw, nil
}

// ToSliceAny converts AnyVal to []any. This assumes the underlying type is a slice or array of basic types.
func (a AnyVal) ToSliceAny() ([]any, error) {
	switch bval := a.raw.(type) {
	case []any:
		return bval, nil
	default:
		return nil, ErrNotAny
	}
}

// ToTime converts AnyVal to time.Time.
func (a AnyVal) ToTime() (time.Time, error) {
	switch bval := a.raw.(type) {
	case time.Time:
		return bval, nil
	default:
		return time.Time{}, ErrNotTime
	}
}

type GenericMap map[any]any

type BasicMap map[string]any

func (g GenericMap) ToBasic() BasicMap {
	var pairs iter.Seq2[any, any] = maps.All(g)
	var mapd iter.Seq2[string, any] = func(yield func(string, any) bool) {
		for key, val := range pairs {
			aval := AnyVal{raw: key}
			skey, err := aval.ToString()
			if nil != err {
				continue
			}

			if !yield(skey, val) {
				return
			}
		}
	}
	return maps.Collect(mapd)
}

type AnyRow []any

type AnyToAny func(any) (any, error)

func DoubleToReal(dbl any) (any, error) {
	aval := AnyVal{raw: dbl}
	dval, err := aval.ToFloat64()
	var ret float32 = float32(dval)
	return ret, err
}

func BytesToUUID(bval any) (any, error) {
	var ret [16]byte

	aval := AnyVal{raw: bval}
	sval, err := aval.ToBytes()
	if nil != err {
		return ret, err
	}

	if 16 != len(sval) {
		return ret, ErrNotUUID
	}

	return [16]byte(sval), nil
}

func AnyArrayToReals(raw any) (any, error) {
	var ret []float32

	rval := AnyVal{raw: raw}
	sval, err := rval.ToSliceAny()
	if nil != err {
		return ret, err
	}

	ret = make([]float32, 0, len(sval))
	for _, aval := range sval {
		dval, err := AnyVal{raw: aval}.ToFloat64()
		if nil != err {
			return ret, err
		}

		ret = append(ret, float32(dval))
	}

	return ret, nil
}

// ConvModesRaw is an array of conv mode settings.
// e.g., []string{"col1=unixtime_us2time", "col2=..."}.
type ConvModesRaw []string

type ColNameToConverter map[string]AnyToAny

func (n ColNameToConverter) GetByColName(cname string) AnyToAny {
	var alt AnyToAny = NopConv
	conv, found := n[cname]
	switch found {
	case true:
		return conv
	default:
		return alt
	}
}

type ColNames []string

type ColIndexToConverter map[int]AnyToAny

func (i ColIndexToConverter) GetByColIx(ix int) AnyToAny {
	var alt AnyToAny = NopConv
	conv, found := i[ix]
	switch found {
	case true:
		return conv
	default:
		return alt
	}
}

func (n ColNameToConverter) ToColIxToConv(names ColNames) ColIndexToConverter {
	var pairs iter.Seq2[int, AnyToAny] = func(
		yield func(int, AnyToAny) bool,
	) {
		for ix, colname := range names {
			var conv AnyToAny = n.GetByColName(colname)
			if !yield(ix, conv) {
				return
			}
		}
	}
	return maps.Collect(pairs)
}

type ConvMap map[string]AnyToAny

func (m ConvModesRaw) ToColnameToConverter(cmap ConvMap) ColNameToConverter {
	var cnameConvnamePairs iter.Seq2[string, string] = func(
		yield func(string, string) bool,
	) {
		for _, conf := range m {
			var pairs []string = strings.SplitN(
				conf,
				"=",
				2,
			)

			if 2 != len(pairs) {
				pairs = []string{pairs[0], ""}
			}

			var cname string = pairs[0]
			var convName string = pairs[1]

			if !yield(cname, convName) {
				return
			}
		}
	}

	var mapd iter.Seq2[string, AnyToAny] = func(
		yield func(string, AnyToAny) bool,
	) {
		for colname, convname := range cnameConvnamePairs {
			var conv AnyToAny = cmap.GetConverterByConverterName(convname)
			if !yield(colname, conv) {
				return
			}
		}
	}

	return maps.Collect(mapd)
}

func (m ConvMap) GetConverterByConverterName(cname string) AnyToAny {
	var alt AnyToAny = NopConv
	conv, found := m[cname]
	switch found {
	case true:
		return conv
	default:
		return alt
	}
}

func UnixtimeUsToTime(us any) (any, error) {
	var ret time.Time

	anyval := AnyVal{raw: us}
	lng, err := anyval.ToInt64()
	if nil != err {
		return ret, err
	}

	ret = time.UnixMicro(lng)

	return ret, nil
}

func NopConv(original any) (any, error) {
	return original, nil
}

var ConvMapDefault ConvMap = map[string]AnyToAny{
	"unixtime_us2time": UnixtimeUsToTime,
	"":                 NopConv,
}
