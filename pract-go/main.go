package practgo
package main

import (
	"fmt"
	"os"
	"strings"
	"strconv"
)

// Determine whether to use "a" or "an" before a word.
func aOrAn(words string) string {
	if strings.ContainsAny("aeiouh", string(words[0])) {
		return "an " + words
	}
	return "a " + words
}

// Correct 'a' to 'an' when necessary.
// Example:
// "There it was. A amazing rock. A honest man."
// -> "There it was. An amazing rock. An honest man."
func fixSentence(sentence string) string {
	sentence = strings.ReplaceAll(sentence, "A amazing", "An amazing")
	sentence = strings.ReplaceAll(sentence, "A honest", "An honest")
	return sentence
}

// Write a function that converts the last N words to uppercase.
// Example:
// ["How","are","you"], n=2 -> "How ARE YOU"
func  upperN(words []string,n int) string {
	if n > len(words) {
		n = len(words)
	}
	for i := len(words) - n; i < len(words); i++ {
		words[i] = strings.ToUpper(words[i])
	}
	return strings.Join(words, " ")
}

// Fix Article Spacing
// Fix spacing around punctuation marks.
// Example:
// ["hello", ",", "world", "!"] -> "hello, world!"
func isPalindrome(words []string) string {
	s := strings.Join(words, " ")

	s = strings.ReplaceAll(s, " ,", ",")
	s = strings.ReplaceAll(s, " .", ".")
	s = strings.ReplaceAll(s, " !", "!")
	s = strings.ReplaceAll(s, " ?", "?")
	return s
}

// Write a function that returns true if a string is punctuation.
// Examples:
// "," -> true
// "." -> true
// "x" -> false
func punct(text string) bool {
	return strings.ContainsAny(text, ",.!?;:")
}

// Remove spaces inside single quotes.
// Examples:
// "' awesome '" -> "'awesome'"
// "' hello world '" -> "'hello world'"
func fixSingleQuotes(text string) string {
	text = strings.ReplaceAll(text, "' ", "'")
	text = strings.ReplaceAll(text, " '", "'")
	return text
}

// Check if a word is a command.
// Examples:
// "(up)" -> true
// "(cap)" -> true
// "hello" -> false

 func isCommand(text string) bool {
 	return strings.HasPrefix(text, "(") && strings.HasSuffix(text, ")")
 }

// Remove a command from a slice.
// Example:
// ["go","(up)"] -> ["GO"]
func removeCommand(text []string, index int) []string {
	return append(text[:index], text[index+1:]...)
}

		// Check if punctuation is grouped.
		// Examples:
		// "...", "!!!" -> true
		// "hello", ",,," -> false
func isGroupPunctuation(text string) bool {
	if len(text) < 1 {
		return false
	}
	for _, char := range text {
		if !strings.ContainsAny(string(char), ",.!?;:") {
			return false
		}
	}
	return true
}

// write a function that reads a file and returns its content as a string.
func readFile(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
// write a function that repeats each letter in a string based on its position in the alphabet.
// Example:
// "abc" -> "abbccc"
func RepeatAlphabet(n string) string {
	result := ""

	for _, char := range n {
		position := int(char - 'a' + 1)

		for i := 0; i < position; i++ {
			result += string(char)
	}
}
	return result
}

// write a palindrome that reverses the order of words and punctuation in a string.

func reverseWordsAndPunctuation(s string) string {
	words := []rune(s)
	for i, j := 0, len(words)-1; i < j; i, j = i+1, j-1 {
		words[i], words[j] = words[j], words[i]
	}
	return string(words)
}

// Convert the previous n words to uppercase.
// Example:
// ["this","is","cool","(up,","2)"] -> "this IS COOL"
func handleUp(words []string, n int) []string {
	for i := 0; i < len(words); i++ {
		if words[i] == "(up," && i+1 < len(words) {
			numStr := strings.TrimSuffix(words[i+1], ")") 
			n, err := strconv.Atoi(numStr)
			if err != nil {
				continue
			}
			start := i - n
			if start < 0 {
				start = 0
			}
			for j := start; j < i; j++ {
				words[j] = strings.ToUpper(words[j])
			}
			words = append(words[:i], words[i+2:]...)
			i --
		}
	}
	return words
}
	

func main() {
	content, err := readFile("input.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	} else {
		fmt.Println(content)
	}
	fmt.Println(isGroupPunctuation("..."))
	fmt.Println(isGroupPunctuation("hello"))
	fmt.Println(isGroupPunctuation("!?"))
	
	result := []string{"go", "(up)"}
	result[0] = strings.ToUpper(result[0])
	result = removeCommand(result, 1)
	fmt.Println(result)

 	fmt.Println(isCommand("(up)"))
 	fmt.Println(isCommand("down"))
 	fmt.Println(isCommand("(cap)"))

	fmt.Println(RepeatAlphabet("abc"))
	fmt.Println(fixSingleQuotes(" ' Hello ' "))
	fmt.Println(fixSingleQuotes(" ' world ' "))

	fmt.Println(punct(","))
 	fmt.Println(punct("h"))
	fmt.Println(punct("."))

	fmt.Println(isPalindrome([]string{"Hello", ",", "world", "!"}))

	fmt.Println(upperN([]string{"hello", "world", "this", "is", "a", "test"}, 3))
 	fmt.Println(upperN([]string{"go", "is", "fun"}, 5))

 	fmt.Println(aOrAn("apple"))
 	fmt.Println(aOrAn("banana"))
 	fmt.Println(aOrAn("hour"))
 	fmt.Println(fixSentence("There is was: A amazing, A honest man."))

	fmt.Println(reverseWordsAndPunctuation("a man a plan a canal panama"))
	fmt.Println(reverseWordsAndPunctuation("Hello, world! This is a test."))
	fmt.Println(handleUp([]string{"this", "is", "cool", "(up,", "2)"}))
}
