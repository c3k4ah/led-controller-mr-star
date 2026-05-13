package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"led_controller/pkg/audio"
	"led_controller/pkg/ble"
	"led_controller/pkg/fx"
	"led_controller/pkg/screen"
)

func main() {
	mode := flag.String("mode", "audio", "Capture mode: 'audio' or 'screen'")
	displayIdx := flag.Int("display", 0, "Display index for screen mode")
	flag.Parse()

	// 1. Initialize BLE Controller
	controller := ble.NewController()
	if err := controller.Connect(); err != nil {
		log.Fatalf("Failed to connect to LED: %v", err)
	}
	defer controller.Disconnect()

	visuals := fx.NewVisuals()

	// 3. Orchestration
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()

	if *mode == "audio" {
		runAudioMode(controller, visuals, ticker, sigChan)
	} else {
		runScreenMode(controller, visuals, *displayIdx, ticker, sigChan)
	}
}

func runAudioMode(controller *ble.LEDController, visuals *fx.Visuals, ticker *time.Ticker, sigChan chan os.Signal) {
	dataChan := make(chan audio.AnalysisResult, 2)
	audioEngine, err := audio.NewEngine(func(result audio.AnalysisResult) {
		select {
		case dataChan <- result:
		default:
		}
	})
	if err != nil {
		log.Fatalf("Failed to initialize audio engine: %v", err)
	}
	defer audioEngine.Stop()
	audioEngine.Start()

	fmt.Println("Audio mode active. Reacting to music...")
	var lastResult audio.AnalysisResult

	for {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down audio mode...")
			return
		case res := <-dataChan:
			lastResult = res
		case <-ticker.C:
			if lastResult.Bands == nil {
				continue
			}
			h, s, v := visuals.Update(lastResult.Bands, lastResult.Chroma, lastResult.Onsets, lastResult.Gain)
			if v > 0.001 {
				fmt.Printf("\r[AUDIO] H:%.2f S:%.2f V:%.2f    ", h, s, v)
				controller.SetHSV(h, s, v)
			} else {
				controller.SetHSV(h, s, 0)
			}
		}
	}
}

func runScreenMode(controller *ble.LEDController, visuals *fx.Visuals, displayIdx int, ticker *time.Ticker, sigChan chan os.Signal) {
	dataChan := make(chan screen.ColorResult, 2)
	screenEngine, err := screen.NewEngine(displayIdx, func(res screen.ColorResult) {
		select {
		case dataChan <- res:
		default:
		}
	})
	if err != nil {
		log.Fatalf("Failed to initialize screen engine: %v", err)
	}
	if screenEngine == nil {
		log.Fatal("No display found for screen mode")
	}

	screenEngine.Start()
	defer screenEngine.Stop()

	fmt.Println("Screen mode active. Reacting to display colors...")
	var lastColor screen.ColorResult

	for {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down screen mode...")
			return
		case col := <-dataChan:
			lastColor = col
		case <-ticker.C:
			h, s, v := visuals.UpdateFromColor(lastColor.R, lastColor.G, lastColor.B)
			fmt.Printf("\r[SCREEN] R:%.2f G:%.2f B:%.2f -> H:%.2f S:%.2f V:%.2f    ", lastColor.R, lastColor.G, lastColor.B, h, s, v)
			controller.SetHSV(h, s, v)
		}
	}
}
