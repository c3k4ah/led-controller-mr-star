package audio

import (
	"math"
	"math/cmplx"

	"github.com/gen2brain/malgo"
	"github.com/madelynnblue/go-dsp/fft"
)

// AnalysisResult encapsulates all processed audio metrics
type AnalysisResult struct {
	Bands  []float64 // [Sub, Kick, Snare, Vocal, Treble]
	Chroma []float64 // [C, C#, D, D#, E, F, F#, G, G#, A, A#, B]
	Onsets []bool
	Gain   float64
}

type Engine struct {
	context *malgo.AllocatedContext
	device  *malgo.Device
	History []float64
	// OnData passes the refined audio analysis results
	OnData func(result AnalysisResult)

	// Audio state
	prevSpectrum []float64
	gain         float64
}

func NewEngine(callback func(result AnalysisResult)) (*Engine, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}

	return &Engine{
		context: ctx,
		OnData:  callback,
		gain:    1.0,
	}, nil
}

func (e *Engine) Start() error {
	deviceConfig := malgo.DefaultDeviceConfig(malgo.Capture)
	deviceConfig.Capture.Format = malgo.FormatS16
	deviceConfig.Capture.Channels = 1
	deviceConfig.SampleRate = 44100
	deviceConfig.Alsa.NoMMap = 1

	onCapture := func(pSampleback, pSamples []byte, frameCount uint32) {
		samples := make([]float64, frameCount)
		var maxAmp float64
		var rms float64
		for i := 0; i < int(frameCount); i++ {
			sample := int16(pSamples[i*2]) | int16(pSamples[i*2+1])<<8
			fSample := float64(sample) / 32768.0
			samples[i] = fSample
			absS := math.Abs(fSample)
			if absS > maxAmp {
				maxAmp = absS
			}
			rms += fSample * fSample
		}
		rms = math.Sqrt(rms / float64(frameCount))

		// 1. Intelligent Noise Gate & Baseline Awareness
		// If RMS is below threshold, we're in "Silence/Noise" territory
		noiseFloor := 0.002
		isSilence := rms < noiseFloor

		// 2. Automatic Gain Control (AGC) with Silence Awareness
		targetAmp := 0.4
		if !isSilence {
			// Fast adjust if loud, slow if quiet
			rate := 0.01
			if maxAmp > targetAmp*2 {
				rate = 0.05
			}
			e.gain = e.gain* (1-rate) + (targetAmp/maxAmp)*rate
		} else {
			// In silence, slowly reset gain to neutral to avoid amplifying noise
			e.gain = e.gain*0.99 + 1.0*0.01
		}

		// Clamp gain
		if e.gain > 30.0 { e.gain = 30.0 }
		if e.gain < 0.5 { e.gain = 0.5 }

		if len(samples) < 1024 {
			return
		}

		// 3. FFT & Spectral Flux (Rhythm Detection)
		spectrumComplex := fft.FFTReal(samples[:1024])
		spectrum := make([]float64, 512)
		flux := 0.0
		for i := 0; i < 512; i++ {
			// Apply log scaling to magnitude for better dynamic range
			mag := cmplx.Abs(spectrumComplex[i]) * e.gain
			val := math.Max(0, math.Log10(1+mag*10)*0.5)
			spectrum[i] = val
			
			if e.prevSpectrum != nil {
				diff := val - e.prevSpectrum[i]
				if diff > 0 {
					flux += diff
				}
			}
		}
		e.prevSpectrum = spectrum

		// 4. Fine-grained Band Analysis
		bands := make([]float64, 5)
		ranges := [][]int{{1, 2}, {3, 6}, {7, 16}, {17, 60}, {61, 511}}
		for b := 0; b < 5; b++ {
			sum := 0.0
			for i := ranges[b][0]; i <= ranges[b][1]; i++ {
				sum += spectrum[i]
			}
			bands[b] = sum / float64(ranges[b][1]-ranges[b][0]+1)
		}

		// 5. Chroma Analysis (Pitch tracking)
		chroma := make([]float64, 12)
		sampleRate := 44100.0
		for i := 1; i < 512; i++ {
			freq := float64(i) * sampleRate / 1024.0
			if freq < 27.5 || freq > 4186.0 { continue } // Piano range
			
			// Frequency to MIDI note
			midiNote := 12*math.Log2(freq/440.0) + 69
			noteIdx := int(math.Round(midiNote)) % 12
			if noteIdx < 0 { noteIdx += 12 }
			
			chroma[noteIdx] += spectrum[i]
		}

		// 6. Advanced Sync & Onsets
		onsets := []bool{flux > 1.2 && !isSilence}

		// Send structured result
		e.OnData(AnalysisResult{
			Bands:  bands,
			Chroma: chroma,
			Onsets: onsets,
			Gain:   e.gain,
		})
	}

	var err error
	e.device, err = malgo.InitDevice(e.context.Context, deviceConfig, malgo.DeviceCallbacks{
		Data: onCapture,
	})
	if err != nil {
		return err
	}

	return e.device.Start()
}

func (e *Engine) Stop() {
	if e.device != nil {
		e.device.Stop()
		e.device.Uninit()
	}
	if e.context != nil {
		e.context.Uninit()
		e.context.Free()
	}
}
