package main

import (
	"fmt"
)

func main() {
	//if input is string
	input := "racecar"
	fmt.Println(IsPalindromeString((input)))

	//if input is int
	num := 121
	//numstr := strconv.Itoa(num)
	//fmt.Println(IsPalindromeString((numstr)))
	fmt.Println(IsPalindromeNumber(num))
}

func IsPalindromeString(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}

	}
	return true
}

//The method above works for ASCII, but if your string contains multi-byte characters (like emojis or special characters), you should convert the string to a slice of runes first.

func isPalindromeUnicode(s string) bool {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}

// 121
func IsPalindromeNumber(x int) bool {
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	rev := 0
	original := x

	for x > 0 {
		remainder := x % 10      //2
		rev = rev*10 + remainder //1
		x = x / 10               // 12

	}
	if original == rev {
		return true
	}
	return false
}
