package hasher

import (
	"crypto/sha1"
	"fmt"
)

type HasherSha1 struct {
	Salt string
}

func NewHasherSha1(salt string) *HasherSha1 {
	return &HasherSha1{Salt: salt}
}
func (sh *HasherSha1) Hash(pass string) (string, error) {
	hash := sha1.New()
	_, err := hash.Write([]byte(pass))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hash.Sum([]byte(sh.Salt))), nil
}
