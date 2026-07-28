package openapisdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

const maxJavaScriptSafeInteger int64 = 9_007_199_254_740_991

var jsonNumberType = reflect.TypeOf(json.Number(""))

func marshalJSONWithLongRule(value any, serializeLongAsString bool) ([]byte, error) {
	normalized, err := normalizeJSONValue(reflect.ValueOf(value), serializeLongAsString)
	if err != nil {
		return nil, err
	}
	return json.Marshal(normalized)
}

func normalizeJSONValue(value reflect.Value, serializeLongAsString bool) (any, error) {
	if !value.IsValid() {
		return nil, nil
	}
	if value.Kind() == reflect.Interface {
		if value.IsNil() {
			return nil, nil
		}
		return normalizeJSONValue(value.Elem(), serializeLongAsString)
	}
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil, nil
		}
		if normalized, ok, err := marshalJSONMarshaler(value); ok {
			return normalized, err
		}
		return normalizeJSONValue(value.Elem(), serializeLongAsString)
	}
	if normalized, ok, err := marshalJSONMarshaler(value); ok {
		return normalized, err
	}

	switch value.Kind() {
	case reflect.Int64:
		longValue := value.Int()
		if serializeLongAsString && (longValue <= -maxJavaScriptSafeInteger || longValue >= maxJavaScriptSafeInteger) {
			return strconv.FormatInt(longValue, 10), nil
		}
		return longValue, nil
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64, reflect.String:
		if value.Type() == jsonNumberType {
			return value.Interface(), nil
		}
		return value.Interface(), nil
	case reflect.Slice:
		if value.Type().Elem().Kind() == reflect.Uint8 {
			return marshalStandardJSONValue(value)
		}
		if value.IsNil() {
			return nil, nil
		}
		result := make([]any, value.Len())
		for index := 0; index < value.Len(); index++ {
			child, err := normalizeJSONValue(value.Index(index), serializeLongAsString)
			if err != nil {
				return nil, err
			}
			result[index] = child
		}
		return result, nil
	case reflect.Array:
		result := make([]any, value.Len())
		for index := 0; index < value.Len(); index++ {
			child, err := normalizeJSONValue(value.Index(index), serializeLongAsString)
			if err != nil {
				return nil, err
			}
			result[index] = child
		}
		return result, nil
	case reflect.Map:
		if value.IsNil() {
			return nil, nil
		}
		if value.Type().Key().Kind() != reflect.String {
			return marshalStandardJSONValue(value)
		}
		result := make(map[string]any, value.Len())
		iterator := value.MapRange()
		for iterator.Next() {
			child, err := normalizeJSONValue(iterator.Value(), serializeLongAsString)
			if err != nil {
				return nil, err
			}
			result[iterator.Key().String()] = child
		}
		return result, nil
	case reflect.Struct:
		return normalizeJSONStruct(value, serializeLongAsString)
	default:
		return marshalStandardJSONValue(value)
	}
}

func marshalJSONMarshaler(value reflect.Value) (any, bool, error) {
	if !value.CanInterface() {
		return nil, false, nil
	}
	marshaler, ok := value.Interface().(json.Marshaler)
	if !ok {
		return nil, false, nil
	}
	raw, err := marshaler.MarshalJSON()
	if err != nil {
		return nil, true, fmt.Errorf("JSON marshaler failed: %w", err)
	}
	normalized, err := decodeJSONAny(raw)
	return normalized, true, err
}

func marshalStandardJSONValue(value reflect.Value) (any, error) {
	if !value.CanInterface() {
		return nil, fmt.Errorf("value of type %s cannot be serialized", value.Type())
	}
	raw, err := json.Marshal(value.Interface())
	if err != nil {
		return nil, err
	}
	return decodeJSONAny(raw)
}

func normalizeJSONStruct(value reflect.Value, serializeLongAsString bool) (map[string]any, error) {
	result := make(map[string]any)
	typeInfo := value.Type()
	for index := 0; index < value.NumField(); index++ {
		fieldInfo := typeInfo.Field(index)
		if fieldInfo.PkgPath != "" && !fieldInfo.Anonymous {
			continue
		}
		name, omitEmpty, skip := jsonFieldOptions(fieldInfo)
		if skip {
			continue
		}
		fieldValue := value.Field(index)
		if fieldInfo.Anonymous && name == "" {
			if fieldInfo.PkgPath != "" {
				continue
			}
			child, err := normalizeJSONValue(fieldValue, serializeLongAsString)
			if err != nil {
				return nil, err
			}
			if childMap, ok := child.(map[string]any); ok {
				for key, nestedValue := range childMap {
					result[key] = nestedValue
				}
				continue
			}
			name = fieldInfo.Name
		}
		if name == "" {
			name = fieldInfo.Name
		}
		if omitEmpty && isJSONEmptyValue(fieldValue) {
			continue
		}
		child, err := normalizeJSONValue(fieldValue, serializeLongAsString)
		if err != nil {
			return nil, err
		}
		result[name] = child
	}
	return result, nil
}

func jsonFieldOptions(field reflect.StructField) (name string, omitEmpty, skip bool) {
	tag, hasTag := field.Tag.Lookup("json")
	if hasTag {
		parts := strings.Split(tag, ",")
		name = parts[0]
		if name == "-" {
			return "", false, true
		}
		for _, option := range parts[1:] {
			if option == "omitempty" {
				omitEmpty = true
			}
		}
	}
	return name, omitEmpty, false
}

func isJSONEmptyValue(value reflect.Value) bool {
	if !value.IsValid() {
		return true
	}
	switch value.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return value.Len() == 0
	case reflect.Bool:
		return !value.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return value.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return value.Float() == 0
	case reflect.Interface, reflect.Pointer:
		return value.IsNil()
	default:
		return false
	}
}

func decodeJSONAny(raw []byte) (any, error) {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func unmarshalJSONWithLongRule(raw []byte, output any) error {
	if output == nil {
		return nil
	}
	value, err := decodeJSONAny(raw)
	if err != nil {
		return err
	}
	targetType := reflect.TypeOf(output)
	if targetType != nil && targetType.Kind() == reflect.Pointer {
		value, err = normalizeDecodedJSONValue(value, targetType.Elem())
		if err != nil {
			return err
		}
	}
	normalized, err := json.Marshal(value)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(normalized))
	decoder.UseNumber()
	return decoder.Decode(output)
}

func normalizeDecodedJSONValue(value any, targetType reflect.Type) (any, error) {
	if value == nil || targetType == nil {
		return value, nil
	}
	for targetType.Kind() == reflect.Pointer {
		targetType = targetType.Elem()
	}
	if targetType.Kind() == reflect.Interface {
		return value, nil
	}

	switch targetType.Kind() {
	case reflect.Int64:
		if text, ok := value.(string); ok {
			parsed, err := strconv.ParseInt(text, 10, 64)
			if err == nil {
				return json.Number(strconv.FormatInt(parsed, 10)), nil
			}
		}
		return value, nil
	case reflect.Struct:
		object, ok := value.(map[string]any)
		if !ok {
			return value, nil
		}
		fieldTypes := jsonStructFieldTypes(targetType)
		for name, child := range object {
			fieldType, exists := fieldTypes[name]
			if !exists {
				continue
			}
			normalized, err := normalizeDecodedJSONValue(child, fieldType)
			if err != nil {
				return nil, err
			}
			object[name] = normalized
		}
	case reflect.Slice, reflect.Array:
		items, ok := value.([]any)
		if !ok {
			return value, nil
		}
		for index, child := range items {
			if targetType.Kind() == reflect.Array && index >= targetType.Len() {
				break
			}
			normalized, err := normalizeDecodedJSONValue(child, targetType.Elem())
			if err != nil {
				return nil, err
			}
			items[index] = normalized
		}
	case reflect.Map:
		object, ok := value.(map[string]any)
		if !ok || targetType.Key().Kind() != reflect.String {
			return value, nil
		}
		for name, child := range object {
			normalized, err := normalizeDecodedJSONValue(child, targetType.Elem())
			if err != nil {
				return nil, err
			}
			object[name] = normalized
		}
	}
	return value, nil
}

func jsonStructFieldTypes(typeInfo reflect.Type) map[string]reflect.Type {
	result := make(map[string]reflect.Type)
	collectJSONStructFieldTypes(typeInfo, result)
	return result
}

func collectJSONStructFieldTypes(typeInfo reflect.Type, result map[string]reflect.Type) {
	for index := 0; index < typeInfo.NumField(); index++ {
		fieldInfo := typeInfo.Field(index)
		if fieldInfo.PkgPath != "" && !fieldInfo.Anonymous {
			continue
		}
		name, _, skip := jsonFieldOptions(fieldInfo)
		if skip {
			continue
		}
		if fieldInfo.Anonymous && name == "" {
			nestedType := fieldInfo.Type
			if nestedType.Kind() == reflect.Pointer {
				nestedType = nestedType.Elem()
			}
			if nestedType.Kind() == reflect.Struct {
				collectJSONStructFieldTypes(nestedType, result)
				continue
			}
		}
		if name == "" {
			name = fieldInfo.Name
		}
		result[name] = fieldInfo.Type
	}
}
