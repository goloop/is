package is

import (
	"strings"
	"unicode"
)

// emailRuns walks one side of an address. A side is made of runs of letters
// and digits joined by single '.' or '-' separators, so it never starts or
// ends with a separator and never has two in a row ("a..b", "a--b", "a.-b").
// The local part also takes a practical subset of the RFC 5322 atext
// characters, _ + % and =, which admits plus-addressing ("user+tag") and
// underscores ("user_name").
//
// It reports whether the side is well formed, the separator in front of its
// last run (zero when there is one run only) and the length of that run in
// characters.
func emailRuns(s string, local bool) (ok bool, sep byte, last int) {
	for _, r := range s {
		if r == '.' || r == '-' {
			if last == 0 {
				return false, 0, 0
			}
			sep, last = byte(r), 0
			continue
		}
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) &&
			!(local && (r == '_' || r == '%' || r == '+' || r == '=')) {
			return false, 0, 0
		}
		last++
	}

	return last > 0, sep, last
}

// Email validates an email address and returns a boolean result.
// The function checks for email length, splits the email into local and
// domain parts, validates the length of the local part, and finally uses
// regular expressions to check the format of each part.
//
// Example usage:
//
//	is.Email("test@example.com")  // Output: true
//	is.Email("TEST@EXAMPLE.COM")  // Output: true
//	is.Email(" test@example.com") // Output: false
//	is.Email("test@example.c")    // Output: false
//
// The function performs only a format check, so it does not clean spaces
// at the beginning and end of a line, does not remove tab characters and
// carriage returns to a new line. You can use the g.Weed and g.Trim
// functions for it:
//
//	is.Email(g.Trim(" test@example.com\n"))   // Output: true
//	is.Email(g.Weed("test\t@example.com\n"))  // Output: true
func Email(email string) bool {
	// Check the overall length.
	if len(email) > 254 || len(email) < 6 {
		return false
	}

	// Split the email into local and domain parts on the single '@'.
	// Using IndexByte (instead of strings.Split) keeps this allocation-free.
	at := strings.IndexByte(email, '@')
	if at < 0 || strings.IndexByte(email[at+1:], '@') >= 0 {
		return false // no '@', or more than one
	}
	local, domain := email[:at], email[at+1:]

	// Check the length of the local part.
	if len(local) > 64 || len(local) < 1 {
		return false
	}

	// Check if both parts are valid.
	if ok, _, _ := emailRuns(local, true); !ok {
		return false
	}

	// The domain ends in a dot and a top-level label of two or more
	// characters.
	ok, sep, last := emailRuns(domain, false)
	return ok && sep == '.' && last >= 2
}
