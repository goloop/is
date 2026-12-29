package is

import (
	"regexp"
	"strings"
)

// rgbColorRegex is the pattern for an RGB color: three components in the
// range 0-255, written as rgb(r, g, b).
var rgbColorRegex = regexp.MustCompile(
	`^(rgb|RGB)\(\s*([01]?[0-9]?[0-9]|2[0-4][0-9]|25[0-5])\s*,` +
		`\s*([01]?[0-9]?[0-9]|2[0-4][0-9]|25[0-5])\s*,` +
		`\s*([01]?[0-9]?[0-9]|2[0-4][0-9]|25[0-5])\s*\)$`,
)

// isBase64Byte reports whether c belongs to the standard Base64 alphabet.
func isBase64Byte(c byte) bool { return isAlnumByte(c) || c == '+' || c == '/' }

// isBase64URLByte reports whether c belongs to the URL-safe Base64 alphabet.
func isBase64URLByte(c byte) bool { return isAlnumByte(c) || c == '-' || c == '_' }

// Base64 validates whether a given string 'v' is a valid Base64
// encoded string.
//
// Base64 is a binary-to-text encoding scheme that is commonly used
// to encode binary data, notably when that data needs to be stored and
// transferred over media designed to handle text. This encoding helps to
// ensure that the data remains intact without modification during transport.
//
// This function uses a regular expression to verify that the input string
// conforms to the format of a Base64 encoded string. It checks if the string
// can be evenly divided by 4, and only contains valid Base64 characters
// (A-Z, a-z, 0-9, +, /, and = for padding). The padding at the end of
// Base64 string, which is one or two '=' characters, is also checked for.
//
// If the input string matches this format, the function returns true,
// indicating that the string is a valid Base64 encoded string.
// Otherwise, it returns false.
//
// Example usage:
//
//	is.Base64("SGVsbG8sIHdvcmxkIQ==") // Returns: true
//	is.Base64("SGVsbG8sIHdvcmxkIQ")   // Returns: false
//
// Note: This function does not validate the content of the encoded data,
// just the format of Base64 strings.
func Base64(v string) bool {
	// Whole groups of four, the last of which may end in one or two '='.
	n := len(v)
	if n == 0 || n%4 != 0 {
		return false
	}
	if v[n-1] == '=' {
		n--
		if v[n-1] == '=' {
			n--
		}
	}
	for i := 0; i < n; i++ {
		if !isBase64Byte(v[i]) {
			return false
		}
	}

	return true
}

// Base64URL validates whether a given string 'v' is a valid URL-safe Base64
// encoded string.
//
// URL-safe Base64 encoding is similar to standard Base64 encoding, but it uses
// different characters to represent the encoded data, making it safe to use in
// URLs and filenames. The characters '+' and '/' in standard Base64 encoding
// are replaced with '-' and '_' respectively in URL-safe Base64 encoding.
// The padding character '=' is also used in URL-safe Base64 encoding.
//
// This function uses a regular expression to verify that the input string
// conforms to the format of a URL-safe Base64 encoded string. It checks if
// the string can be evenly divided by 4, and only contains valid URL-safe
// Base64 characters (A-Z, a-z, 0-9, -, and _ for padding). The padding at
// the end of URL-safe Base64 string, which is one or two '=' characters,
// is also checked for.
//
// If the input string matches this format, the function returns true,
// indicating that the string is a valid URL-safe Base64 encoded string.
// Otherwise, it returns false.
//
// Example usage:
//
//	is.Base64URL("SGVsbG8sIHdvcmxkIQ")    // Returns: true
//	is.Base64URL("SGVsbG8sIHdvcmxkIQ==")  // Returns: true
//	is.Base64URL("SGVsbG8sIHdvcmxkIQ===") // Returns: false
//
// Note: This function does not validate the content of the encoded data,
// just the format of URL-safe Base64 strings.
func Base64URL(v string) bool {
	// Padding is optional, but when present it has to be the right amount:
	// "==" after two characters of the last group, "=" after three.
	n, pad := len(v), 0
	if n > 0 && v[n-1] == '=' {
		n, pad = n-1, 1
		if n > 0 && v[n-1] == '=' {
			n, pad = n-1, 2
		}
	}
	if n == 0 {
		return false
	}
	for i := 0; i < n; i++ {
		if !isBase64URLByte(v[i]) {
			return false
		}
	}

	switch pad {
	case 1:
		return n%4 == 3
	case 2:
		return n%4 == 2
	default:
		return n%4 != 1
	}
}

// Hex validates whether a given string 'v' is a valid hexadecimal value.
//
// A hexadecimal value is a number that includes digits from 0 to 9 and
// letters from A to F (either lower case or upper case). Hexadecimal values
// are often used in computing to represent numbers in a human-readable format.
//
// This function does not require '0x' or '#' prefix to be present in the
// input string, although it will accept strings with these prefixes.
//
// The function uses a regular expression to verify that the input string
// conforms to the format of a hexadecimal number.
//
// If the input string matches this format, the function returns true,
// indicating that the string is a valid hexadecimal value.
// Otherwise, it returns false.
//
// Example usage:
//
//	is.Hex("deadBEEF") // Returns: true
//	is.Hex("#c0ffee")  // Returns: true
//	is.Hex("nothex")   // Returns: false
//
// Note: This function does not validate semantic correctness,
// just the format of hexadecimal values.
func Hex(v string) bool {
	switch {
	case strings.HasPrefix(v, "0x"):
		v = v[2:]
	case strings.HasPrefix(v, "#"):
		v = v[1:]
	}

	return isHex(v)
}

// Bin validates whether a given string 'v' is a valid binary value.
//
// A binary value is a number that includes only the digits 0 and 1.
// Binary values are the most basic unit of data in computing and digital
// communications.
//
// This function does not require '0b' prefix to be present in the
// input string, although it will accept strings with this prefix.
//
// The function uses a regular expression to verify that the input string
// conforms to the format of a binary number.
//
// If the input string matches this format, the function returns true,
// indicating that the string is a valid binary value.
// Otherwise, it returns false.
//
// Example usage:
//
//	is.Bin("101010") // Returns: true
//	is.Bin("0b1101")  // Returns: true
//	is.Bin("10201")   // Returns: false
//
// Note: This function does not validate semantic correctness,
// just the format of binary values.
func Bin(v string) bool {
	v = strings.TrimPrefix(v, "0b")
	if v == "" {
		return false
	}
	for i := 0; i < len(v); i++ {
		if v[i] != '0' && v[i] != '1' {
			return false
		}
	}

	return true
}

// HexColor validates whether a given string 'v' is a valid hexadecimal
// RGB color value. Hexadecimal RGB color values are defined as '#<color>',
// where <color> is either a  3-digit or a 6-digit hexadecimal number.
// Each digit is in the range 0-9 and A-F (either lower case or upper case).
//
// The function uses a regular expression to verify that the input string
// conforms to this format.
//
// In the case of a 3-digit color, each digit represents a color value for red,
// green, and blue respectively. Each digit is equivalent to repeating it twice
// in a 6-digit color. For example, "#123" in 3-digit color is equivalent to
// "#112233" in 6-digit color.
//
// In the case of a 6-digit color, the first two digits represent red, the next
// two represent green, and the last two represent blue.
//
// If the input string matches this format, the function returns true,
// indicating that the string is a valid hexadecimal RGB color value.
// Otherwise, it returns false.
//
// Example usage:
//
//	is.HexColor("#fff")    // Returns: true
//	is.HexColor("#efef01") // Returns: true
//	is.HexColor("not")     // Returns: false
//
// Note: The function does not validate color semantic correctness,
// just the format of hexadecimal RGB colors.
func HexColor(v string) bool {
	v = strings.TrimPrefix(v, "#")
	return (len(v) == 3 || len(v) == 6) && isHex(v)
}

// RGBColor validates whether a given string 'v' is a valid RGB color value.
// RGB color values are defined as 'rgb(<red>, <green>, <blue>)', where each
// of <red>, <green>, and <blue> is an integer in the range 0-255.
// The function uses a regular expression to verify that the input
// string conforms to this format.
//
// The function does not account for leading or trailing spaces in the input
// string. The values for red, green, and blue must be separated by commas.
// These can be followed by spaces, tabs, or newline characters, all of which
// are considered valid. The entire string must be enclosed within 'rgb()'
// with no spaces between 'rgb' and the opening parenthesis.
//
// If the input string matches this format and all color values are in the
// range 0-255, the function returns true, indicating that the string is a
// valid RGB color value. Otherwise, it returns false.
//
// Example usage:
//
//	is.RGBColor("rgb(255, 255, 255)") // Returns: true
//	is.RGBColor("rgb(255, 255, 256)") // Returns: false
//	is.RGBColor("rgb(255, 255)")      // Returns: false
//
// Note: The function doesn't validate color semantic correctness,
// just the syntax and range of values.
func RGBColor(v string) bool {
	return rgbColorRegex.MatchString(v)
}

// JWT checks if the given string is a valid JSON Web Token (JWT).
// JWTs are used for securely transmitting information between parties
// as a JSON object. They consist of three parts: header, payload,
// and signature, separated by dots.
//
// This function validates the JWT by performing the following checks:
// 1. The input string should consist of three parts separated by dots.
// 2. Each part should be a valid Base64URL encoded string.
//
// If the input string passes these checks, the function returns true,
// indicating that the string is a valid JWT. Otherwise, it returns false.
//
// Example usage:
//
//	is.JWT("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIi" +
//	       "wibWVzc2FnZSI6IkhlbGxvIFdvcmxkIiwiaWF0IjoxNTE2MjM5MDIyfQ.pfdTXv" +
//	       "HNIobiLJJ1MoiNyuzf5ZaUCpMu889Q8AJaWjs") // Returns: true
//	is.JWT("notajwt") // Returns: false
func JWT(v string) bool {
	// Exactly three parts, each a non-empty URL-safe Base64 value.
	i := strings.IndexByte(v, '.')
	if i < 0 {
		return false
	}
	j := strings.IndexByte(v[i+1:], '.')
	if j < 0 {
		return false
	}
	j += i + 1

	return strings.IndexByte(v[j+1:], '.') < 0 &&
		Base64URL(v[:i]) && Base64URL(v[i+1:j]) && Base64URL(v[j+1:])
}

// MD5 checks if the given string is a valid MD5 hash.
// MD5 is a widely used cryptographic hash function that produces
// a 128-bit (16-byte) hash value. It is commonly used to verify
// data integrity and to store passwords.
//
// This function validates the MD5 hash by performing the following checks:
// 1. The input string should consist of exactly 32 characters.
// 2. Each character should be a valid hexadecimal digit (0-9, a-f, A-F).
//
// Unlike Hex, this function rejects the '0x' and '#' prefixes: a real MD5
// digest is exactly 32 hexadecimal nibbles with no decoration.
//
// If the input string passes these checks, the function returns true,
// indicating that the string is a valid MD5 hash. Otherwise, it returns false.
//
// Example usage:
//
//	is.MD5("d41d8cd98f00b204e9800998ecf8427e")   // Returns: true
//	is.MD5("0xd41d8cd98f00b204e9800998ecf842")   // Returns: false
//	is.MD5("notamd5hash")                         // Returns: false
func MD5(v string) bool {
	return isHexLen(v, 32)
}

// SHA1 checks if the given string is a valid SHA-1 hash: exactly 40
// hexadecimal digits (0-9, a-f, A-F) with no '0x'/'#' prefix. It validates
// the format only, not the cryptographic provenance of the value.
//
// Example usage:
//
//	is.SHA1("da39a3ee5e6b4b0d3255bfef95601890afd80709") // Returns: true
//	is.SHA1("da39a3ee")                                  // Returns: false
func SHA1(v string) bool {
	return isHexLen(v, 40)
}

// SHA256 checks if the given string is a valid SHA-256 hash: exactly 64
// hexadecimal digits (0-9, a-f, A-F) with no '0x'/'#' prefix. It validates
// the format only, not the cryptographic provenance of the value.
//
// Example usage:
//
//	is.SHA256("e3b0c44298fc1c149afbf4c8996fb924" +
//		"27ae41e4649b934ca495991b7852b855") // Returns: true
func SHA256(v string) bool {
	return isHexLen(v, 64)
}

// SHA512 checks if the given string is a valid SHA-512 hash: exactly 128
// hexadecimal digits (0-9, a-f, A-F) with no '0x'/'#' prefix. It validates
// the format only, not the cryptographic provenance of the value.
//
// Example usage:
//
//	is.SHA512(strings.Repeat("0", 128)) // Returns: true
func SHA512(v string) bool {
	return isHexLen(v, 128)
}

// UUID checks if the given string is a valid UUID in the canonical
// 8-4-4-4-12 hexadecimal form (36 characters with hyphens), for example
// "550e8400-e29b-41d4-a716-446655440000".
//
// It validates the textual format only and accepts any version/variant; it
// does not require the version or variant nibbles to take particular values,
// and it does not accept braces, URN prefixes, or the unhyphenated form.
//
// Example usage:
//
//	is.UUID("550e8400-e29b-41d4-a716-446655440000") // Returns: true
//	is.UUID("550E8400-E29B-41D4-A716-446655440000") // Returns: true
//	is.UUID("550e8400e29b41d4a716446655440000")     // Returns: false
//	is.UUID("not-a-uuid")                            // Returns: false
func UUID(v string) bool {
	if len(v) != 36 {
		return false
	}
	for i := 0; i < len(v); i++ {
		switch i {
		case 8, 13, 18, 23:
			if v[i] != '-' {
				return false
			}
		default:
			if !isHexByte(v[i]) {
				return false
			}
		}
	}

	return true
}
