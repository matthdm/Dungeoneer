package ui

import (
	"dungeoneer/ui/skin"
	"dungeoneer/entities"
	"dungeoneer/items"
	"fmt"
	"image"
	"image/color"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	ipColumns    = 4
	ipRows       = 3
	ipSpriteSize = 64
	ipPadding    = 5
	ipNameHeight = 18
)

// ItemPalette is a page-based icon+name grid for spawning items.
// Navigate pages with Prev/Next buttons; no mouse-wheel scroll to avoid
// conflicting with the camera zoom.
type ItemPalette struct {
	visible      bool
	rect         image.Rectangle
	currentPage  int
	itemsPerPage int
	itemIDs      []string
	prevButton   image.Rectangle
	nextButton   image.Rectangle
	player       *entities.Player
	hint         func(string)
}

// NewItemPalette creates an ItemPalette centered on the screen.
func NewItemPalette(screenW, screenH int, player *entities.Player, hint func(string)) *ItemPalette {
	ip := &ItemPalette{
		itemsPerPage: ipColumns * ipRows,
		player:       player,
		hint:         hint,
	}
	ip.rect = ip.computeRect(screenW, screenH)
	return ip
}

// Layout of the palette window.
const (
	ipPad   = 20                           // window edge to content
	ipNavH  = 28                           // the Prev / page / Next row
	ipFootH = 34                           // the instructions line
	ipCellW = ipSpriteSize + 4 + ipPadding // a socket and the gap after it
	ipCellH = ipSpriteSize + 4 + ipNameHeight + ipPadding
)

func (ip *ItemPalette) computeRect(screenW, screenH int) image.Rectangle {
	w := ipColumns*ipCellW - ipPadding + 2*ipPad
	h := skin.TitleBarH + ipNavH + ipRows*ipCellH + ipFootH
	return skin.Centered(screenW, screenH, w, h)
}

// gridOrigin is the top-left corner of the first item socket.
func (ip *ItemPalette) gridOrigin() (x, y int) {
	return ip.rect.Min.X + ipPad, ip.rect.Min.Y + skin.TitleBarH + ipNavH
}

func (ip *ItemPalette) refreshItemIDs() {
	ip.itemIDs = ip.itemIDs[:0]
	for id := range items.Registry {
		ip.itemIDs = append(ip.itemIDs, id)
	}
	sort.Strings(ip.itemIDs)
}

func (ip *ItemPalette) Show() {
	ip.refreshItemIDs()
	ip.visible = true
}

// SetPlayer rebinds item spawning to a different player instance.
func (ip *ItemPalette) SetPlayer(player *entities.Player) {
	ip.player = player
}

func (ip *ItemPalette) Hide() { ip.visible = false }
func (ip *ItemPalette) Toggle() {
	if ip.visible {
		ip.Hide()
	} else {
		ip.Show()
	}
}
func (ip *ItemPalette) IsVisible() bool { return ip.visible }

// Resize recomputes the palette rect for the new screen dimensions.
func (ip *ItemPalette) Resize(screenW, screenH int) {
	ip.rect = ip.computeRect(screenW, screenH)
}

func (ip *ItemPalette) maxPage() int {
	if len(ip.itemIDs) == 0 {
		return 0
	}
	return (len(ip.itemIDs) - 1) / ip.itemsPerPage
}

// Update handles mouse input for page navigation and item spawning.
func (ip *ItemPalette) Update() {
	if !ip.visible {
		return
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}

	x, y := ebiten.CursorPosition()

	if pointInRect(x, y, ip.prevButton) {
		if ip.currentPage > 0 {
			ip.currentPage--
		}
		return
	}
	if pointInRect(x, y, ip.nextButton) {
		if ip.currentPage < ip.maxPage() {
			ip.currentPage++
		}
		return
	}

	// Click outside the menu window → close
	if !pointInRect(x, y, ip.rect) {
		ip.Hide()
		return
	}

	// Grid click
	gridX, gridY := ip.gridOrigin()
	ox := x - gridX
	oy := y - gridY
	if ox < 0 || oy < 0 {
		return
	}
	col := ox / ipCellW
	row := oy / ipCellH
	if col >= ipColumns || row >= ipRows {
		return
	}

	idx := ip.currentPage*ip.itemsPerPage + row*ipColumns + col
	if idx >= 0 && idx < len(ip.itemIDs) {
		id := ip.itemIDs[idx]
		if ip.player != nil && ip.player.Inventory != nil {
			if !ip.player.AddToInventory(items.NewItem(id)) && ip.hint != nil {
				ip.hint("Inventory full")
			}
		}
	}
}

// Draw renders the item palette.
func (ip *ItemPalette) Draw(screen *ebiten.Image) {
	if !ip.visible {
		return
	}
	skin.Veil(screen, 0.55)
	r := ip.rect
	skin.PanelTitled(screen, r, "Spawn Item")
	mx, my := ebiten.CursorPosition()

	// Pagination row.
	navY := r.Min.Y + skin.TitleBarH - 2
	const btnW, btnH = 64, 22
	ip.prevButton = image.Rect(r.Min.X+ipPad, navY, r.Min.X+ipPad+btnW, navY+btnH)
	ip.nextButton = image.Rect(r.Max.X-ipPad-btnW, navY, r.Max.X-ipPad, navY+btnH)
	skin.Button(screen, ip.prevButton, "Prev", pointInRect(mx, my, ip.prevButton), ip.currentPage == 0)
	skin.Button(screen, ip.nextButton, "Next", pointInRect(mx, my, ip.nextButton), ip.currentPage >= ip.maxPage())
	skin.TextCentered(screen, fmt.Sprintf("Page %d of %d", ip.currentPage+1, ip.maxPage()+1), skin.Small,
		(r.Min.X+r.Max.X)/2, navY+4, skin.Dim)

	gridX, gridY := ip.gridOrigin()
	start := ip.currentPage * ip.itemsPerPage
	end := start + ip.itemsPerPage
	if end > len(ip.itemIDs) {
		end = len(ip.itemIDs)
	}

	for i := start; i < end; i++ {
		indexOnPage := i - start
		cx := gridX + (indexOnPage%ipColumns)*ipCellW
		cy := gridY + (indexOnPage/ipColumns)*ipCellH
		socket := image.Rect(cx, cy, cx+ipSpriteSize+4, cy+ipSpriteSize+4)

		itm := items.Registry[ip.itemIDs[i]]
		q := QualityColor(itm.Quality)
		skin.Slot(screen, socket, color.NRGBA{q.R, q.G, q.B, 255}, pointInRect(mx, my, socket))
		if itm.Icon != nil {
			skin.Icon(screen, itm.Icon, socket.Inset(4), 1)
		}
		skin.Text(screen, skin.Fit(itm.Name, skin.Small, ipSpriteSize+4), skin.Small, cx, cy+ipSpriteSize+5, skin.Parchment)
	}

	skin.RulePlain(screen, r.Min.X+18, r.Max.Y-ipFootH, r.Dx()-36)
	skin.TextCentered(screen, "Click an item to add it to the pack. Click outside to close.", skin.Small,
		(r.Min.X+r.Max.X)/2, r.Max.Y-ipFootH+10, skin.Dim)
}
