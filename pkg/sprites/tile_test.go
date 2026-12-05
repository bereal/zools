package sprites

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/bereal/zools/pkg/asm"
)

func TestTilesetEncodeAsmSharesBitmaps(t *testing.T) {
	left := image.NewRGBA(image.Rect(0, 0, 16, 8))
	white := color.RGBA{R: 0xcf, G: 0xcf, B: 0xcf, A: 0xff}
	left.Set(0, 0, white)
	left.Set(8, 0, white)
	right := image.NewRGBA(image.Rect(0, 0, 16, 8))
	right.Set(0, 0, color.RGBA{R: 0xcf, G: 1, A: 0xff})

	tiles := Tileset{
		{img: left, Name: "tile_left"},
		{img: right, Name: "tile_right"},
	}

	builder := asm.NewBuilder()
	tiles.EncodeAsm(0, builder)
	var output bytes.Buffer
	if err := builder.Write(&output); err != nil {
		t.Fatal(err)
	}
	var lines []string
	for line := range strings.SplitSeq(output.String(), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}

	want := strings.Join([]string{
		"tile_left",
		"db 0x07",
		"dw .cell_0",
		"db 0x07",
		"dw .cell_1",
		".cell_0",
		"db 0x80, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00",
		".cell_1 equ tile_left.cell_0",
		"tile_right",
		"db 0x02",
		"dw .cell_0",
		"db 0x00",
		"dw 0x00",
		".cell_0 equ tile_left.cell_0",
	}, "\n")
	if got := strings.Join(lines, "\n"); got != want {
		t.Fatalf("unexpected assembly:\n%s\nwant:\n%s", got, want)
	}
}
