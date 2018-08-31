package filestats

import (
	"reflect"
	"unicode"
	"unicode/utf8"
	"unsafe"
)

var asciiSpace = [256]uint8{'\t': 1, '\n': 1, '\v': 1, '\f': 1, '\r': 1, ' ': 1}

// fields splits the string s around each instance of one or more consecutive white space
// characters, as defined by unicode.IsSpace.  The passed in slice is used for storage if it
// has enough capacity, otherwise a new slice is allocated. Also returned is the total
// number of runes found in s
func fields(s []byte, fields [][]byte) ([][]byte, int) {
	// First count the fields.
	// This is an exact count if s is ASCII, otherwise it is an approximation.
	n := 0
	wasSpace := 1
	// setBits is used to track which bits are set in the bytes of s.
	setBits := uint8(0)
	for i := 0; i < len(s); i++ {
		r := s[i]
		setBits |= r
		isSpace := int(asciiSpace[r])
		n += wasSpace & ^isSpace
		wasSpace = isSpace
	}

	if setBits < utf8.RuneSelf { // ASCII fast path
		if cap(fields) < n {
			fields = make([][]byte, n)
		} else {
			fields = fields[:n]
		}
		na := 0
		fieldStart := 0
		i := 0
		// Skip spaces in the front of the input.
		for i < len(s) && asciiSpace[s[i]] != 0 {
			i++
		}
		fieldStart = i
		for i < len(s) {
			if asciiSpace[s[i]] == 0 {
				i++
				continue
			}
			fields[na] = s[fieldStart:i:i]
			na++
			i++
			// Skip spaces in between fields.
			for i < len(s) && asciiSpace[s[i]] != 0 {
				i++
			}
			fieldStart = i
		}
		if fieldStart < len(s) { // Last field might end at EOF.
			fields[na] = s[fieldStart:len(s):len(s)]
		}
		return fields, len(s)
	}

	// Some runes in the input string are not ASCII.
	return fieldsFunc(s, unicode.IsSpace, fields)
}

// fieldsFunc splits the string s around each instance of one or more consecutive runes
// which satisfy the predicate f.  The passed in slice is used for storage if it
// has enough capacity, otherwise a new slice is allocated. Also returned is
// the total number of runes found in s
func fieldsFunc(s []byte, f func(rune) bool, fields [][]byte) ([][]byte, int) {
	// A span is used to record a slice of s of the form s[start:end].
	// The start index is inclusive and the end index is exclusive.
	type span struct {
		start int
		end   int
	}
	spans := make([]span, 0, 32)

	// Count the runes
	nR := 0

	// Find the field start and end indices.
	wasField := false
	fromIndex := 0
	for i := 0; i < len(s); nR++ {
		size := 1
		r := rune(s[i])
		if r >= utf8.RuneSelf {
			r, size = utf8.DecodeRune(s[i:])
		}
		if f(r) {
			if wasField {
				spans = append(spans, span{start: fromIndex, end: i})
				wasField = false
			}
		} else {
			if !wasField {
				fromIndex = i
				wasField = true
			}
		}
		i += size
	}

	// Last field might end at EOF.
	if wasField {
		spans = append(spans, span{fromIndex, len(s)})
	}

	// Create strings from recorded field indices.
	n := len(spans)
	if cap(fields) < n {
		fields = make([][]byte, n)
	} else {
		fields = fields[:n]
	}
	for i, span := range spans {
		fields[i] = s[span.start:span.end:span.end]
	}

	return fields, nR
}

func byteSlice2String(bytes []byte) (s string) {
	if len(bytes) == 0 {
		return ""
	}

	str := (*reflect.StringHeader)(unsafe.Pointer(&s))
	str.Data = uintptr(unsafe.Pointer(&bytes[0]))
	str.Len = len(bytes)

	return s
}
