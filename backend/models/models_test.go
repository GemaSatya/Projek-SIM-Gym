package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPenggunaJSONDoesNotExposePasswordHash(t *testing.T) {
	pengguna := Pengguna{
		ID:           1,
		Username:     "petugas",
		PasswordHash: "hash-rahasia",
	}

	data, err := json.Marshal(pengguna)
	if err != nil {
		t.Fatalf("marshal Pengguna: %v", err)
	}
	if strings.Contains(string(data), pengguna.PasswordHash) || strings.Contains(string(data), "password_hash") {
		t.Fatalf("JSON Pengguna tidak boleh memuat password hash: %s", data)
	}
}
