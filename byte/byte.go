package byte

import (
	"fmt"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

type ByteValidationStruct struct {
	Name string `validate:"required:min=2,max=50"`
}

func TestByteValidation() {
	fmt.Println("=================================")
	fmt.Println("Byte Validation Test")
	fmt.Println("=================================")

	validate := validator.New()

	testCase := []struct {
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

	for _, tc := range testCase {
		name := ByteValidationStruct{Name: tc.input}
		err := validate.Struct(name)

		fmt.Printf("\nText: %s\n", tc.input)
		fmt.Printf("Input: \"%s\"\n", tc.input)
		fmt.Printf("Length of byte: %d\n", len(tc.input))
		fmt.Printf("Length of string: %d\n", utf8.RuneCountInString(tc.input))

		if err != nil {
			fmt.Print(err)
		}
	}
}
