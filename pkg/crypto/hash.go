package crypto

import (
	"encoding/hex"
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
	"golang.org/x/crypto/bcrypt"
)

func HashString(s string) string {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	return string(hashed)
}

func DoMatch(enc, raw string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(enc), []byte(raw))
	return err == nil
}

func VerifySignature(signature, message string) (string, error) {
	hash := crypto.Keccak256Hash([]byte(fmt.Sprintf("\x19Ethereum Signed Message:\n%d%s", len(message), message)))

	sig, err := hex.DecodeString(signature[2:])
	if err != nil {
		return "", err
	}

	// Recover the public key from the signature
	pubKey, err := crypto.SigToPub(hash.Bytes(), sig)
	if err != nil {
		return "", err
	}

	// Get the Ethereum address from the public key
	recoveredAddr := crypto.PubkeyToAddress(*pubKey)
	return recoveredAddr.Hex(), nil
}
