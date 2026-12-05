package entities

import (
	"dungeoneer/items"

	"github.com/hajimehoshi/ebiten/v2"
)

// ItemDrop represents an item lying on a level tile.
type ItemDrop struct {
	// Dropped marks an item the player threw out of the inventory. It is only
	// picked up again by walking onto its tile, never by the loot radius, or
	// it would jump straight back into the bag.
	Dropped bool
	TileX, TileY int
	Item         items.Item
	// BornTick is the game tick the drop appeared on, for the pop it is drawn
	// with. Zero (a drop that was always there) draws at rest.
	BornTick int
}

// Draw renders the item's icon at its tile position.
func (d *ItemDrop) Draw(screen *ebiten.Image, tileSize int, camX, camY, camScale, cx, cy float64) {
	if d == nil || d.Item.Icon == nil {
		return
	}
	x, y := isoToScreenFloat(float64(d.TileX), float64(d.TileY), tileSize)
	b := d.Item.Icon.Bounds()
	w := float64(b.Dx())
	h := float64(b.Dy())
	ts := float64(tileSize)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(0.5, 0.5)
	op.GeoM.Translate(ts/2-w/4, ts/4-h/4)
	op.GeoM.Translate(x, y)
	op.GeoM.Translate(-camX, camY)
	op.GeoM.Scale(camScale, camScale)
	op.GeoM.Translate(cx, cy)
	screen.DrawImage(d.Item.Icon, op)
}

// Update is a no-op placeholder for ItemDrop.
func (d *ItemDrop) Update() {}
