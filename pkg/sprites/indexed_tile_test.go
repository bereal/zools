package sprites

import (
	"reflect"
	"testing"
)

func TestIndexTilesSharesBitmapsAndKeepsAttributes(t *testing.T) {
	bitmap := [8]byte{0x80}
	raw := make([]byte, tileBytes*2)
	for _, i := range []int{0, 1, 2, 4} {
		cell := raw[i*tileCellBytes:]
		cell[0] = 7
		copy(cell[1:], bitmap[:])
	}
	raw[tileCellBytes] |= 0x80
	raw[3*tileCellBytes+1] = 0xff // invisible pixels when ink and paper match

	indexed, err := IndexTiles(raw)
	if err != nil {
		t.Fatal(err)
	}
	want := IndexedTiles{
		Tiles:   [][4]byte{{}, {1, 2, 1, 0}, {1, 0, 0, 0}},
		Cells:   []IndexedCell{{}, {Attribute: 7, Bitmap: 1}, {Attribute: 0x87, Bitmap: 1}},
		Bitmaps: [][8]byte{{}, bitmap},
	}
	if !reflect.DeepEqual(indexed, want) {
		t.Fatalf("indexed tiles = %+v, want %+v", indexed, want)
	}
}

func TestIndexTilesCodeLimit(t *testing.T) {
	raw := make([]byte, 64*tileBytes)
	// Reserve zero for the empty cell, then create 255 visible codes.
	for i := 1; i < 256; i++ {
		raw[i*tileCellBytes] = 7
		raw[i*tileCellBytes+1] = byte(i)
	}
	if indexed, err := IndexTiles(raw); err != nil || len(indexed.Cells) != 256 {
		t.Fatalf("want 256 codes, got %d codes and error %v", len(indexed.Cells), err)
	}
	raw[0] = 7 // another visible cell with an all-zero bitmap
	if _, err := IndexTiles(raw); err == nil {
		t.Fatal("expected failure for a 257th code")
	}
	if _, err := IndexTiles(raw[:len(raw)-1]); err == nil {
		t.Fatal("expected failure for a partial tile")
	}
}
