# Go Rune vs Byte Validation

A sample project demonstrating the critical difference between byte-based and rune-based validation in Go, particularly when validating string lengths in multilingual applications.

## Purpose

This project illustrates a common pitfall in Go validation: **byte-based length validation fails for multibyte characters** (Korean, Japanese, Chinese, emojis, etc.). If you want to validate the actual character count of a string, you must use rune-based validation.

## Problem Statement

When using standard Go validators like `validate:"min=2"`, the validation checks **byte length**, not character count. This causes issues with non-ASCII characters:

- `"A"` (1 byte, 1 character) → ❌ Fails `min=2`
- `"가"` (3 bytes, 1 character) → ✅ Passes `min=2` (Incorrect!)
- `"AB"` (2 bytes, 2 characters) → ✅ Passes `min=2`
- `"안녕"` (6 bytes, 2 characters) → ✅ Passes `min=2`

## Project Structure
```
go_rune/
├── go.mod
├── main.go
├── byte/
│   └── byte.go          # Byte-based validation (standard)
└── rune/
    └── rune.go          # Rune-based validation (custom)
```

## Installation
```bash
# Clone the repository
git clone
cd go_rune

# Install dependencies
go mod tidy
```

## Usage
```bash
go run main.go
```

## Test Cases

The project validates strings with `min=2` requirement across multiple languages:

| Test Case | Input | Byte Length | Character Count | Expected Behavior |
|-----------|-------|-------------|-----------------|-------------------|
| 1 string in Eng | `"A"` | 1 | 1 | Should fail (1 char < 2) |
| 2 string in Eng | `"AB"` | 2 | 2 | Should pass (2 chars) |
| 1 string in Kor | `"가"` | 3 | 1 | Should fail (1 char < 2) |
| 2 string in Kor | `"안녕"` | 6 | 2 | Should pass (2 chars) |
| 1 string in Jap | `"ぁ"` | 3 | 1 | Should fail (1 char < 2) |
| 2 string in Jap | `"ぁホ"` | 6 | 2 | Should pass (2 chars) |
| 1 string in Chn | `"外"` | 3 | 1 | Should fail (1 char < 2) |
| 2 string in Chn | `"外表"` | 6 | 2 | Should pass (2 chars) |

## Key Concepts

### What is a Rune?

In Go, a `rune` is an alias for `int32` and represents a Unicode code point. It's the proper way to handle individual characters in a string, especially for multibyte characters.
```go
str := "안녕"
len(str)                      // 6 (bytes)
utf8.RuneCountInString(str)   // 2 (actual characters)
```

### Byte-Based Validation (Standard)
```go
type User struct {
    Name string `validate:"required,min=2,max=50"`
}
```

**Problem**: `min=2` checks if byte length ≥ 2, not character count.

### Rune-Based Validation (Custom)
```go
type User struct {
    Name string `validate:"required,rune_min=2,rune_max=50"`
}

// Custom validator
func runeMinValidator(fl validator.FieldLevel) bool {
    str := fl.Field().String()
    param := fl.Param()

    var minVal int
    fmt.Sscanf(param, "%d", &minVal)

    return utf8.RuneCountInString(str) >= minVal
}
```

**Solution**: `rune_min=2` checks if character count ≥ 2.

## Expected Output

### Byte-Based Validation Results
```
Test: 1 string in Eng
Input: "A"
Length of byte: 1
Length of string: 1
Result: ❌ FAILED (Correct - 1 char < min 2)

Test: 2 string in Eng
Input: "AB"
Length of byte: 2
Length of string: 2
Result: ✅ PASSED (Correct - 2 chars = min 2)

Test: 1 string in Kor
Input: "가"
Length of byte: 3
Length of string: 1
Result: ✅ PASSED (PROBLEM! Only 1 character but passes because 3 bytes ≥ 2)

Test: 2 string in Kor
Input: "안녕"
Length of byte: 6
Length of string: 2
Result: ✅ PASSED (Correct - 2 chars)

Test: 1 string in Jap
Input: "ぁ"
Length of byte: 3
Length of string: 1
Result: ✅ PASSED (PROBLEM! Only 1 character but passes)

Test: 1 string in Chn
Input: "外"
Length of byte: 3
Length of string: 1
Result: ✅ PASSED (PROBLEM! Only 1 character but passes)
```

### Rune-Based Validation Results
```
Test: 1 string in Eng
Input: "A"
Length of byte: 1
Length of string: 1
Result: ❌ FAILED (Correct - 1 char < min 2)

Test: 2 string in Eng
Input: "AB"
Length of byte: 2
Length of string: 2
Result: ✅ PASSED (Correct - 2 chars = min 2)

Test: 1 string in Kor
Input: "가"
Length of byte: 3
Length of string: 1
Result: ❌ FAILED (Correct - 1 char < min 2)

Test: 2 string in Kor
Input: "안녕"
Length of byte: 6
Length of string: 2
Result: ✅ PASSED (Correct - 2 chars = min 2)

Test: 1 string in Jap
Input: "ぁ"
Length of byte: 3
Length of string: 1
Result: ❌ FAILED (Correct - 1 char < min 2)

Test: 2 string in Jap
Input: "ぁホ"
Length of byte: 6
Length of string: 2
Result: ✅ PASSED (Correct - 2 chars = min 2)
```

## Key Takeaway

**Byte-based validation incorrectly passes single multibyte characters** because they occupy multiple bytes. This is problematic for user-facing features where character limits matter (usernames, titles, descriptions).

## Conclusion

- **Use byte-based validation** (`min`, `max`) only for:
  - ASCII-only applications
  - Byte size constraints (database columns, network packets)
  - Binary data validation

- **Use rune-based validation** (`rune_min`, `rune_max`) for:
  - Multilingual applications
  - Character count requirements (display names, titles, descriptions)
  - User-facing content where character limit matters
  - Any application serving international users

## Dependencies

- [go-playground/validator](https://github.com/go-playground/validator) v10.29.0

## License

MIT

## References

- [Go Blog: Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [UTF-8 in Go](https://pkg.go.dev/unicode/utf8)
- [go-playground/validator Documentation](https://github.com/go-playground/validator)
# go_rune
