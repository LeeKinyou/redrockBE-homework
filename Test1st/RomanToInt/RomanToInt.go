package RomanToInt

func RomanToInt(s string) int {
	var result int
	var mapRoman = map[byte]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}
	for i := 0; i < len(s); i++ {
		if i < len(s)-1 && mapRoman[s[i]] < mapRoman[s[i+1]] {
			result -= mapRoman[s[i]]
		} else {
			result += mapRoman[s[i]]
		}
	}
	return result
}
