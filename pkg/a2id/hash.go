package a2id

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

type HashConfig struct {
	threads uint8
	time    uint32
	memory  uint32
	keylen  uint32
	saltlen uint32
}

func NewHashConfig(threads uint8, time, memory, keylen, saltlen uint32) *HashConfig {
	return &HashConfig{
		threads: threads,
		time: time,
		memory: memory,
		keylen: keylen,
		saltlen: saltlen,
	}
}

func NewRecommendedHashConfig() *HashConfig {
	return &HashConfig{
		threads: 1,
		time: 2,
		memory: 65536,
		keylen: 32,
		saltlen: 16,
	}
}

func (h *HashConfig) GenHash(pwd string) string {
	salt := h.genSalt()
	hash := argon2.IDKey([]byte(pwd), salt, h.time, h.memory, h.threads, h.keylen)

	base64Salt := base64.RawStdEncoding.EncodeToString(salt)
	base64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// $argon2id$v=19$m=65536,t=3,p=4$<22-char-salt>$<43-char-hash>

	version := argon2.Version
	
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", version, h.memory, h.time, h.threads, base64Salt, base64Hash)
}

func (h *HashConfig) genSalt() []byte {
	salt := make([]byte, h.saltlen)
	rand.Read(salt)
	return salt
}