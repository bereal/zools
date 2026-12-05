package sprites

import (
	"fmt"

	"github.com/bereal/zools/pkg/color"
)

const (
	tileCellBytes = 9
	tileBytes     = 4 * tileCellBytes
)

// IndexedCell contains a ZX attribute and an index into IndexedTiles.Bitmaps.
type IndexedCell struct {
	Attribute byte `json:"attribute"`
	Bitmap    int  `json:"bitmap"`
}

// IndexedTiles stores tile cell codes and their shared descriptors and bitmaps.
// Tile and cell zero are empty. Bitmap index zero means no bitmap.
type IndexedTiles struct {
	Tiles   [][4]byte     `json:"tiles"`
	Cells   []IndexedCell `json:"cells"`
	Bitmaps [][8]byte     `json:"bitmaps"`
}

// EncodeIndexed packs the 16x16 images in the tileset in source order.
func (tiles Tileset) EncodeIndexed(bg color.ZXAttr) (IndexedTiles, error) {
	data := make([]byte, 0, len(tiles)*tileBytes)
	for _, tile := range tiles {
		bounds := tile.img.Bounds()
		if bounds.Dx() != 16 || bounds.Dy() != 16 {
			return IndexedTiles{}, fmt.Errorf("indexed encoding expects 16x16 tiles: %s is %dx%d", tile.Name, bounds.Dx(), bounds.Dy())
		}
		data = append(data, tile.EncodeBinary(bg)...)
	}
	return IndexTiles(data)
}

// IndexTiles packs the binary encoding of 16x16 tiles in input order. Each tile
// has four cells, each with a ZX attribute followed by eight bitmap rows.
func IndexTiles(data []byte) (IndexedTiles, error) {
	if len(data) == 0 || len(data)%tileBytes != 0 {
		return IndexedTiles{}, fmt.Errorf("indexed encoding expects complete 16x16 tiles (%d bytes per tile)", tileBytes)
	}

	result := IndexedTiles{
		Tiles:   [][4]byte{{}},
		Cells:   []IndexedCell{{}},
		Bitmaps: [][8]byte{{}},
	}
	cellCodes := map[IndexedCell]byte{{}: 0}
	bitmapIDs := make(map[[8]byte]int)

	for tile := range len(data) / tileBytes {
		var codes [4]byte
		for i := range codes {
			offset := tile*tileBytes + i*tileCellBytes
			attr := data[offset]
			cell := IndexedCell{Attribute: attr}
			if attr&7 != (attr>>3)&7 {
				bitmap := [8]byte(data[offset+1 : offset+tileCellBytes])
				id, ok := bitmapIDs[bitmap]
				if !ok {
					id = len(result.Bitmaps)
					bitmapIDs[bitmap] = id
					result.Bitmaps = append(result.Bitmaps, bitmap)
				}
				cell.Bitmap = id
			}

			code, ok := cellCodes[cell]
			if !ok {
				if len(result.Cells) == 256 {
					return IndexedTiles{}, fmt.Errorf("indexed encoding supports at most 256 cell codes including the empty cell")
				}
				code = byte(len(result.Cells))
				cellCodes[cell] = code
				result.Cells = append(result.Cells, cell)
			}
			codes[i] = code
		}
		result.Tiles = append(result.Tiles, codes)
	}
	return result, nil
}
