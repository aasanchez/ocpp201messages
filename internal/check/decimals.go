package check

import (
	"errors"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	types "github.com/aasanchez/ocpp201types"
)

const (
	// decimalType is the spec name of the decimal primitive datatype.
	decimalType = "decimal"
	// decimalRule is the rule of decimal in Part 2, Generic, section 2.1.4,
	// Table 1.
	decimalRule = "The decimal sent towards the Charging Station SHALL " +
		"NOT have more than six decimal places."
	// decimalSection is the section of Part 2 that states decimalRule.
	decimalSection = "Generic 2.1.4"
	// maxFractionDigits is the largest number of decimal places that
	// decimalRule allows.
	maxFractionDigits = 6
	// stringMethod is the name of the String method, which every type of
	// ocpp201types has and which returns no field.
	stringMethod = "String"
	// receiverOnly is the number of inputs of a method with no argument:
	// the receiver.
	receiverOnly = 1
	// oneResult is the number of results of an accessor.
	oneResult = 1
	// firstResult is the index of the result of an accessor.
	firstResult = 0
)

// typesPackage is the import path of ocpp201types.
//
//nolint:gochecknoglobals // A constant import path, set once.
var typesPackage = reflect.TypeFor[types.Decimal]().PkgPath()

// Decimals checks every decimal of a message that is sent towards the
// Charging Station. Table 1 of Part 2, Generic, section 2.1.4 says: "The
// decimal sent towards the Charging Station SHALL NOT have more than six
// decimal places." fields is the Fields struct of the message. Decimals
// looks at each field, and at each field of each class, list item and
// pointer, through the accessors of the classes. It returns one
// [*types.ValidationError] for each decimal with more than six decimal
// places. The error wraps [types.ErrInvalidValue], and its Field is the
// path of the decimal in the message, such as
// "chargingProfile.chargingSchedule[0].chargingSchedulePeriod[0].limit".
func Decimals(fields any) error {
	var errs []error

	walk(emptyText, reflect.ValueOf(fields), &errs)

	return errors.Join(errs...)
}

// walk appends to errs an error for each decimal in value with more than
// six decimal places. path is the path of value in the message.
func walk(path string, value reflect.Value, errs *[]error) {
	decimal, isDecimal := reflect.TypeAssert[types.Decimal](value)
	if isDecimal {
		checkDecimal(path, decimal, errs)

		return
	}

	switch value.Kind() { //nolint:exhaustive // Other kinds hold no decimal.
	case reflect.Pointer:
		walkPointer(path, value, errs)
	case reflect.Slice:
		for index := range value.Len() {
			walk(Index(path, index), value.Index(index), errs)
		}
	case reflect.Struct:
		walkStruct(path, value, errs)
	default:
	}
}

// walkPointer walks the value that a pointer points to, if any.
func walkPointer(path string, value reflect.Value, errs *[]error) {
	if !value.IsNil() {
		walk(path, value.Elem(), errs)
	}
}

// walkStruct walks the exported fields of a Fields struct, or the accessors
// of a class of ocpp201types.
func walkStruct(path string, value reflect.Value, errs *[]error) {
	if value.Type().PkgPath() == typesPackage {
		walkAccessors(path, value, errs)

		return
	}

	for index := range value.NumField() {
		field := value.Type().Field(index)
		if field.IsExported() {
			walk(join(path, field.Name), value.Field(index), errs)
		}
	}
}

// walkAccessors walks the result of each accessor of a class of
// ocpp201types: each method with no argument and one result, other than
// String.
func walkAccessors(path string, value reflect.Value, errs *[]error) {
	for index := range value.NumMethod() {
		method := value.Type().Method(index)
		if isAccessor(method) {
			result := value.Method(index).Call(nil)
			walk(join(path, method.Name), result[firstResult], errs)
		}
	}
}

// isAccessor reports whether method returns a field of its class: it takes
// no argument other than the receiver, returns one result and is not
// String.
func isAccessor(method reflect.Method) bool {
	return method.Name != stringMethod &&
		method.Type.NumIn() == receiverOnly &&
		method.Type.NumOut() == oneResult
}

// checkDecimal appends an error to errs when value has more than six
// decimal places.
func checkDecimal(path string, value types.Decimal, errs *[]error) {
	if value.FractionDigits() <= maxFractionDigits {
		return
	}

	*errs = append(*errs, Invalid(
		path,
		decimalType,
		value.String(),
		decimalRule,
		decimalSection,
	))
}

// join returns the path of the field named goName inside path. The spec
// name of a field is its Go name with a lower-case first letter.
func join(path, goName string) string {
	first, size := utf8.DecodeRuneInString(goName)
	field := string(unicode.ToLower(first)) + goName[size:]

	if path == emptyText {
		return field
	}

	return strings.Join([]string{path, field}, ".")
}
