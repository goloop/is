package is

import "unicode"

// maxNicknameLen is the longest nickname, in characters.
const maxNicknameLen = 15

// Nickname checks if the provided string is a valid nickname.
//
// In non-strict mode (default), it allows Unicode letters, numbers,
// and underscores, and the length must be within 1 to 15 characters.
// This is useful when validating user input for account creation or
// profile updates in international contexts.
//
// In strict mode, activated by passing `true` as the optional parameter,
// it only allows ASCII letters, numbers, and underscores, within the same
// length constraints.
//
// Consistent with the package's no-cleaning principle, the input is validated
// as-is: surrounding whitespace is NOT trimmed, so " user" is invalid. Trim
// the input beforehand (e.g. with the companion 'g' package) if needed.
//
// Example usage:
//
//	nickname := "User123"
//
//	if is.Nickname(nickname) {
//	    fmt.Println("Nickname is valid (non-strict mode)!")
//	} else {
//	    fmt.Println("Invalid nickname!")
//	}
//
//	if is.Nickname(nickname, true) {
//	    fmt.Println("Nickname is valid (strict mode)!")
//	} else {
//	    fmt.Println("Invalid nickname in strict mode!")
//	}
func Nickname(nickname string, strict ...bool) bool {
	isStrict := len(strict) > 0 && strict[0]

	// The input is validated as-is, without trimming, per the package's
	// no-cleaning principle. The length is counted in characters.
	length := 0
	for _, r := range nickname {
		switch {
		case r == '_':
		case isStrict:
			if r >= 0x80 || !isAlnumByte(byte(r)) {
				return false
			}
		case !unicode.IsLetter(r) && !unicode.IsNumber(r):
			return false
		}
		if length++; length > maxNicknameLen {
			return false
		}
	}

	return length > 0
}
