package z80

import (
	"image/png"
	"os"
	"testing"

	"github.com/bereal/zools/pkg/emu"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func saveScreen(path string, speccy *emu.Speccy) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, speccy.DumpScreen(0x4000))
}

func TestPutSprite(t *testing.T) {
	code := `
		ORG 0x8000
		LD HL, sprites
		LD DE, 0x4600
		LD B, 1
		LD C, 4

		CALL put_sprite_width_16
		HALT

		INCLUDE "sprite.z80"

sprites:
		INCBIN "test_data/astronaut.bin"
	`
	speccy, err := run(code, 0x8000)
	require.NoError(t, err)

	memory := speccy.CPU.Memory
	assert.Equal(t, byte(0x0f), memory.Get(0x4700))
	assert.Equal(t, byte(0x10), memory.Get(0x4020))
	assert.Equal(t, byte(0x80), memory.Get(0x4021))
	require.NoError(t, saveScreen("test.png", speccy))
}
