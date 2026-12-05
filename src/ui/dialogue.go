package ui

import (
	"dungeoneer/dialogue"
	"dungeoneer/ui/skin"
	"fmt"
	"image"
	"image/color"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// OnTypewriterTick is called once per newly revealed character during typewriter playback.
// Wire this in the game layer to play a click SFX.
var OnTypewriterTick func()

const (
	dialoguePadX       = 20
	dialoguePadY       = 14
	dialoguePortraitSz = 128 // portrait edge on screen
	typewriterSpeed    = 1.5 // characters per tick at 60 fps
)

// DialoguePanel renders a BG1-style dialogue window at the bottom of the screen.
type DialoguePanel struct {
	Active   bool
	screenW  int
	screenH  int

	// Current conversation state
	Tree        *dialogue.DialogueTree
	CurrentNode *dialogue.DialogueNode
	Responses   []dialogue.DialogueResponse // filtered by conditions

	// Typewriter
	TextProgress float64
	TextDone     bool

	// Mouse
	HoverIndex    int
	ResponseRects []image.Rectangle

	// Portrait
	Portrait *ebiten.Image

	// Callbacks (set by game)
	OnClose       func()
	EvalCondition func(*dialogue.DialogueCondition) bool
	ExecAction    func(dialogue.DialogueAction)
}

// NewDialoguePanel creates an inactive dialogue panel sized for the given screen.
func NewDialoguePanel(w, h int) *DialoguePanel {
	return &DialoguePanel{
		screenW:    w,
		screenH:    h,
		HoverIndex: -1,
	}
}

// Open starts a dialogue with the given tree and optional portrait.
func (dp *DialoguePanel) Open(tree *dialogue.DialogueTree, portrait *ebiten.Image) {
	dp.Tree = tree
	dp.Portrait = portrait
	dp.Active = true
	dp.advanceToNode(tree.Root)
}

// Close ends the dialogue.
func (dp *DialoguePanel) Close() {
	dp.Active = false
	dp.Tree = nil
	dp.CurrentNode = nil
	dp.Responses = nil
	if dp.OnClose != nil {
		dp.OnClose()
	}
}

// Resize updates the screen dimensions (called from Layout).
func (dp *DialoguePanel) Resize(w, h int) {
	dp.screenW = w
	dp.screenH = h
}

// Update handles input for the dialogue panel.
func (dp *DialoguePanel) Update() {
	if !dp.Active || dp.CurrentNode == nil {
		return
	}

	// Typewriter advance
	if !dp.TextDone {
		prev := int(dp.TextProgress)
		dp.TextProgress += typewriterSpeed
		if int(dp.TextProgress) > prev && OnTypewriterTick != nil {
			OnTypewriterTick()
		}
		if int(dp.TextProgress) >= len(dp.CurrentNode.Text) {
			dp.TextDone = true
		}
	}

	mx, my := ebiten.CursorPosition()

	// Click handling
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		// If typewriter still going, skip to end
		if !dp.TextDone {
			dp.TextProgress = float64(len(dp.CurrentNode.Text))
			dp.TextDone = true
			return
		}

		// If no responses, close on click
		if len(dp.Responses) == 0 {
			dp.Close()
			return
		}

		// Check response clicks
		for i, rect := range dp.ResponseRects {
			if mx >= rect.Min.X && mx <= rect.Max.X && my >= rect.Min.Y && my <= rect.Max.Y {
				dp.selectResponse(i)
				return
			}
		}
	}

	// Escape to close (only when no mandatory responses)
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		dp.Close()
		return
	}

	// Hover detection
	dp.HoverIndex = -1
	for i, rect := range dp.ResponseRects {
		if mx >= rect.Min.X && mx <= rect.Max.X && my >= rect.Min.Y && my <= rect.Max.Y {
			dp.HoverIndex = i
			break
		}
	}
}

// Draw renders the dialogue panel.
func (dp *DialoguePanel) Draw(screen *ebiten.Image) {
	if !dp.Active || dp.CurrentNode == nil {
		return
	}
	mx, my := ebiten.CursorPosition()

	// A light veil: the scene stays visible behind the conversation.
	skin.Veil(screen, 0.18)

	// Bottom-centre, 80% of the width (capped), 35% of the height.
	panelW := dp.screenW * 80 / 100
	if panelW > 900 { // leaves the orbs and the gold count in view
		panelW = 900
	}
	panelH := dp.screenH * 35 / 100
	if panelH < 210 {
		panelH = 210
	}
	panelX := (dp.screenW - panelW) / 2
	panelY := dp.screenH - panelH - 14
	skin.Panel(screen, image.Rect(panelX, panelY, panelX+panelW, panelY+panelH))

	contentX := panelX + dialoguePadX
	contentY := panelY + dialoguePadY + 4
	contentW := panelW - dialoguePadX*2

	// Portrait in a recessed frame, top-left of the panel.
	textX := contentX
	if dp.Portrait != nil {
		frame := image.Rect(contentX, contentY, contentX+dialoguePortraitSz+8, contentY+dialoguePortraitSz+8)
		skin.Inset(screen, frame)
		skin.GradientV(screen, frame.Inset(1), color.NRGBA{60, 44, 30, 110}, color.NRGBA{10, 8, 10, 0})
		b := dp.Portrait.Bounds()
		scale := float64(dialoguePortraitSz) / float64(max(b.Dx(), b.Dy()))
		var pOp ebiten.DrawImageOptions
		pOp.GeoM.Scale(scale, scale)
		pOp.GeoM.Translate(float64(contentX+4), float64(contentY+4))
		screen.DrawImage(dp.Portrait, &pOp)
		textX = frame.Max.X + dialoguePadX
	}
	textW := contentX + contentW - textX

	// Speaker name.
	curY := contentY
	if dp.CurrentNode.Speaker != "" {
		skin.Text(screen, dp.CurrentNode.Speaker, skin.Heading, textX, curY-4, skin.Gold)
		curY += 24
		skin.GradientH(screen, image.Rect(textX, curY, textX+textW, curY+1), skin.GoldDim, skin.Alpha(skin.GoldDim, 0))
		curY += 8
	}

	// Dialogue text (typewriter). Wrap the whole line first so words do not
	// jump between lines as they are revealed.
	visibleLen := len(dp.CurrentNode.Text)
	if !dp.TextDone {
		visibleLen = min(int(dp.TextProgress), len(dp.CurrentNode.Text))
	}
	lineH := skin.LineHeight(skin.Body) + 2
	for _, line := range skin.Wrap(dp.CurrentNode.Text, skin.Body, textW) {
		if visibleLen <= 0 {
			break
		}
		shown := line
		if visibleLen < len(line) {
			cut := visibleLen
			for cut > 0 && !utf8.RuneStart(line[cut]) {
				cut--
			}
			shown = line[:cut]
		}
		visibleLen -= len(line) + 1
		skin.Text(screen, shown, skin.Body, textX, curY, skin.Parchment)
		curY += lineH
	}

	// Responses (only when typewriter done)
	dp.ResponseRects = dp.ResponseRects[:0]
	if dp.TextDone && len(dp.Responses) > 0 {
		curY += 10
		rowH := skin.LineHeight(skin.Body) + 8
		for i, resp := range dp.Responses {
			row := image.Rect(textX-6, curY, textX+textW, curY+rowH)
			clr := color.NRGBA{200, 190, 170, 255}
			// Hover is tested here as well as in Update so the highlight
			// never lags a frame behind the rectangles.
			if i == dp.HoverIndex || image.Pt(mx, my).In(row) {
				skin.SelectRow(screen, row)
				clr = skin.GoldBright
			}
			skin.Text(screen, fmt.Sprintf("%d.", i+1), skin.Bold, textX+4, curY+4, skin.Gold)
			skin.Text(screen, skin.Fit(resp.Text, skin.Body, textW-34), skin.Body, textX+26, curY+4, clr)
			dp.ResponseRects = append(dp.ResponseRects, row)
			curY += rowH + 2
		}
	}

	// "Click to continue" hint when no responses and text done
	if dp.TextDone && len(dp.Responses) == 0 {
		skin.TextRight(screen, "Click to continue", skin.Small, panelX+panelW-dialoguePadX, panelY+panelH-30, skin.Dim)
	}
}

// advanceToNode moves to the specified dialogue node.
func (dp *DialoguePanel) advanceToNode(nodeID string) {
	if dp.Tree == nil {
		dp.Close()
		return
	}
	node, ok := dp.Tree.Nodes[nodeID]
	if !ok {
		dp.Close()
		return
	}
	dp.CurrentNode = node
	dp.TextProgress = 0
	dp.TextDone = false
	dp.HoverIndex = -1
	dp.ResponseRects = nil

	// Fire OnEnter actions
	for _, a := range node.OnEnter {
		if dp.ExecAction != nil {
			dp.ExecAction(a)
		}
	}

	// Filter responses by conditions
	dp.Responses = nil
	for _, r := range node.Responses {
		if r.Condition == nil || (dp.EvalCondition != nil && dp.EvalCondition(r.Condition)) {
			dp.Responses = append(dp.Responses, r)
		}
	}
}

// selectResponse handles the player clicking a response.
func (dp *DialoguePanel) selectResponse(idx int) {
	if idx < 0 || idx >= len(dp.Responses) {
		return
	}
	resp := dp.Responses[idx]

	// Fire OnSelect actions
	for _, a := range resp.OnSelect {
		if dp.ExecAction != nil {
			dp.ExecAction(a)
		}
	}

	// Navigate
	if resp.NextNode == "" {
		dp.Close()
		return
	}
	dp.advanceToNode(resp.NextNode)
}
