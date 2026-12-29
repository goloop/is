package is

import (
	"encoding/hex"
	"math/rand"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/goloop/g/v2"
)

// The checks below are written as loops over bytes. Each is held here against
// the pattern it stands for, so the two cannot drift apart unnoticed.
var (
	refBase64 = regexp.MustCompile(
		`^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|` +
			`[A-Za-z0-9+/]{3}=|[A-Za-z0-9+/]{4})$`)
	refBase64URL = regexp.MustCompile(
		`^([A-Za-z0-9_-]{4})*([A-Za-z0-9_-]{2}(==)?|[A-Za-z0-9_-]{3}=?)?$`)
	refHex      = regexp.MustCompile(`^(#|0x)?[0-9a-fA-F]+$`)
	refBin      = regexp.MustCompile(`^(0b)?[01]+$`)
	refHexColor = regexp.MustCompile(`^#?([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
	refMD5      = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)
	refSHA1     = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	refSHA256   = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	refSHA512   = regexp.MustCompile(`^[0-9a-fA-F]{128}$`)
	refUUID     = regexp.MustCompile(
		`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-` +
			`[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	refE164     = regexp.MustCompile(`^\+[1-9]\d{0,14}$`)
	refHostname = regexp.MustCompile(
		`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)*` +
			`[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
	refLocal         = regexp.MustCompile(`^[\p{L}\p{N}_%+=]+(?:[.-][\p{L}\p{N}_%+=]+)*$`)
	refDomain        = regexp.MustCompile(`^[\p{L}\p{N}]+(?:[.-][\p{L}\p{N}]+)*\.[\p{L}\p{N}]{2,}$`)
	refNickname      = regexp.MustCompile(`^[\p{L}\p{N}_]{1,15}$`)
	refNicknameASCII = regexp.MustCompile(`^[A-Za-z0-9_]{1,15}$`)
	refBIC           = regexp.MustCompile(`^[A-Z0-9]{4}[A-Z]{2}[A-Z0-9]{2}([A-Z0-9]{3})?$`)
)

func refJWT(v string) bool {
	parts := strings.SplitN(v, ".", 4)
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" || !refBase64URL.MatchString(part) {
			return false
		}
	}
	return true
}

func refEmail(email string) bool {
	if len(email) > 254 || len(email) < 6 {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at < 0 || strings.IndexByte(email[at+1:], '@') >= 0 {
		return false
	}
	local, domain := email[:at], email[at+1:]
	if len(local) > 64 || len(local) < 1 {
		return false
	}
	return refLocal.MatchString(local) && refDomain.MatchString(domain)
}

func refNick(v string, strict bool) bool {
	if n := utf8.RuneCountInString(v); n < 1 || n > 15 {
		return false
	}
	if strict {
		return refNicknameASCII.MatchString(v)
	}
	return refNickname.MatchString(v)
}

func refISBN(s string) bool {
	var b strings.Builder
	separator := true
	for i := range s {
		if s[i] == ' ' || s[i] == '-' {
			if separator {
				return false
			}
			separator = true
			continue
		}
		b.WriteByte(s[i])
		separator = false
	}
	if separator {
		return false
	}
	s = b.String()
	if len(s) == 13 {
		return (strings.HasPrefix(s, "978") || (strings.HasPrefix(s, "979") && s[3] != '0')) && GTIN(s)
	}
	if len(s) != 10 {
		return false
	}
	sum := 0
	for i := range s {
		d := int(s[i] - '0')
		if i == 9 && s[i] == 'X' {
			d = 10
		} else if s[i] < '0' || s[i] > '9' {
			return false
		}
		sum += d * (10 - i)
	}
	return sum%11 == 0
}

// refIBAN is the check done on whole strings. It folds case with the Unicode
// tables, which the real one deliberately does not, so it is only consulted
// for ASCII input.
func refIBAN(iban string, strict bool) (string, bool) {
	if !strict {
		iban = strings.ToUpper(strings.ReplaceAll(iban, " ", ""))
	} else {
		for _, ch := range iban {
			if (ch < '0' || ch > '9') && (ch < 'A' || ch > 'Z') {
				return "", false
			}
		}
	}
	if len(iban) < 4 || iban[2] < '0' || iban[2] > '9' || iban[3] < '0' || iban[3] > '9' {
		return "", false
	}
	if !validBBAN(iban, 4, ibanStructures[iban[0:2]]) {
		return "", false
	}
	if iban[2:4] < "02" || iban[2:4] > "98" || CalculateIBANChecksum(iban[4:]+iban[0:4]) != 1 {
		return "", false
	}
	return iban[0:2], true
}

func isASCIIText(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// checkEquivalence compares every rewritten check with its reference on one
// input and reports the first that disagrees.
func checkEquivalence(t *testing.T, s string) {
	t.Helper()

	sha384 := func(s string) bool {
		_, err := hex.DecodeString(s)
		return len(s) == 96 && err == nil
	}
	for _, c := range []struct {
		name      string
		got, want bool
	}{
		{"Base64", Base64(s), s != "" && refBase64.MatchString(s)},
		{"Base64URL", Base64URL(s), s != "" && refBase64URL.MatchString(s)},
		{"Hex", Hex(s), refHex.MatchString(s)},
		{"Bin", Bin(s), refBin.MatchString(s)},
		{"HexColor", HexColor(s), refHexColor.MatchString(s)},
		{"MD5", MD5(s), refMD5.MatchString(s)},
		{"SHA1", SHA1(s), refSHA1.MatchString(s)},
		{"SHA256", SHA256(s), refSHA256.MatchString(s)},
		{"SHA384", SHA384(s), sha384(s)},
		{"SHA512", SHA512(s), refSHA512.MatchString(s)},
		{"UUID", UUID(s), refUUID.MatchString(s)},
		{"JWT", JWT(s), refJWT(s)},
		{"E164", E164(s), refE164.MatchString(s)},
		{"Phone", Phone(s), refE164.MatchString(g.Weed(s, " ()-."))},
		{"Hostname", Hostname(s), len(s) > 0 && len(s) <= 253 && refHostname.MatchString(s)},
		{"Email", Email(s), refEmail(s)},
		{"Nickname", Nickname(s), refNick(s, false)},
		{"Nickname strict", Nickname(s, true), refNick(s, true)},
		{"BIC", BIC(s), refBIC.MatchString(s) && (CountryCode(s[4:6]) || s[4:6] == "XK")},
		{"ISBN", ISBN(s), refISBN(s)},
		{"CountryCode", CountryCode(s), len(s) == 2 && strings.Contains(countryCodes, " "+s+" ")},
	} {
		if c.got != c.want {
			t.Fatalf("%s(%q) = %v, the pattern says %v", c.name, s, c.got, c.want)
		}
	}

	for _, strict := range []bool{false, true} {
		country, ok := IBANCountry(s, strict)
		if got := IBAN(s, strict); got != ok {
			t.Fatalf("IBAN(%q, %v) = %v, IBANCountry says %v", s, strict, got, ok)
		}
		if !isASCIIText(s) {
			if ok {
				t.Fatalf("IBAN(%q, %v) accepts text that is not ASCII", s, strict)
			}
			continue
		}
		if wantCountry, want := refIBAN(s, strict); ok != want || country != wantCountry {
			t.Fatalf("IBANCountry(%q, %v) = %q, %v, want %q, %v",
				s, strict, country, ok, wantCountry, want)
		}
	}
}

var equivalenceSeeds = []string{
	"", "=", "==", "a", "ab", "abc", "abcd", "ab==", "abc=", "a===", "ab=", "abcde", "abcdef==",
	"aGVsbG8gd29ybGQ=", "aGVsbG8_d29ybGQ", "a.b.c", "a..c", "a.b.c.d", "a.b.", ".b.c", "ab==.ab.ab",
	"0x", "0x1f", "#", "#abc", "#abcdef", "0b", "0b101", "abcdeg", "0X1F",
	"d41d8cd98f00b204e9800998ecf8427e", "da39a3ee5e6b4b0d3255bfef95601890afd80709",
	"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	"f47ac10b-58cc-4372-a567-0e02b2c3d479", "f47ac10b058cc-4372-a567-0e02b2c3d479",
	"+1", "+0", "+", "+123456789012345", "+1234567890123456", "+1 (555) 123-4567", "(+1)", "+ 0 1", "1+2", "+1+2",
	"+٣٨٠", "+1.555", "-.() ",
	"example.com", "a", "-a", "a-", "a.-b", "a-.b", "a..b", ".a", "a.", "A-b.C-d", "a_b.com",
	strings.Repeat("a", 63) + ".com", strings.Repeat("a", 64) + ".com", strings.Repeat("a.", 126) + "a", strings.Repeat("a.", 127) + "a",
	"user@example.com", "user+tag@mail.example.com", "a@b.co", "a@b.c", "a.@b.co", ".a@b.co", "a..b@c.de", "a@b-c.de",
	"a@b.c-d", "a@b..de", "a@-b.de", "üser@exämple.рф", "a@b.١٢", "a@b@c.de", "a_%+=@b.co", "a@b_c.de", "a@.co", "a@b.co.",
	"User_123", "user name", "ユーザー", "0123456789abcdef", "0123456789abcde", "_", "\xff", "a\xffb",
	"DEUTDEFF", "DEUTDEFF500", "DEUT1EFF", "deutdeff", "DEUTXKFF", "DEUTZZFF", "1234DE56", "DEUTDEFF50",
	"0-306-40615-2", "0306406152", "030640615X", "030640615x", "978-3-16-148410-0", "9783161484100", "979-0-2600-0043-8",
	"979-10-90636-07-1", "--", "0--306", " 0306406152", "0306406152 ", "97831614841000", "X306406152",
	"GB33BUKB20201555555555", "gb33 bukb 2020 1555 5555 55", "GB00BUKB20201555555555", "GB99BUKB20201555555555",
	"E\u017f7921000813610123456789", "ES7921000813610123456789", "TR32001000999990123456789\u0131", "ZZ33BUKB20201555555555",
	"GB33BUKB2020155555555", "GB33BUKB202015555555555", "GB33 BUKB\t2020", "NO8330001234567", "no83 3000 1234 567",
	"RU0204452560040702810412345678901", strings.Repeat(" ", 50) + "NO8330001234567", strings.Repeat("N", 60),
}

func TestRewrittenChecksMatchTheirPatterns(t *testing.T) {
	for _, s := range equivalenceSeeds {
		checkEquivalence(t, s)
	}

	// Short strings over small alphabets reach the corners that matter:
	// misplaced separators, padding, prefixes and lengths one off the limit.
	alphabets := []string{
		"ab=", "aZ09+/=_-", "0x#bfg1", "01b", "0123456789abcdefABCDEFg-",
		"+0123456789 ()-.a", "ab-.", "ab.-@_%+=1\u00e9", "aZ_1 \u00e9\xff", "ABDEUTFXK019",
		"0123456789X -", "GBNO0123456789 gbno\u017f", "ABDEGKUX a",
	}
	rng := rand.New(rand.NewSource(1))
	for _, alphabet := range alphabets {
		runes := []rune(alphabet)
		for i := 0; i < 40000; i++ {
			n := rng.Intn(20)
			var b strings.Builder
			for j := 0; j < n; j++ {
				b.WriteRune(runes[rng.Intn(len(runes))])
			}
			checkEquivalence(t, b.String())
		}
	}

	// Valid values with one character changed, dropped or doubled.
	for _, seed := range equivalenceSeeds {
		for i := 0; i < len(seed); i++ {
			for _, c := range []string{"", "=", "-", ".", " ", "0", "g", "Z", "@", "+", seed[i:i+1] + seed[i:i+1]} {
				checkEquivalence(t, seed[:i]+c+seed[i+1:])
			}
		}
	}
}

func FuzzRewrittenChecks(f *testing.F) {
	for _, s := range equivalenceSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		checkEquivalence(t, s)
	})
}
