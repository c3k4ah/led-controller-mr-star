package fx

import (
	"math"
)

const (
	ModeAmbient = iota
	ModeMelodic
	ModeRhythmic
	ModeIntense
)

type Visuals struct {
	Hue        float64
	Saturation float64
	Brightness float64
	
	// State Machine
	CurrentMode    int
	EnergyLevel    float64
	PaletteBase    float64
	PaletteShift   float64
	
	// Melodic Tracking
	PrevNoteIdx    int
	NoteStability  float64
}

func NewVisuals() *Visuals {
	return &Visuals{
		Saturation: 1.0,
		Brightness: 0.0,
		PrevNoteIdx: -1,
	}
}

// Update calculates the next LED state based on audio metrics
// bands: [Sub, Kick, Snare, Vocal, Treble]
// chroma: [C, C#, D, D#, E, F, F#, G, G#, A, A#, B]
func (v *Visuals) Update(bands, chroma []float64, onsets []bool, gain float64) (h, s, b float64) {
	if len(bands) < 5 || len(chroma) < 12 { return v.Hue, v.Saturation, v.Brightness }

	sub, kick, snare, vocal, treble := bands[0], bands[1], bands[2], bands[3], bands[4]
	isOnset := len(onsets) > 0 && onsets[0]

	// 1. Piano-Optimized Energy & ADSR
	instantEnergy := (sub*0.8 + kick*0.6 + snare*1.0 + vocal*0.7 + treble*0.4)
	v.EnergyLevel = v.EnergyLevel*0.95 + instantEnergy*0.05
	
	// Only drift palette if there's actual energy
	if v.EnergyLevel > 0.02 {
		v.PaletteBase = math.Mod(v.PaletteBase + 0.0001 + (v.EnergyLevel * 0.001), 1.0)
	}
	
	// Mode Selection
	if v.EnergyLevel > 0.7 {
		v.CurrentMode = ModeIntense
	} else if v.EnergyLevel > 0.1 {
		v.CurrentMode = ModeMelodic
	} else {
		v.CurrentMode = ModeAmbient
	}

	// 2. Piano Brightness Envelope (ADSR)
	targetB := math.Min(1.0, instantEnergy*2.5)
	
	// High-performance Silence Cut
	if isSilent(bands) || v.EnergyLevel < 0.01 {
		targetB = 0
		v.Brightness *= 0.5 // Sharp drop on silence
	} else {
		attack := 0.8 
		decay := 0.05 // Slightly faster decay for less "afterglow"
		if targetB > v.Brightness {
			v.Brightness = v.Brightness*(1-attack) + targetB*attack
		} else {
			v.Brightness = v.Brightness*(1-decay) + targetB*decay
		}
	}

	// 3. Harmonic Color Mapping (Chroma)
	maxVal := 0.0
	noteIdx := -1
	for i, val := range chroma {
		if val > maxVal {
			maxVal = val
			noteIdx = i
		}
	}

	var targetHue float64
	v.Saturation = 1.0

	// Note-to-Color associations
	noteHues := []float64{0.0, 0.45, 0.08, 0.55, 0.16, 0.66, 0.25, 0.04, 0.75, 0.33, 0.85, 0.50}

	if noteIdx != -1 && maxVal > 0.15 {
		// Stability tracking to prevent flickering between notes
		if noteIdx == v.PrevNoteIdx {
			v.NoteStability = math.Min(1.0, v.NoteStability + 0.2)
		} else {
			v.NoteStability = 0.0
			v.PrevNoteIdx = noteIdx
		}

		noteHue := noteHues[noteIdx]
		targetHue = math.Mod(v.PaletteBase + noteHue, 1.0)
	} else {
		totalE := sub + kick + snare + vocal + treble + 0.001
		centroid := (sub*0.0 + kick*0.2 + snare*0.4 + vocal*0.7 + treble*1.0) / totalE
		targetHue = math.Mod(v.PaletteBase + centroid*0.3, 1.0)
	}

	// 4. Ultra-Smooth Hue Transitions
	// We use a lower smoothing factor unless it's a very confident new note
	hueStep := 0.05 
	if isOnset && v.NoteStability > 0.3 {
		hueStep = 0.2 // Quicker but still smooth snap
	}
	
	diff := targetHue - v.Hue
	if diff > 0.5 { diff -= 1.0 } else if diff < -0.5 { diff += 1.0 }
	v.Hue = math.Mod(v.Hue + diff*hueStep + 1.0, 1.0)

	return v.Hue, v.Saturation, v.Brightness
}

// UpdateFromColor calculates LED state based on raw RGB input (Screen Mode)
func (v *Visuals) UpdateFromColor(r, g, b float64) (h, s, val float64) {
	targetH, targetS, targetV := rgbToHsv(r, g, b)

	// Boost saturation and brightness for Ambilight effect
	targetS = math.Min(1.0, targetS*1.4)
	targetV = math.Min(1.0, targetV*1.1)

	// Temporal smoothing - Higher values = lower latency
	hueStep := 0.3
	if targetS > 0.1 { 
		diff := targetH - v.Hue
		if diff > 0.5 { diff -= 1.0 } else if diff < -0.5 { diff += 1.0 }
		v.Hue = math.Mod(v.Hue + diff*hueStep + 1.0, 1.0)
	}

	// Faster smoothing
	v.Saturation = v.Saturation*0.7 + targetS*0.3
	v.Brightness = v.Brightness*0.6 + targetV*0.4

	return v.Hue, v.Saturation, v.Brightness
}

func rgbToHsv(r, g, b float64) (h, s, v float64) {
	min := math.Min(math.Min(r, g), b)
	max := math.Max(math.Max(r, g), b)
	delta := max - min

	v = max
	if max == 0 || delta == 0 {
		return 0, 0, v
	}
	s = delta / max

	if r == max {
		h = (g - b) / delta
	} else if g == max {
		h = 2 + (b-r)/delta
	} else {
		h = 4 + (r-g)/delta
	}

	h /= 6
	if h < 0 {
		h += 1.0
	}

	return h, s, v
}

func isSilent(bands []float64) bool {
	sum := 0.0
	for _, b := range bands { sum += b }
	return sum < 0.01
}
