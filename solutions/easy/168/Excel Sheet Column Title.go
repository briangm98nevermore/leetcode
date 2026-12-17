package main

import (
	"fmt"
)

/*
Given an integer columnNumber, return its corresponding column title as it
 appears in an Excel sheet.

For example:

A -> 1
B -> 2
C -> 3
...
Z -> 26
AA -> 27
AB -> 28
...

Example 1:
Input: columnNumber = 1
Output: "A"

Example 2:
Input: columnNumber = 28
Output: "AB"

Example 3:
Input: columnNumber = 701
Output: "ZY"

Constraints:

    1 <= columnNumber <= 231 - 1

*/

var alphabet = [26]byte{
	'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M',
	'N', 'O', 'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z',
}

func convertToTitle(columnNumber int) string {

	if columnNumber <= 26 {
		return string(alphabet[columnNumber-1])
	}

	result := []byte{}

	i := columnNumber
	rest := 0

	for i > 0 {
		i--
		rest = i % 26
		result = append(result, alphabet[rest])
		i = i / 26
	}

	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}

func main() {

	show := convertToTitle(701)

	fmt.Println(show)
}
