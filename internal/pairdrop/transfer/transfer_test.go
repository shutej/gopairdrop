package transfer

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

func TestDetectMIME(t *testing.T) {
	tests := []struct {
		ext    string
		expect string
	}{
		{".jpg", "image/jpeg"},
		{".png", "image/png"},
		{".gif", "image/gif"},
		{".pdf", "application/pdf"},
		{".txt", "text/plain"},
		{".html", "text/html"},
		{".css", "text/css"},
		{".js", "application/javascript"},
		{".json", "application/json"},
		{".xml", "application/xml"},
		{".zip", "application/zip"},
		{".mp3", "audio/mpeg"},
		{".mp4", "video/mp4"},
		{".webm", "video/webm"},
		{".ogg", "audio/ogg"},
		{".xyz", "application/octet-stream"},
	}

	for _, tt := range tests {
		t.Run(tt.ext, func(t *testing.T) {
			tmpDir := t.TempDir()
			path := filepath.Join(tmpDir, "test"+tt.ext)
			if err := os.WriteFile(path, []byte("test"), 0o644); err != nil {
				t.Fatalf("write file: %v", err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("stat file: %v", err)
			}
			got := detectMIME(path, info)
			if got != tt.expect {
				t.Errorf("detectMIME(%q) = %q, want %q", tt.ext, got, tt.expect)
			}
		})
	}
}

func TestFileChunker(t *testing.T) {
	tmpDir := t.TempDir()
	srcPath := filepath.Join(tmpDir, "testfile.bin")
	srcData := make([]byte, 256*1024)
	for i := range srcData {
		srcData[i] = byte(i % 256)
	}
	if err := os.WriteFile(srcPath, srcData, 0o644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	srcHash := sha256.Sum256(srcData)

	f, err := os.Open(srcPath)
	if err != nil {
		t.Fatalf("open file: %v", err)
	}
	defer func() { _ = f.Close() }()

	var chunks [][]byte
	buf := make([]byte, chunkSize)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			chunks = append(chunks, chunk)
		}
		if err != nil {
			break
		}
	}

	expectedChunks := (len(srcData) + chunkSize - 1) / chunkSize
	if len(chunks) != expectedChunks {
		t.Errorf("got %d chunks, expected %d", len(chunks), expectedChunks)
	}

	var total int
	for _, c := range chunks {
		total += len(c)
	}
	if total != len(srcData) {
		t.Errorf("total chunk size %d != file size %d", total, len(srcData))
	}

	received := make([]byte, 0, len(srcData))
	for _, c := range chunks {
		received = append(received, c...)
	}
	dstHash := sha256.Sum256(received)
	if srcHash != dstHash {
		t.Fatalf("hash mismatch: src %x, dst %x", srcHash, dstHash)
	}
}

func TestPartitionBoundaries(t *testing.T) {
	if partitionSize != 1*1024*1024 {
		t.Errorf("partitionSize = %d, want %d", partitionSize, 1*1024*1024)
	}

	if chunkSize != 64*1024 {
		t.Errorf("chunkSize = %d, want %d", chunkSize, 64*1024)
	}

	fileSize := int64(5 * 1024 * 1024)
	partitions := fileSize / partitionSize
	if partitions != 5 {
		t.Errorf("5MB file should have %d partitions, got %d", 5, partitions)
	}
}
