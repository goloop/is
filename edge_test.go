package is

import "testing"

// luhnComplete returns prefix with the check digit that makes it pass.
func luhnComplete(prefix string) string {
	for d := byte('0'); d <= '9'; d++ {
		n := prefix + string(d)
		sum, parity := 0, len(n)%2
		for i := 0; i < len(n); i++ {
			v := int(n[i] - '0')
			if i%2 == parity {
				if v *= 2; v > 9 {
					v -= 9
				}
			}
			sum += v
		}
		if sum%10 == 0 {
			return n
		}
	}
	return ""
}

// The second range of this brand, 2221 to 2720, is as valid as the first.
func TestMasterCardSecondRange(t *testing.T) {
	for _, n := range []string{"2223000048400011", "2223003122003222"} {
		if !BankCard(n) || !BankCard(n, MasterCard) {
			t.Errorf("BankCard(%s) is rejected", n)
		}
	}

	for prefix, want := range map[string]bool{
		"222100000000000": true,
		"222099999999999": false,
		"229999999999999": true,
		"230000000000000": true,
		"269999999999999": true,
		"270000000000000": true,
		"271999999999999": true,
		"272000000000000": true,
		"272099999999999": true,
		"272100000000000": false,
		"280000000000000": false,
		"510000000000000": true,
		"559999999999999": true,
		"500000000000000": false,
		"560000000000000": false,
	} {
		n := luhnComplete(prefix)
		if got := BankCard(n, MasterCard); got != want {
			t.Errorf("BankCard(%s, MasterCard) = %v, want %v", n, got, want)
		}
	}

	// One digit short or long is not this brand.
	for _, prefix := range []string{"22230000484000", "2223000048400011"} {
		if n := luhnComplete(prefix); BankCard(n, MasterCard) {
			t.Errorf("BankCard(%s, MasterCard) accepts %d digits", n, len(n))
		}
	}
}

func TestVisaLengths(t *testing.T) {
	for prefix, want := range map[string]bool{
		"411111111111":        true,  // 13
		"411111111111111":     true,  // 16
		"411111111111111111":  true,  // 19
		"4111111111111":       false, // 14
		"41111111111111":      false, // 15
		"4111111111111111":    false, // 17
		"41111111111111111":   false, // 18
		"4111111111111111111": false, // 20
	} {
		n := luhnComplete(prefix)
		if got := BankCard(n, Visa); got != want {
			t.Errorf("BankCard(%s, Visa) with %d digits = %v, want %v", n, len(n), got, want)
		}
	}
}

// A character that only upper-cases to an ASCII letter is not that letter.
func TestIBANFoldsASCIIOnly(t *testing.T) {
	const valid = "ES7921000813610123456789"
	if !IBAN(valid) || !IBAN("es79 2100 0813 6101 2345 6789") {
		t.Fatal("the plain value is rejected")
	}
	for _, s := range []string{
		"E\u017f7921000813610123456789",   // LATIN SMALL LETTER LONG S
		"e\u017f7921000813610123456789",   // the same, in lower case
		"TR32001000999990123456789\u0131", // LATIN SMALL LETTER DOTLESS I
	} {
		if IBAN(s) {
			t.Errorf("IBAN(%q) is accepted", s)
		}
		if c, ok := IBANCountry(s); ok {
			t.Errorf("IBANCountry(%q) = %q", s, c)
		}
	}
	if c, ok := IBANCountry("es79 2100 0813 6101 2345 6789"); !ok || c != "ES" {
		t.Errorf("IBANCountry = %q, %v", c, ok)
	}
}

func BenchmarkChecks(b *testing.B) {
	var sink bool
	for _, c := range []struct {
		name string
		f    func() bool
	}{
		{"MD5", func() bool { return MD5("d41d8cd98f00b204e9800998ecf8427e") }},
		{"SHA256", func() bool {
			return SHA256("e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
		}},
		{"UUID", func() bool { return UUID("f47ac10b-58cc-4372-a567-0e02b2c3d479") }},
		{"Hex", func() bool { return Hex("0xdeadbeefdeadbeefdeadbeef") }},
		{"Base64", func() bool { return Base64("aGVsbG8gd29ybGQgaGVsbG8gd29ybGQ=") }},
		{"JWT", func() bool {
			return JWT("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9." +
				"eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ." +
				"SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c")
		}},
		{"Email", func() bool { return Email("john.doe+tag@mail.example.com") }},
		{"Hostname", func() bool { return Hostname("api.internal.example.com") }},
		{"Phone", func() bool { return Phone("+38 (044) 123-45-67") }},
		{"IBAN", func() bool { return IBAN("GB33 BUKB 2020 1555 5555 55") }},
		{"ISBN", func() bool { return ISBN("978-3-16-148410-0") }},
		{"Nickname", func() bool { return Nickname("User_123") }},
		{"BIC", func() bool { return BIC("DEUTDEFF500") }},
	} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sink = c.f()
			}
		})
	}
	_ = sink
}
