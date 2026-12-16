// Package sound provides synthesized audio effects for Starblast.
// It is entirely optional — call Init to enable; all Play calls are no-ops
// if Init was never called or failed.
package sound

import (
	"math"
	"math/rand"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

const sampleRate beep.SampleRate = 44100

var active bool

type ID int

const (
	Laser ID = iota
	Explosion
	PlayerHit
	WaveClear
	GameOver
	PowerupPickup
)

// Init opens the audio device. Call once at startup with -sound flag.
func Init() error {
	if err := speaker.Init(sampleRate, sampleRate.N(time.Second/20)); err != nil {
		return err
	}
	active = true
	return nil
}

// Close releases the audio device.
func Close() {
	if active {
		speaker.Close()
		active = false
	}
}

// Play queues a sound effect asynchronously. Safe to call from any goroutine.
func Play(id ID) {
	if !active {
		return
	}
	var s beep.Streamer
	switch id {
	case Laser:
		s = limit(sine(880, 0.055, 0.25), 0.4)
	case Explosion:
		s = limit(noiseBurst(0.18, 0.55), 0.6)
	case PlayerHit:
		s = limit(sweep(600, 200, 0.18, 0.6), 0.7)
	case WaveClear:
		s = arpeggio([]float64{523, 659, 784, 1047}, 0.08, 0.35)
	case GameOver:
		s = arpeggio([]float64{784, 659, 523, 392, 261}, 0.14, 0.5)
	case PowerupPickup:
		s = arpeggio([]float64{523, 659, 784}, 0.07, 0.35)
	}
	if s != nil {
		speaker.Play(s)
	}
}

// ---------- synthesisers ----------

// sine generates a sine wave at freq Hz for dur seconds at given amplitude.
func sine(freq, dur, amp float64) beep.Streamer {
	total := int(float64(sampleRate) * dur)
	return &funcStreamer{
		total: total,
		fn: func(i int) float64 {
			t := float64(i) / float64(sampleRate)
			env := 1 - float64(i)/float64(total) // linear decay
			return amp * env * math.Sin(2*math.Pi*freq*t)
		},
	}
}

// sweep generates a tone that glides from startFreq to endFreq over dur seconds.
func sweep(startFreq, endFreq, dur, amp float64) beep.Streamer {
	total := int(float64(sampleRate) * dur)
	return &funcStreamer{
		total: total,
		fn: func(i int) float64 {
			t := float64(i) / float64(sampleRate)
			frac := float64(i) / float64(total)
			freq := startFreq + (endFreq-startFreq)*frac
			env := 1 - frac
			return amp * env * math.Sin(2*math.Pi*freq*t)
		},
	}
}

// noiseBurst generates white noise with exponential decay.
func noiseBurst(dur, amp float64) beep.Streamer {
	total := int(float64(sampleRate) * dur)
	return &funcStreamer{
		total: total,
		fn: func(i int) float64 {
			env := math.Exp(-5 * float64(i) / float64(total))
			return amp * env * (rand.Float64()*2 - 1)
		},
	}
}

// arpeggio plays a sequence of notes, each noteLen seconds.
func arpeggio(freqs []float64, noteLen, amp float64) beep.Streamer {
	var parts []beep.Streamer
	for _, f := range freqs {
		parts = append(parts, sine(f, noteLen, amp))
	}
	return beep.Seq(parts...)
}

// limit scales amplitude to never exceed peak.
func limit(s beep.Streamer, peak float64) beep.Streamer {
	return beep.Take(math.MaxInt, &limitStreamer{s: s, peak: peak})
}

// ---------- low-level helpers ----------

type funcStreamer struct {
	pos, total int
	fn         func(i int) float64
}

func (f *funcStreamer) Stream(samples [][2]float64) (n int, ok bool) {
	for i := range samples {
		if f.pos >= f.total {
			return i, false
		}
		v := f.fn(f.pos)
		samples[i][0] = v
		samples[i][1] = v
		f.pos++
	}
	return len(samples), true
}
func (f *funcStreamer) Err() error { return nil }

type limitStreamer struct {
	s    beep.Streamer
	peak float64
}

func (l *limitStreamer) Stream(samples [][2]float64) (n int, ok bool) {
	n, ok = l.s.Stream(samples)
	for i := range samples[:n] {
		if samples[i][0] > l.peak {
			samples[i][0] = l.peak
		} else if samples[i][0] < -l.peak {
			samples[i][0] = -l.peak
		}
		if samples[i][1] > l.peak {
			samples[i][1] = l.peak
		} else if samples[i][1] < -l.peak {
			samples[i][1] = -l.peak
		}
	}
	return n, ok
}
func (l *limitStreamer) Err() error { return l.s.Err() }
