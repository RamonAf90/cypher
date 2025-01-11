# Cypher Tool Documentation

## 1. Summary
Cypher Tool is a basic command-line tool that encrypts and decrypts secret messages, using three different methods: Rot13, Reverse, and Padding.

## 2. Running the Program
You can run the program using the following command:
```bash
go run main.go
```

## 3. Usage Conditions
- The program only works if the user has entered a message; the program asks for a message until it gets one
- Non-alphabet characters can be used and are left unchanged after encryption and decryption
- Whitespace is removed from the message

## 4. Code Structure

### Required Packages
- bufio
- fmt
- os
- strings

### Functions
- `func main`
- `func welcome`
- `func getInput`
- `func rot13`
- `func encrypt_rot13`
- `func decrypt_rot13`
- `func reverseAlphabet`
- `func encrypt_reverse`
- `func decrypt_reverse`
- `func encrypt_padding`
- `func decrypt_padding`

## 5. Program Description

The program begins by greeting the user and requesting the following information:
1. Whether to encrypt or decrypt their message
2. The encryption method to use:
   - Rot13
   - Reverse
   - Padding
3. The message to process

### 5.1 Supported Cypher Types

#### 5.1.1 Rot13
Rot13 cypher swaps each letter in the message with the 13th letter after it in the Latin alphabet. For example, 'a' becomes 'n'.

**Example:**
- Input: "mai"
- Encrypted output: "znv"

#### 5.1.2 Reverse
Reverse cypher type reverses the message by splitting it into separate letters and rearranging their positions using a for loop.

**Example:**
- Input: "mai"
- Encrypted output: "iam"

#### 5.1.3 Padding
Padding cypher adds 4 characters (alphabet letters and numbers) between the input's letters, including before the first and after the last letter.

To increase encryption complexity, the 4 added characters (padders) are mixed using a simple for loop where each padder is swapped with the next *7 padder. For example, 'a' remains unchanged (position 0), but 'b' is changed to 'h', 'c' to 'o', and so on.

The program uses runes to ensure compatibility with non-alphabet characters.

Padder selection process:
- First group (before letters): Picks padders skipping 3 padders in the sequence
- Subsequent groups (after letters): Starting point moves 5 places forward, and every 3 padders are skipped

**Example:**
- Input: "mai"
- Encrypted output: "avrnmavrnak62xiuqmi"

## 6. Using the Program

### Step 1: Select an Operation
```
Select operation (1/2):
1. Encrypt
2. Decrypt
```
Enter 1 or 2 and press Enter.

### Step 2: Select a Cypher
```
Select cypher (1/3):
1. ROT13
2. Reverse Alphabet
3. Padding
```
Enter 1, 2, or 3 and press Enter.

### Step 3: Enter the Message
```
Enter the message:
```
Type your message and press Enter.

### Step 4: View the Result
The program will display:
```
Result: <your encrypted or decrypted message>
```

## 7. Usage Example

```bash
$ go run main.go

Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt
2. Decrypt

1

Select cypher (1/3):
1. ROT13
2. Reverse Alphabet
3. Padding

1

Enter the message:
hello

Result:
uryyb
```

In this example, the message "hello" was encrypted using ROT13 cypher, resulting in "uryyb".
