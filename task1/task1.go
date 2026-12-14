package main

import (
	"fmt"
	"strings"
)

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d is out of range", n)
	}

	numbers := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	letters := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}

	res := ""

	for i := 0; i < len(numbers); i++ {
		for n >= numbers[i] {
			res = res + letters[i]
			n = n - numbers[i]
		}
	}
	return res, nil
}

func value(c byte) (int, bool) {
	switch c {
	case 'I':
		return 1, true

	case 'V':
		return 5, true

	case 'X':
		return 10, true

	case 'L':
		return 50, true

	case 'C':
		return 100, true

	case 'D':
		return 500, true

	case 'M':
		return 1000, true
	}

	return 0, false
}

func FromRoman(s string) (int, error) {
	upper := strings.ToUpper(s)
	values := []int{}

	for i := 0; i < len(upper); i++ {
		v, ok := value(upper[i])

		if !ok {
			return 0, fmt.Errorf("invalid symbol '%c' in %q", upper[i], s)
		}

		values = append(values, v)
	}

	total := 0

	for i := 0; i < len(values); i++ {
		if i+1 < len(values) && values[i] < values[i+1] {
			total = total - values[i]
		} else {
			total = total + values[i]
		}
	}

	check, err := ToRoman(total)

	if err != nil || check != upper {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}

	return total, nil
}

func showToRoman(n int) {
	r, err := ToRoman(n)
	if err != nil {
		fmt.Printf("ToRoman(%d): error: %v\n", n, err)
	} else {
		fmt.Printf("ToRoman(%d) = %s\n", n, r)
	}
}

func showFromRoman(s string) {
	n, err := FromRoman(s)
	if err != nil {
		fmt.Printf("FromRoman(%q): error: %v\n", s, err)
	} else {
		fmt.Printf("FromRoman(%q) = %d\n", s, n)
	}
}

func checkRoundTrip() {
	for n := 1; n <= 3999; n++ {
		r, _ := ToRoman(n)
		back, err := FromRoman(r)
		if err != nil || back != n {
			fmt.Println("round trip error at", n)
			return
		}
	}
	fmt.Println("round trip 1..3999: OK")
}

func main() {
	showToRoman(1994)
	showToRoman(2026)
	showToRoman(3999)
	showToRoman(0)
	showToRoman(4000)

	showFromRoman("MMXXVI")
	showFromRoman("mcmxciv")
	showFromRoman("IIII")
	showFromRoman("IC")
	showFromRoman("ABC")

	checkRoundTrip()
}
