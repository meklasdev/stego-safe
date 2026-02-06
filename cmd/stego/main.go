package main

import (
	"flag"
	"fmt"
	"os"
	"syscall"

	"github.com/meklasdev/stego-safe/internal/crypto"
	"github.com/meklasdev/stego-safe/internal/steganography"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	hideCmd := flag.NewFlagSet("hide", flag.ExitOnError)
	hideInput := hideCmd.String("i", "", "Input image path (PNG)")
	hideOutput := hideCmd.String("o", "secret.png", "Output image path")
	hideMsg := hideCmd.String("m", "", "Secret message to hide")

	revealCmd := flag.NewFlagSet("reveal", flag.ExitOnError)
	revealInput := revealCmd.String("i", "", "Input image path (PNG)")

	switch os.Args[1] {
	case "hide":
		hideCmd.Parse(os.Args[2:])
		if *hideInput == "" || *hideMsg == "" {
			fmt.Println("Error: Input image (-i) and message (-m) are required")
			hideCmd.PrintDefaults()
			os.Exit(1)
		}

		pass := getPassword("Enter encryption password: ")

		fmt.Println("🔒 Encrypting message...")
		encrypted, err := crypto.Encrypt([]byte(*hideMsg), pass)
		if err != nil {
			fmt.Printf("Error encrypting: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("🖼️  Injecting bits into pixels...")
		err = steganography.Hide(*hideInput, *hideOutput, encrypted)
		if err != nil {
			fmt.Printf("Error hiding data: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✅ Success! Secret saved to %s\n", *hideOutput)

	case "reveal":
		revealCmd.Parse(os.Args[2:])
		if *revealInput == "" {
			fmt.Println("Error: Input image (-i) is required")
			revealCmd.PrintDefaults()
			os.Exit(1)
		}

		pass := getPassword("Enter decryption password: ")

		fmt.Println("🔍 Extracting data from pixels...")
		data, err := steganography.Reveal(*revealInput)
		if err != nil {
			fmt.Printf("Error extracting: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("🔓 Decrypting...")
		plaintext, err := crypto.Decrypt(data, pass)
		if err != nil {
			fmt.Printf("Error decrypting: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\n🎉 SECRET MESSAGE:\n%s\n", string(plaintext))

	default:
		printUsage()
	}
}

func getPassword(prompt string) string {
	fmt.Print(prompt)
	bytePass, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		fmt.Println("\nError reading password")
		os.Exit(1)
	}
	fmt.Println() // Newline
	return string(bytePass)
}

func printUsage() {
	logo := `
  🕵️  STEGO-SAFE  
  LSB Steganography + AES-256
`
	fmt.Println(logo)
	fmt.Println("Usage:")
	fmt.Println("  stego hide -i <input.png> -m \"My Secret\" -o <output.png>")
	fmt.Println("  stego reveal -i <secret.png>")
}
