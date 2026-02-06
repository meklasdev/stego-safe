package steganography

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
)

// Hide iniekcja danych do obrazu PNG metodą LSB
func Hide(inputPath, outputPath string, data []byte) error {
	// 1. Otwórz plik
	file, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	// Sprawdź pojemność (3 kanały RGB = 3 bity na piksel)
	// Potrzebujemy: 4 bajty na nagłówek (długość) + dane
	totalBitsNeeded := (4 + len(data)) * 8
	totalPixels := width * height
	if totalBitsNeeded > totalPixels*3 {
		return errors.New("image too small to hold this data")
	}

	// Konwertuj do edytowalnego formatu RGBA
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, img, image.Point{}, draw.Src)

	// Przygotuj bitstream: [Length (32-bit)][Data...]
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(data)))
	fullPayload := append(header, data...)

	bitIndex := 0
	dataLenBits := len(fullPayload) * 8

	// 2. Iteruj po pikselach i zmieniaj bity
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if bitIndex >= dataLenBits {
				break
			}

			r, g, b, a := rgba.At(x, y).RGBA()
			// RGBA() zwraca uint32 w zakresie 0-65535, musimy rzutować na uint8
			c := color.RGBA{
				R: uint8(r >> 8),
				G: uint8(g >> 8),
				B: uint8(b >> 8),
				A: uint8(a >> 8),
			}

			// Modyfikuj kanały R, G, B po kolei
			// Helper function inside loop for closure access
			processChannel := func(val *uint8) {
				if bitIndex < dataLenBits {
					bit := (fullPayload[bitIndex/8] >> (7 - (bitIndex % 8))) & 1

					// Clear LSB and set new bit
					// val & 0xFE (11111110) zeruje ostatni bit
					// | bit (0 lub 1) ustawia nowy
					*val = (*val & 0xFE) | bit
					bitIndex++
				}
			}

			processChannel(&c.R)
			processChannel(&c.G)
			processChannel(&c.B)

			rgba.Set(x, y, c)
		}
	}

	// 3. Zapisz wynik
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return png.Encode(outFile, rgba)
}

// Reveal wyciąga ukryte dane z obrazu
func Reveal(inputPath string) ([]byte, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, err := png.Decode(file)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	// Najpierw czytamy 32 bity (4 bajty), żeby poznać długość wiadomości
	var lengthHeader []byte
	var messageData []byte

	readingHeader := true
	currentByte := byte(0)
	bitCount := 0

	payloadLength := 0

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			vals := []uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}

			for _, val := range vals {
				// Extract LSB: val & 1
				bit := val & 1

				// Add bit to current byte
				// currentByte << 1 przesuwa dotychczasowe bity w lewo
				// | bit dodaje nowy bit na koniec
				currentByte = (currentByte << 1) | uint8(bit)
				bitCount++

				if bitCount == 8 {
					if readingHeader {
						lengthHeader = append(lengthHeader, currentByte)
						if len(lengthHeader) == 4 {
							payloadLength = int(binary.BigEndian.Uint32(lengthHeader))
							readingHeader = false
							// Pre-allocate message buffer for performance
							messageData = make([]byte, 0, payloadLength)
						}
					} else {
						messageData = append(messageData, currentByte)
						if len(messageData) == payloadLength {
							return messageData, nil
						}
					}

					currentByte = 0
					bitCount = 0
				}
			}
		}
	}

	return nil, errors.New("no hidden message found or image corrupted")
}
