package is

// The checks in this file work on bytes. The formats they serve are ASCII by
// definition, so a byte outside the expected set, a non-ASCII one included,
// ends the check at once and no decoding is needed.

// isDigitByte reports whether c is an ASCII decimal digit.
func isDigitByte(c byte) bool { return c-'0' < 10 }

// isUpperByte reports whether c is an ASCII uppercase letter.
func isUpperByte(c byte) bool { return c-'A' < 26 }

// isAlnumByte reports whether c is an ASCII letter or digit.
func isAlnumByte(c byte) bool { return c-'0' < 10 || (c|0x20)-'a' < 26 }

// isHexByte reports whether c is a hexadecimal digit in either case.
func isHexByte(c byte) bool { return c-'0' < 10 || (c|0x20)-'a' < 6 }

// isHex reports whether s is non-empty and holds hexadecimal digits only.
func isHex(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isHexByte(s[i]) {
			return false
		}
	}
	return true
}

// isHexLen reports whether s is exactly n hexadecimal digits.
func isHexLen(s string, n int) bool { return len(s) == n && isHex(s) }
