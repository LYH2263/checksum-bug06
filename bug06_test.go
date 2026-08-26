package checksum

import (
	"context"
	"testing"
)

func TestBug06_VerifyIsolatesPipeline(t *testing.T) {
	p := New(Options{ChunkSize: 4})
	if err := p.Feed(context.Background(), []byte("aaaa")); err != nil {
		t.Fatal(err)
	}
	before := p.Stats()
	beforeRoll := p.RollingCRC()
	doc, err := DigestStream(context.Background(), Options{ChunkSize: 4}, []byte("bbbb"))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Verify(context.Background(), []byte("bbbb"), doc); err != nil {
		t.Fatal(err)
	}
	after := p.Stats()
	if after.RootSHA256 != before.RootSHA256 || after.RootCRC32 != before.RootCRC32 || p.RollingCRC() != beforeRoll {
		t.Fatalf("verify polluted pipeline: before=%+v roll=%08x after=%+v roll=%08x", before, beforeRoll, after, p.RollingCRC())
	}
}
