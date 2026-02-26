package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/crypto/argon2"
	"golang.org/x/term"
)

type Entry struct {
	Name     string `json:"name"`
	Username string `json:"username"`
	Service  string `json:"service"`
	Password string `json:"password"`
}

type Store struct {
	Version int       `json:"version"`
	KDF     KDFParams `json:"kdf"`
	Entries []Entry   `json:"-"`
	data    []byte
}

type KDFParams struct {
	Type    string `json:"type"`
	Salt    string `json:"salt"`
	Time    uint32 `json:"time"`
	Memory  uint32 `json:"memory"`
	Threads uint8  `json:"threads"`
}

const (
	storeFile = "vault.json"
)

func vaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(home, ".gopassman")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(dir, storeFile), nil
}

func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
}

func encryptEntries(entries []Entry, password string) (*Store, error) {
	plaintext, err := json.Marshal(entries)
	if err != nil {
		return nil, err
	}

	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}

	key := deriveKey(password, salt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	finalData := append(nonce, ciphertext...)

	store := &Store{
		Version: 1,
		KDF: KDFParams{
			Type:    "argon2id",
			Salt:    base64.StdEncoding.EncodeToString(salt),
			Time:    1,
			Memory:  64 * 1024,
			Threads: 4,
		},
		data: finalData,
	}
	return store, nil
}
func (s *Store) decryptEntries(password string) ([]Entry, error) {
	salt, err := base64.StdEncoding.DecodeString(s.KDF.Salt)
	if err != nil {
		return nil, err
	}

	key := deriveKey(password, salt)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(s.data) < nonceSize {
		return nil, fmt.Errorf("encrypted data is damaged")
	}

	nonce := s.data[:nonceSize]
	ciphertext := s.data[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("wrong password or data is damaged: %w", err)
	}

	var entries []Entry
	if err := json.Unmarshal(plaintext, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func (s *Store) Save(password string, entries []Entry) error {
	newStore, err := encryptEntries(entries, password)
	if err != nil {
		return err
	}
	s.data = newStore.data
	s.KDF = newStore.KDF
	s.Version = newStore.Version

	path, err := vaultPath()
	if err != nil {
		return err
	}

	fileStore := struct {
		Version int       `json:"version"`
		KDF     KDFParams `json:"kdf"`
		Data    string    `json:"data"`
	}{
		Version: s.Version,
		KDF:     s.KDF,
		Data:    base64.StdEncoding.EncodeToString(s.data),
	}

	data, err := json.MarshalIndent(fileStore, "", "  ")
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func Load(password string) (*Store, []Entry, error) {
	path, err := vaultPath()
	if err != nil {
		return nil, nil, err
	}

	fmt.Println(path)

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil, nil
	} else if err != nil {
		return nil, nil, err
	}

	var fileStore struct {
		Version int       `json:"version"`
		KDF     KDFParams `json:"kdf"`
		Data    string    `json:"data"`
	}
	if err := json.Unmarshal(data, &fileStore); err != nil {
		return nil, nil, err
	}

	encrypted, err := base64.StdEncoding.DecodeString(fileStore.Data)
	if err != nil {
		return nil, nil, err
	}

	store := &Store{
		Version: fileStore.Version,
		KDF:     fileStore.KDF,
		data:    encrypted,
	}

	entries, err := store.decryptEntries(password)
	if err != nil {
		return nil, nil, err
	}
	return store, entries, nil
}

func Init(password string) error {
	path, err := vaultPath()
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("vault already exists")
	}

	store, err := encryptEntries([]Entry{}, password)
	if err != nil {
		return err
	}
	return store.Save(password, []Entry{})
}

func ReadPassword(prompt string) (string, error) {
	fmt.Print(prompt)
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return "", err
	}
	return string(bytePassword), nil
}
