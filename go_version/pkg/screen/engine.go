package screen

import (
	"fmt"
	"image"
	"time"

	"github.com/kbinani/screenshot"
)

type ColorResult struct {
	R, G, B float64 // 0.0 - 1.0
}

type Engine struct {
	Bounds image.Rectangle
	OnData func(result ColorResult)
	stop   chan struct{}
}

func NewEngine(displayIndex int, callback func(result ColorResult)) (*Engine, error) {
	n := screenshot.NumActiveDisplays()
	if displayIndex < 0 || displayIndex >= n {
		return nil, fmt.Errorf("invalid display index: %d (found %d displays)", displayIndex, n)
	}
	
	bounds := screenshot.GetDisplayBounds(displayIndex)
	
	return &Engine{
		Bounds: bounds,
		OnData: callback,
		stop:   make(chan struct{}),
	}, nil
}

func (e *Engine) Start() {
	ticker := time.NewTicker(25 * time.Millisecond) // 40 FPS for ultra-low latency
	go func() {
		for {
			select {
			case <-ticker.C:
				img, err := screenshot.CaptureRect(e.Bounds)
				if err != nil {
					continue
				}
				
				// Sample colors even faster
				r, g, b := sampleDominantColor(img)
				e.OnData(ColorResult{R: r, G: g, B: b})
			case <-e.stop:
				ticker.Stop()
				return
			}
		}
	}()
}

func (e *Engine) Stop() {
	close(e.stop)
}

func sampleDominantColor(img *image.RGBA) (float64, float64, float64) {
	var totalR, totalG, totalB uint64
	var count uint64

	// Increase step to 40 for faster processing of large screens
	step := 40 
	bounds := img.Bounds()
	
	for y := bounds.Min.Y; y < bounds.Max.Y; y += step {
		for x := bounds.Min.X; x < bounds.Max.X; x += step {
			i := img.PixOffset(x, y)
			totalR += uint64(img.Pix[i])
			totalG += uint64(img.Pix[i+1])
			totalB += uint64(img.Pix[i+2])
			count++
		}
	}

	if count == 0 {
		return 0, 0, 0
	}

	return float64(totalR/count) / 255.0, float64(totalG/count) / 255.0, float64(totalB/count) / 255.0
}
