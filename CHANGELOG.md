# Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [2.4.3] - 2026-12-31

VariableNameFor checks the reserved words of R (TRUE, NULL, NA, Inf), Perl (BEGIN, __FILE__) and Ruby (BEGIN, END, defined?) in the case these languages use, adds Any, Self and rethrows for Swift, and rejects R names that start with an underscore or with a dot and a digit.

## [2.4.2] - 2026-12-29

Accept MasterCard numbers of the 2221-2720 range and 19-digit Visa numbers.

Fold only ASCII letters in the lenient IBAN mode, so a character that merely
upper-cases to a letter is no longer read as one.

Check hashes, UUID, Base64, JWT, hex, phone, host name, email, nickname, BIC,
ISBN and country code without patterns or allocations; the results are the
same and the checks are several times faster.

## [2.4.1] - 2026-11-26

Reject URLs with a port but no hostname. Accept year zero in RFC 3339 timestamps.

Clarify number and character validation.

## [2.4.0] - 2026-10-24

- Add date/time, network prefix/endpoint, BIC, country/currency/postal,
  ISBN/EAN/GTIN, UUID version and technical-format validators.
- Check the full national BBAN grammar in both IBAN modes using SWIFT
  registry release 101; reject checksum-correct values with invalid structures.
- Add HN and YE registry entries and correct two older invalid test fixtures.
- Document normalization exceptions and precise format-validation limits.

## [2.3.3] - 2026-10-18

Validate IBAN check digits and avoid redundant IP parsing and unbounded JWT splitting.

## [2.3.0]

### Added
- `TokenOctet(b byte) bool` reports whether a byte is an HTTP token character
  (`tchar`), and `IsToken(s string) bool` reports whether a string is a whole
  HTTP token (`1*tchar`), following the token grammar in RFC 9110 section
  5.6.2. These validate values such as HTTP field names and request-method
  names.

## [2.2.0]

Validation correctness: fixed card patterns, a wider email local part and
several smaller rule and documentation fixes.

### Fixed
- Card brand patterns now match real 16-digit numbers: `RuPay` and `Cabal`
  (which required 11-15 and exactly 12 digits) and the `417500` `VisaElectron`
  branch (which required 18); `MIR` is limited to its real BIN range 2200-2204
  and accepts 16-19 digits.
- `BankCard` with no kind now checks the number against the union of *every*
  supported brand (built from the brand table), so schemes such as `MIR`,
  `Maestro` and `Troy` validate without an explicit kind, as documented.
- `Email` accepts common deliverable local parts with `+` (plus-addressing),
  `_`, `%` and `=`, while still rejecting a leading/trailing or doubled
  separator.
- `Domain` accepts a punycode (IDN A-label) TLD such as `xn--p1ai`, matching
  `Hostname`.
- The IBAN length table adds `FK`, `MN`, `NI` and `OM` (added to the SWIFT
  registry in 2023-2024).
- `Title` returns false for a string with no letters and accepts a titlecase
  digraph (category Lt) as a word start.
- The godoc examples for `Alpha`/`Alnum` now correctly show that any Unicode
  letter is accepted.

### Changed
- **Behaviour:** `E164` and `Phone` reject a country code starting with `0`
  (no E.164 number does).
- **Behaviour:** `SelectorName` no longer rejects names that coincide with a
  CSS keyword (e.g. `hover`, `color`); such class/id names are legal. The
  undocumented reserved-word check was removed.
- **Behaviour:** `VariableNameFor` accepts sigilled Ruby names (`@@class`,
  `@def`, `$if`): a sigil disambiguates from a keyword.

## [2.0.0]

This is a major release published under the module path
`github.com/goloop/is/v2`. It fixes a reachable panic and several false
positives, and modernizes the implementation. Go 1.24+ is required.

### Added
- `SHA1`, `SHA256`, `SHA512` - fixed-length hash digest validators.
- `UUID` - canonical 8-4-4-4-12 UUID validator.
- `URL`, `Hostname`, `Domain`, `MAC` - network identifier validators.
- `IBANCountry` - returns the country code of a valid IBAN.
- `CardKind` type and brand constants for `BankCard`.
- Identifier configs for C#, Dart, Bash, Elixir, Erlang, Julia,
  Objective-C, VB.NET, COBOL, Fortran, Prolog, Eiffel, and Assembly, so
  `VariableNameFor` supports them properly.
- Adversarial regression tests, runnable examples, and fuzz targets.

### Fixed
- `VariableNameFor`/`VarFor` no longer panic with a nil-pointer dereference
  for languages that had reserved words but no identifier config (15
  languages, including C#).
- `Numeric` no longer reports letter-based numeral systems (Hebrew, Greek,
  Armenian, …), CJK/Roman numerals, or a lone separator/sign as numeric.
- `Base64` no longer accepts a backslash as a valid character.
- `MD5` no longer accepts a `0x`/`#` prefix.
- `IPv4` rejects leading zeros, and its documentation now matches.
- `IMSI`/`IMEI` accept digits only; a leading `+`/`-` is rejected.
- `BankCard`'s Hipercard pattern is fully anchored.
- String `Latitude`/`Longitude` reject scientific notation, hexadecimal
  floats, and digit separators.

### Changed (breaking)
- Module path is now `github.com/goloop/is/v2`.
- `BankCard(string, ...CardKind)` replaces `BankCard(string, ...*regexp.Regexp)`;
  the per-brand regular expressions are no longer exported.
- `CalculateIBANChecksum` returns `int` (the MOD-97 check value, `-1` on an
  invalid character) instead of `*big.Int`.
- `ErrLanguageNotSupported` is now a sentinel `error` value (was a
  `func(string) error`); test for it with `errors.Is`. The error message
  format changed accordingly.
- `Nickname` no longer trims surrounding whitespace.

### Changed
- `Phone` now ignores hyphens and dots in addition to spaces and parentheses,
  so grouped numbers like `+1-234-567-8900` validate; it also caps the number
  at 15 digits (the E.164 maximum).
- `IPv6` rejects a scoped address carrying a zone identifier
  (e.g. `fe80::1%eth0`).
- `Email` rejects consecutive `.`/`-` separators within a label
  (e.g. `a..b@example.com`).
- `Title`'s word-boundary behavior (any non-letter, including apostrophe and
  hyphen) is now documented explicitly.

### Performance
- IBAN validation uses incremental integer MOD-97 arithmetic instead of
  `math/big`, removing per-call allocations and package-level cache state.
- `IMSI`/`IMEI`/`Latitude`/`Longitude` avoid intermediate string allocations.
- `BankCard` skips the cleanup pass when the input has no spaces or hyphens.
- Strict `VariableName` looks reserved words up in a single precomputed set
  (built once via `sync.OnceValue`) instead of scanning every language.
