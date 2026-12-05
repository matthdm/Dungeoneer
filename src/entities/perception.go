package entities

import (
	"dungeoneer/levels"
)

// AlertState is how aware a monster is of the player.
type AlertState uint8

const (
	AlertIdle      AlertState = iota // idle routine: dormant, patrol, wander
	AlertNoticing                    // sensed the player; reaction delay running
	AlertEngaged                     // fighting; knows where the player is or was
	AlertSearching                   // lost the player; going to the last known tile
	AlertReturning                   // gave up; walking home
)

func (s AlertState) String() string {
	switch s {
	case AlertIdle:
		return "idle"
	case AlertNoticing:
		return "noticing"
	case AlertEngaged:
		return "engaged"
	case AlertSearching:
		return "searching"
	case AlertReturning:
		return "returning"
	}
	return "unknown"
}

// Senses are a monster's perception limits. Ranges are in tiles, measured
// between body centres; times are in ticks.
type Senses struct {
	SightRange    float64 // needs a clear line
	HearRange     float64 // ignores walls
	ReactionTicks int     // noticing -> engaged
	LoseTicks     int     // engaged with no contact -> searching
	SearchTicks   int     // wait at the last known tile -> returning
}

// SensesForRole returns the default senses for an enemy role. An empty or
// unknown role gets the melee values.
func SensesForRole(role string) Senses {
	switch role {
	case "ranged":
		return Senses{SightRange: 10, HearRange: 2.5, ReactionTicks: 24, LoseTicks: 90, SearchTicks: 180}
	case "caster":
		return Senses{SightRange: 10, HearRange: 2.5, ReactionTicks: 30, LoseTicks: 90, SearchTicks: 180}
	case "elite":
		return Senses{SightRange: 8, HearRange: 2.5, ReactionTicks: 36, LoseTicks: 120, SearchTicks: 240}
	case "swarm":
		return Senses{SightRange: 6, HearRange: 2.5, ReactionTicks: 12, LoseTicks: 60, SearchTicks: 120}
	case "ambush":
		return Senses{SightRange: 3, HearRange: 2, ReactionTicks: 6, LoseTicks: 90, SearchTicks: 180}
	}
	return Senses{SightRange: 7, HearRange: 2.5, ReactionTicks: 24, LoseTicks: 90, SearchTicks: 180}
}

// senseInterval is how often, in ticks, a monster re-checks whether it can
// sense the player. Each monster runs its check on a different tick.
const senseInterval = 6

// Awareness is a monster's alert state and what it remembers about the player.
// The zero value is ready to use: senses come from the monster's role and home
// is wherever it stands on its first update.
type Awareness struct {
	State                  AlertState
	StateTicks             int // ticks since State last changed
	Senses                 Senses
	LastKnownX, LastKnownY int // tile the player was last sensed on
	HomeX, HomeY           int // tile to return to

	ready       bool
	callOut     bool // engaged by its own senses or by being hit; SpreadAlerts passes it on
	sensed      bool // result of the most recent sense check
	provoked    bool // took damage since the last update
	arrived     bool // reached the tile the current state walks to
	lostTicks   int  // ticks without contact while engaged
	waitTicks   int  // ticks waited at the last known tile while searching
	tick        int
	senseOffset int
}

func (a *Awareness) setState(s AlertState) {
	a.State = s
	a.StateTicks = 0
	a.arrived = false
	a.lostTicks = 0
	a.waitTicks = 0
}

// LineClear reports whether no unwalkable tile lies strictly between the two
// tiles. The end tiles themselves are not tested, a diagonal step that squeezes
// between two unwalkable tiles is blocked, and a line with an end off the map
// is never clear. It allocates nothing.
func LineClear(level *levels.Level, x1, y1, x2, y2 int) bool {
	if x1 < 0 || y1 < 0 || x1 >= level.W || y1 >= level.H ||
		x2 < 0 || y2 < 0 || x2 >= level.W || y2 >= level.H {
		return false
	}
	dx, dy := absi(x2-x1), absi(y2-y1)
	sx, sy := 1, 1
	if x2 < x1 {
		sx = -1
	}
	if y2 < y1 {
		sy = -1
	}
	err := dx - dy
	x, y := x1, y1
	for x != x2 || y != y2 {
		e2 := 2 * err
		stepX, stepY := e2 > -dy, e2 < dx
		if stepX && stepY && !level.IsWalkable(x+sx, y) && !level.IsWalkable(x, y+sy) {
			return false
		}
		if stepX {
			err -= dy
			x += sx
		}
		if stepY {
			err += dx
			y += sy
		}
		if (x != x2 || y != y2) && !level.IsWalkable(x, y) {
			return false
		}
	}
	return true
}

// sensesPlayer reports whether the monster can hear or see the player now.
func (m *Monster) sensesPlayer(p *Player, level *levels.Level) bool {
	if p.IsDead {
		return false
	}
	from, to := m.Pos().BodyCenter(), p.Pos().BodyCenter()
	dist := from.DistTo(to)
	if dist <= m.Awareness.Senses.HearRange {
		return true
	}
	if dist > m.Awareness.Senses.SightRange {
		return false
	}
	return LineClear(level, from.TileX(), from.TileY(), to.TileX(), to.TileY())
}

// updateAwareness advances the monster's alert state by one tick.
func (m *Monster) updateAwareness(p *Player, level *levels.Level) {
	if m.IsDead {
		return
	}
	a := &m.Awareness
	check := false
	if !a.ready {
		a.ready = true
		if a.Senses.SightRange == 0 {
			a.Senses = SensesForRole(m.Role)
		}
		a.HomeX, a.HomeY = m.TileX, m.TileY
		a.senseOffset = (m.TileX*7 + m.TileY*13) % senseInterval
		check = true
	}
	a.tick++
	a.StateTicks++

	player := p.Pos().BodyCenter()
	if check || (a.tick+a.senseOffset)%senseInterval == 0 {
		a.sensed = m.sensesPlayer(p, level)
		if a.sensed {
			a.LastKnownX, a.LastKnownY = player.TileX(), player.TileY()
		}
	}

	// Being hit or taunted tells the monster exactly where the player is.
	if a.provoked || m.TauntTicks > 0 {
		a.provoked = false
		a.LastKnownX, a.LastKnownY = player.TileX(), player.TileY()
		if a.State != AlertEngaged {
			a.setState(AlertEngaged)
			a.callOut = true
		}
		a.lostTicks = 0
		return
	}

	switch a.State {
	case AlertIdle:
		if a.sensed {
			a.setState(AlertNoticing)
		}
	case AlertNoticing:
		if !a.sensed {
			a.setState(AlertSearching)
		} else if a.StateTicks >= a.Senses.ReactionTicks {
			a.setState(AlertEngaged)
			a.callOut = true
		}
	case AlertEngaged:
		if a.sensed {
			a.lostTicks = 0
		} else if a.lostTicks++; a.lostTicks >= a.Senses.LoseTicks {
			a.setState(AlertSearching)
		}
	case AlertSearching:
		if a.sensed {
			a.setState(AlertEngaged)
		} else if a.arrived {
			if a.waitTicks++; a.waitTicks >= a.Senses.SearchTicks {
				a.setState(AlertReturning)
			}
		}
	case AlertReturning:
		if a.sensed {
			a.setState(AlertNoticing)
		} else if a.arrived {
			a.setState(AlertIdle)
		}
	}
}

// alert puts the monster on the player's trail at (x, y) without it having
// sensed anything itself: a pack member passing on what it knows.
func (a *Awareness) alert(x, y int) {
	a.LastKnownX, a.LastKnownY = x, y
	if a.State != AlertEngaged {
		a.setState(AlertEngaged)
	}
	a.lostTicks = 0
}

// packAlertRange is how far, in tiles between body centres, a monster's call
// carries to others that have a clear line to it.
const packAlertRange = 7.0

// SpreadAlerts lets every monster that has just engaged (it saw the player, or
// was hit) put the others in sight of it on the same trail, so picking off one
// member of a room from beyond its sight brings the room. A monster alerted
// this way does not call out in turn, so an alert does not chain across the
// floor. Bosses and echoes neither call nor answer. Call once per tick after
// the monsters have updated; it allocates nothing.
func SpreadAlerts(monsters []*Monster, level *levels.Level) {
	for _, m := range monsters {
		if m == nil || !m.Awareness.callOut {
			continue
		}
		m.Awareness.callOut = false
		if m.IsDead {
			continue
		}
		from := m.Pos().BodyCenter()
		for _, o := range monsters {
			if o == nil || o == m || o.IsDead || !o.Awareness.ready || !o.telegraphs() || o.Awareness.State == AlertEngaged {
				continue
			}
			to := o.Pos().BodyCenter()
			if from.DistTo(to) > packAlertRange || !LineClear(level, from.TileX(), from.TileY(), to.TileX(), to.TileY()) {
				continue
			}
			o.Awareness.alert(m.Awareness.LastKnownX, m.Awareness.LastKnownY)
		}
	}
}

// hasContact reports whether the monster is engaged and sensing the player
// right now, as opposed to chasing a memory.
func (m *Monster) hasContact() bool {
	return !m.IsDead && m.Awareness.State == AlertEngaged && m.Awareness.sensed
}

// hasLineTo reports whether a straight line from the monster's body to the
// player's is clear.
func (m *Monster) hasLineTo(p *Player, level *levels.Level) bool {
	from, to := m.Pos().BodyCenter(), p.Pos().BodyCenter()
	return LineClear(level, from.TileX(), from.TileY(), to.TileX(), to.TileY())
}

// alertRoutine runs the parts of the alert cycle every behaviour shares:
// standing and staring while noticing, walking to the last known tile and
// looking around while searching, and walking home while returning. It
// reports whether it handled this tick; when it returns false the monster is
// idle or engaged and the behaviour's own routine runs.
func (m *Monster) alertRoutine(level *levels.Level) bool {
	a := &m.Awareness
	switch a.State {
	case AlertNoticing:
		m.faceTile(a.LastKnownX, a.LastKnownY)
		return true
	case AlertSearching:
		if !a.arrived {
			a.arrived = m.stepToward(a.LastKnownX, a.LastKnownY, false, level)
		} else if a.StateTicks%30 == 0 {
			m.LeftFacing = !m.LeftFacing
		}
		return true
	case AlertReturning:
		if !a.arrived {
			a.arrived = m.stepToward(a.HomeX, a.HomeY, false, level)
		}
		return true
	}
	return false
}

// chaseLastKnown closes on the tile the player was last sensed on.
func (m *Monster) chaseLastKnown(level *levels.Level) {
	m.stepToward(m.Awareness.LastKnownX, m.Awareness.LastKnownY, true, level)
}

// telegraphs reports whether this monster runs the awareness and attack state
// machines. Bosses keep their scripted kits and echoes replay a recording, so
// both stay on the older path.
func (m *Monster) telegraphs() bool {
	if m.IsEcho || m.Role == "boss" {
		return false
	}
	_, isBoss := m.Behavior.(*BossBehavior)
	return !isBoss
}
