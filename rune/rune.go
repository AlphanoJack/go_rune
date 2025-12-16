package rune

import (
	"fmt"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

type RuneValidationStruct struct {
	Name string `validate:"required,rune_min=2,rune_max=50"`
}

func runeMinValidator(fl validator.FieldLevel) bool {
	str := fl.Field().String()
	param := fl.Param()

	var minVal int
	fmt.Sscanf(param, "%d", &minVal)

	return utf8.RuneCountInString(str) >= minVal
}

func runeMaxValidator(fl validator.FieldLevel) bool {
	str := fl.Field().String()
	param := fl.Param()

	var maxVal int
	fmt.Sscanf(param, "%d", &maxVal)

	return utf8.RuneCountInString(str) <= maxVal
}

func TestRuneValidation() {
	fmt.Println("\n\n========================================")
	fmt.Println("Rune Validation Test")
	fmt.Println("========================================")

	validate := validator.New()

	// 커스텀 밸리데이터 등록
	validate.RegisterValidation("rune_min", runeMinValidator)
	validate.RegisterValidation("rune_max", runeMaxValidator)

	testCases := []struct {
		name  string
		input string
	}{
		{"1 string in Eng", "A"},
		{"2 string in Eng", "AB"},
		{"1 string in Kor", "가"},
		{"2 string in Kor", "안녕"},
		{"1 string in Jap", "ぁ"},
		{"2 string in Jap", "ぁホ"},
		{"1 string in Chn", "外"},
		{"2 string in Chn", "外表"},
	}

	for _, tc := range testCases {
		user := RuneValidationStruct{Name: tc.input}
		err := validate.Struct(user)

		fmt.Printf("\nText: %s\n", tc.input)
		fmt.Printf("Input: \"%s\"\n", tc.input)
		fmt.Printf("Length of byte: %d\n", len(tc.input))
		fmt.Printf("Length of string: %d\n", utf8.RuneCountInString(tc.input))

		if err != nil {
			fmt.Print(err)
		}
	}
}
