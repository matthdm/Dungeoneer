package entities

import (
	"dungeoneer/levels"
	"dungeoneer/sprites"

	"github.com/hajimehoshi/ebiten/v2"
)

// AmbushBehavior lies dormant until the monster's senses pick the player up,
// then chases. Once it has lost the player and walked home it lies dormant
// again.
type AmbushBehavior struct{}

// NewAmbushBehavior creates an AmbushBehavior. The radius is no longer used:
// when the monster wakes is decided by its Awareness senses.
func NewAmbushBehavior(radius int) *AmbushBehavior {
	return &AmbushBehavior{}
}

// CreateAmbushMonster constructs an ambush monster at the given coordinates
// using the provided sprite image.
func CreateAmbushMonster(sprite *ebiten.Image, x, y int) *Monster {
	return &Monster{
		Name:             "Ambush Monster",
		TileX:            x,
		TileY:            y,
		InterpX:          float64(x),
		InterpY:          float64(y),
		Sprite:           sprite,
		MovementDuration: 30,
		LeftFacing:       true,
		HP:               8,
		MaxHP:            8,
		Damage:           2,
		HitRadius:        DefaultMonsterHitRadius,
		AttackRate:       45,
		Behavior:         NewAmbushBehavior(4),
		Level:            1,
	}
}

func NewStatueMonster(ss *sprites.SpriteSheet) []*Monster {
	return []*Monster{

		{
			Name:             "Statue Monster",
			TileX:            10,
			TileY:            10,
			InterpX:          10,
			InterpY:          10,
			Sprite:           ss.Statue,
			MovementDuration: 30,
			LeftFacing:       true,
			HP:               8,
			MaxHP:            8,
			Damage:           2,
			HitRadius:        DefaultMonsterHitRadius,
			AttackRate:       45,
			Behavior:         NewAmbushBehavior(4), // Trigger when player is within 2 tiles
			Level:            1,
		},
		/*
			{
				Name:             "Statue Monster2",
				TileX:            10,
				TileY:            56,
				InterpX:          10,
				InterpY:          56,
				Sprite:           ss.Statue,
				MovementDuration: 30,
				LeftFacing:       true,
				HP:               8,
				MaxHP:            8,
				Damage:           2,
				AttackRate:       45,
				Behavior:         NewAmbushBehavior(4), // Trigger when player is within 2 tiles
			},
			{
				Name:             "Statue Monste3",
				TileX:            40,
				TileY:            40,
				InterpX:          40,
				InterpY:          40,
				Sprite:           ss.Statue,
				MovementDuration: 30,
				LeftFacing:       true,
				HP:               8,
				MaxHP:            8,
				Damage:           2,
				AttackRate:       45,
				Behavior:         NewAmbushBehavior(4), // Trigger when player is within 2 tiles
			},
			{
				Name:             "Statue Monster4",
				TileX:            21,
				TileY:            35,
				InterpX:          21,
				InterpY:          35,
				Sprite:           ss.Statue,
				MovementDuration: 30,
				LeftFacing:       true,
				HP:               8,
				MaxHP:            8,
				Damage:           2,
				AttackRate:       45,
				Behavior:         NewAmbushBehavior(4), // Trigger when player is within 2 tiles
			},
			{
				Name:             "Statue Monster5",
				TileX:            62,
				TileY:            4,
				InterpX:          62,
				InterpY:          4,
				Sprite:           ss.Statue,
				MovementDuration: 30,
				LeftFacing:       true,
				HP:               8,
				MaxHP:            8,
				Damage:           2,
				AttackRate:       45,
				Behavior:         NewAmbushBehavior(4), // Trigger when player is within 2 tiles
			},
		*/
	}
}

func (b *AmbushBehavior) Update(m *Monster, p *Player, level *levels.Level) {
	if m.IsDead || m.alertRoutine(level) {
		return
	}
	if m.Awareness.State == AlertIdle {
		return // dormant
	}
	m.chaseLastKnown(level)
}
