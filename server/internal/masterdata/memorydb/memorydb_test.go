package memorydb

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/vmihailenco/msgpack/v5"
)

func writeBin(t *testing.T, name string, header map[string][2]int, blob []byte) string {
	t.Helper()

	headerBytes, err := msgpack.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	plain := append(headerBytes, blob...)
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	plain = append(plain, bytes.Repeat([]byte{byte(pad)}, pad)...)

	key, _ := hex.DecodeString(aesKeyHex)
	iv, _ := hex.DecodeString(aesIVHex)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	enc := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(enc, plain)

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, enc, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFailedLoadLeavesActiveDataUntouched(t *testing.T) {
	good := writeBin(t, "good.bin", map[string][2]int{"m_a": {0, 3}}, []byte("abc"))
	bad := writeBin(t, "bad.bin", map[string][2]int{"m_a": {0, 99}}, []byte("abc"))

	data, err := Load(good)
	if err != nil {
		t.Fatal(err)
	}
	Activate(data)
	stamp := Stamp()

	if _, err := Load(bad); err == nil {
		t.Fatal("Load of a table exceeding the blob must fail")
	}

	if Stamp() != stamp || TableCount() != 1 {
		t.Fatalf("active data changed after a failed load: stamp %d->%d, tables %d", stamp, Stamp(), TableCount())
	}
	if raw, ok := TableBytes("m_a"); !ok || string(raw) != "abc" {
		t.Fatalf("table m_a = %q, %v", raw, ok)
	}
}
