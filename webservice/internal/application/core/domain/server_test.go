package domain

import "testing"

func TestParseContentRange(t *testing.T) {
	req := &GetFileRangeRequest{}

	err := req.ParseContentRange("bytes=0-1023")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.StartByte != 0 || req.EndByte != 1023 || req.ChunkSize != 1024 {
		t.Errorf("unexpected values: start=%d, end=%d, chunkSize=%d", req.StartByte, req.EndByte, req.ChunkSize)
	}
}
