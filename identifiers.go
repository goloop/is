package is

// GTIN checks the length, digits and GS1 modulo-10 check digit of a GTIN-8,
// GTIN-12, GTIN-13 or GTIN-14. It does not check allocation or ownership.
func GTIN(s string) bool {
	return gtin(s)
}

// gtin is GTIN over text or bytes, so a caller holding digits in a buffer
// does not have to copy them.
func gtin[T string | []byte](s T) bool {
	switch len(s) {
	case 8, 12, 13, 14:
	default:
		return false
	}
	sum, weight := 0, 1
	for i := len(s) - 1; i >= 0; i-- {
		if !isDigitByte(s[i]) {
			return false
		}
		sum += int(s[i]-'0') * weight
		weight = 4 - weight
	}
	return sum%10 == 0
}

// EAN checks EAN-8 or EAN-13 digits and checksum.
func EAN(s string) bool { return (len(s) == 8 || len(s) == 13) && GTIN(s) }

// ISBN checks ISBN-10 or ISBN-13 digits and checksum. Single spaces or hyphens
// between groups are accepted, but group allocation and hyphen placement are
// not checked. ISBN-13 requires 978 or 979, excluding the ISMN prefix 9790.
func ISBN(s string) bool {
	// The digits without their separators. Thirteen is the most there can be.
	var buf [13]byte
	n, separator := 0, true
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '-' {
			if separator {
				return false
			}
			separator = true
			continue
		}
		if n == len(buf) {
			return false
		}
		buf[n] = s[i]
		n++
		separator = false
	}
	if separator {
		return false
	}
	if n == 13 {
		// 978 or 979, except 9790, which is the prefix of sheet music.
		if buf[0] != '9' || buf[1] != '7' || (buf[2] != '8' && (buf[2] != '9' || buf[3] == '0')) {
			return false
		}
		return gtin(buf[:])
	}
	if n != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 10; i++ {
		d := int(buf[i] - '0')
		if i == 9 && buf[i] == 'X' {
			d = 10
		} else if !isDigitByte(buf[i]) {
			return false
		}
		sum += d * (10 - i)
	}
	return sum%11 == 0
}
