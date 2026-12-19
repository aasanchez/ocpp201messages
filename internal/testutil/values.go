package testutil

import types "github.com/aasanchez/ocpp201types"

const (
	// validInteger is the value of each integer field of a class.
	validInteger = 1
	// sampleText is the value of each string field.
	sampleText = "s"
	// sampleIdentifier is the value of each identifierString field.
	sampleIdentifier = "id1"
	// sampleDecimal is the value of each decimal field.
	sampleDecimal = "1"
	// longDecimal has seven decimal places, one more than a message sent
	// towards the Charging Station allows (Part 2, Generic, section 2.1.4).
	longDecimal = "1.1234567"
	// sampleDateTime is the value of each dateTime field.
	sampleDateTime = "2026-01-02T03:04:05Z"
)

// must returns value, or panics with err. A test value is valid by design,
// so an error means a broken test, not a broken message.
func must[T any](value T, err error) T { //nolint:ireturn // T is concrete.
	if err != nil {
		panic(err)
	}

	return value
}

// Integer returns the Integer for value.
func Integer(value int) types.Integer {
	return must(types.NewInteger(value))
}

// Decimal returns a valid Decimal.
func Decimal() types.Decimal {
	return must(types.NewDecimal(sampleDecimal))
}

// LongDecimal returns a Decimal with seven decimal places, one more than a
// message sent towards the Charging Station allows.
func LongDecimal() types.Decimal {
	return must(types.NewDecimal(longDecimal))
}

// DateTime returns a valid DateTime.
func DateTime() types.DateTime {
	return must(types.NewDateTime(sampleDateTime))
}

// String8 returns a valid String8.
func String8() types.String8 {
	return must(types.NewString8(sampleText))
}

// String16 returns a valid String16.
func String16() types.String16 {
	return must(types.NewString16(sampleText))
}

// String20 returns a valid String20.
func String20() types.String20 {
	return must(types.NewString20(sampleText))
}

// String25 returns a valid String25.
func String25() types.String25 {
	return must(types.NewString25(sampleText))
}

// String32 returns a valid String32.
func String32() types.String32 {
	return must(types.NewString32(sampleText))
}

// String50 returns a valid String50.
func String50() types.String50 {
	return must(types.NewString50(sampleText))
}

// String64 returns a valid String64.
func String64() types.String64 {
	return must(types.NewString64(sampleText))
}

// String128 returns a valid String128.
func String128() types.String128 {
	return must(types.NewString128(sampleText))
}

// String255 returns a valid String255.
func String255() types.String255 {
	return must(types.NewString255(sampleText))
}

// String500 returns a valid String500.
func String500() types.String500 {
	return must(types.NewString500(sampleText))
}

// String512 returns a valid String512.
func String512() types.String512 {
	return must(types.NewString512(sampleText))
}

// String800 returns a valid String800.
func String800() types.String800 {
	return must(types.NewString800(sampleText))
}

// String1000 returns a valid String1000.
func String1000() types.String1000 {
	return must(types.NewString1000(sampleText))
}

// String2500 returns a valid String2500.
func String2500() types.String2500 {
	return must(types.NewString2500(sampleText))
}

// String5500 returns a valid String5500.
func String5500() types.String5500 {
	return must(types.NewString5500(sampleText))
}

// String5600 returns a valid String5600.
func String5600() types.String5600 {
	return must(types.NewString5600(sampleText))
}

// String10000 returns a valid String10000.
func String10000() types.String10000 {
	return must(types.NewString10000(sampleText))
}

// Identifier6 returns a valid IdentifierString6.
func Identifier6() types.IdentifierString6 {
	return must(types.NewIdentifierString6(sampleIdentifier))
}

// Identifier20 returns a valid IdentifierString20.
func Identifier20() types.IdentifierString20 {
	return must(types.NewIdentifierString20(sampleIdentifier))
}

// Identifier32 returns a valid IdentifierString32.
func Identifier32() types.IdentifierString32 {
	return must(types.NewIdentifierString32(sampleIdentifier))
}

// Identifier36 returns a valid IdentifierString36.
func Identifier36() types.IdentifierString36 {
	return must(types.NewIdentifierString36(sampleIdentifier))
}

// Identifier40 returns a valid IdentifierString40.
func Identifier40() types.IdentifierString40 {
	return must(types.NewIdentifierString40(sampleIdentifier))
}

// Identifier50 returns a valid IdentifierString50.
func Identifier50() types.IdentifierString50 {
	return must(types.NewIdentifierString50(sampleIdentifier))
}

// Identifier128 returns a valid IdentifierString128.
func Identifier128() types.IdentifierString128 {
	return must(types.NewIdentifierString128(sampleIdentifier))
}
