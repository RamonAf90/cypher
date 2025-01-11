package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func welcome() {
	fmt.Println("Welcome to the Cypher Tool!")
}

func getInput() (toEncrypt bool, encoding string, message string) {
	if len(os.Args) >= 4 {
		operation := os.Args[1]
		encoding = os.Args[2]
		message = os.Args[3] 

		if operation == "1" {
			toEncrypt = true
		} else if operation == "2" {
			toEncrypt = false
		} else {
			fmt.Println("Invalid operation. Use 1 for Encrypt, 2 for Decrypt")
			os.Exit(1)
		}

		if encoding != "1" && encoding != "2" && encoding != "3" {
			fmt.Println("Invalid cypher, Use 1 or 2 or 3")
			os.Exit(1)
		}
		if strings.TrimSpace(message) == "" {
			fmt.Println("Message cannot be empty")

			os.Exit(1)
		}
	} else {
		reader := bufio.NewReader(os.Stdin)

		fmt.Println("Select operation (1/2): \n1.Encrypt\n2. Decrypt")
		operation, _ := reader.ReadString('\n')
		operation = strings.TrimSpace(operation)

		if operation == "1" {
			toEncrypt = true
		} else if operation == "2" {
			toEncrypt = false
		} else {
			fmt.Println("Invalid input. Please enter 1 or 2")
			return getInput()
		}
		fmt.Println("Select cypher (1/3):\n1. ROT13\n2. Reverse\n3. Padding")

		encoding, _ = reader.ReadString('\n')
		encoding = strings.TrimSpace(encoding)

		if encoding != "1" && encoding != "2" && encoding != "3" {
			fmt.Println("Invalid input. Please enter 1 or 2 or 3")
			return getInput()
		}
		for {
			fmt.Println("Enter the message:")
			message, _ = reader.ReadString('\n')
			message = strings.TrimSpace(message)

			if message == "" {
				fmt.Println("The message could not be empty!")
				continue
			}
			break
		}
	}
	return toEncrypt, encoding, message
}

func encrypt_rot13(s string) string {
	return rot13(s)
}

func encrypt_reverse(s string) string {
	return reverseAlphabet(s)
}

func decrypt_rot13(s string) string {
	return rot13(s)
}

func decrypt_reverse(s string) string {
	return reverseAlphabet(s)
}

func rot13(s string) string {
	res := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			res += string('A' + (r-'A'+13)%26)
		} else if r >= 'a' && r <= 'z' {
			res += string('a' + (r-'a'+13)%26)
		} else {
			res += string(r)
		}
	}
	return res
}

func reverseAlphabet(s string) string {
	res := ""
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			res += string('Z' - (r - 'A'))
		} else if r >= 'a' && r <= 'z' {
			res += string('z' - (r - 'a'))
		} else {
			res += string(r)
		}
	}
	return res
}

func encrypt_padding(s string) string {
	padders := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x", "y", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9"}

	// shuffle padders
	for i := 0; i < len(padders); i++ {
		swapWith := (i * 7) % len(padders)
		padders[i], padders[swapWith] = padders[swapWith], padders[i]
	}
	// splitting string into letters using runes
	letters := []string{}
	for _, r := range s {
		letters = append(letters, string(r))
	}
	// add 4 padders between letters
	encrypted := ""

	// starting with adding 4 padders in front
	for i := 0; i < 4; i++ {
		place := (i * 3) % len(padders)
		encrypted = encrypted + padders[place]
	}

	// next add padders between letters incl after the last letter
	for i, letter := range letters {
		// add the letter
		encrypted = encrypted + letter
		// add 4 padders after every letter
		for count := 0; count < 4; count++ {
			position := ((i * 5) + count*3) % len(padders)
			encrypted = encrypted + padders[position]
		}
	}
	return encrypted
}

func decrypt_padding(s string) string {
	runes := []rune(s)

	runes = runes[4:]
	decrypted := ""

	for i := 0; i < len(runes); i += 5 {
		if i < len(runes) {
			decrypted += string(runes[i])
		}
	}
	return decrypted
}

func main() {
	welcome()
	toEncrypt, encoding, message := getInput()

	var res string
	switch encoding {
	case "1":
		if toEncrypt {
			res = encrypt_rot13(message)
		} else {
			res = decrypt_rot13(message)
		}
	case "2":
		if toEncrypt {
			res = encrypt_reverse(message)
		} else {
			res = decrypt_reverse(message)
		}
	case "3":
		if toEncrypt {
			res = encrypt_padding(message)
		} else {
			res = decrypt_padding(message)
		}
	}
	fmt.Println("\nResult:\n", res)
}
