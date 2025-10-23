package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"text/template"
)

const generatedFileTemplate = `package main

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

func main() {
	key, _ := base64.StdEncoding.DecodeString("{{.Key}}")
	block, _ := aes.NewCipher(key)

	encryptedData, _ := base64.StdEncoding.DecodeString("{{.EncryptedData}}")
	iv := encryptedData[:aes.BlockSize]
	text := encryptedData[aes.BlockSize:]
	padding := {{.Padding}}

	cipher.NewCBCDecrypter(block, iv).CryptBlocks(text, text)
	text = text[:len(text)-padding]

	fmt.Printf("Decrypted bytes (as string): %s\n", text)
}
`

type TemplateData struct {
	Key           string
	EncryptedData string
	Padding       int
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go \"your text to encrypt\"")
		os.Exit(1)
	}

	plaintext := os.Args[1]

	// Generate a random 32-byte key for AES-256
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		fmt.Printf("Error generating key: %v\n", err)
		os.Exit(1)
	}

	encryptedData, padding, err := encrypt([]byte(plaintext), key)
	if err != nil {
		fmt.Printf("Error encrypting: %v\n", err)
		os.Exit(1)
	}

	templateData := TemplateData{
		Key:           base64.StdEncoding.EncodeToString(key),
		EncryptedData: base64.StdEncoding.EncodeToString(encryptedData),
		Padding:       padding,
	}

	tmpl, err := template.New("generated").Parse(generatedFileTemplate)
	if err != nil {
		fmt.Printf("Error parsing template: %v\n", err)
		os.Exit(1)
	}

	outBuf := bytes.NewBuffer(nil)

	if err := tmpl.Execute(outBuf, templateData); err != nil {
		fmt.Printf("Error executing template: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("%s", outBuf.Bytes())
}

func encrypt(plaintext, key []byte) ([]byte, int, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, 0, err
	}

	plaintext, padding := addPadding(plaintext, block.BlockSize())

	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, 0, err
	}

	// Encrypt using CBC mode
	mode := cipher.NewCBCEncrypter(block, iv)
	ciphertext := make([]byte, len(plaintext))
	mode.CryptBlocks(ciphertext, plaintext)

	// Prepend IV to ciphertext
	result := make([]byte, len(iv)+len(ciphertext))
	copy(result, iv)
	copy(result[len(iv):], ciphertext)

	return result, padding, nil
}

func addPadding(data []byte, blockSize int) ([]byte, int) {
	padding := blockSize - len(data)%blockSize

	padText := make([]byte, padding)
	for i := range padText {
		padText[i] = byte(padding)
	}
	return append(data, padText...), padding
}
