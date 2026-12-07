package utils

import (
    "crypto/des"
    "encoding/base64"
    "fmt"
)

// Correct ECB implementation (replace the CBC section above)
func Flutterwave3DESEncryptECB(encryptionKey string, plainText []byte) (string, error) {
    keyBytes := []byte(encryptionKey)
    if len(keyBytes) != 24 {
        return "", fmt.Errorf("encryption key must be 24 bytes")
    }
    block, err := des.NewTripleDESCipher(keyBytes)
    if err != nil {
        return "", err
    }
    blockSize := block.BlockSize()
    padding := blockSize - len(plainText)%blockSize
    padText := make([]byte, len(plainText)+padding)
    copy(padText, plainText)
    for i := len(plainText); i < len(padText); i++ {
        padText[i] = byte(padding)
    }

    ciphertext := make([]byte, len(padText))
    for i := 0; i < len(padText); i += blockSize {
        block.Encrypt(ciphertext[i:i+blockSize], padText[i:i+blockSize])
    }
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}