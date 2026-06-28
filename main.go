package main

import (
	"fmt"
	"os"
	"time"
)

// 12-color gradient (ANSI 256-color palette) - 12 second cycle
var gradientColors = []int{196, 202, 208, 214, 220, 226, 190, 154, 87, 63, 57, 93}

const (
	DEBUG = true // デバッグモード：true で詳細情報表示

	// Visual dimensions: w18 h32 (2x of w9 h16)
	innerWidth  = 18
	innerHeight = 16

	// Timing: 50ms/frame, 20 frames = 1 second to reach bottom
	frameRate  = 50 * time.Millisecond
	numFrames  = 20 // 1 秒間のフレーム数
	acceleration = 0.0714 // 20 フレームで 15 行移動する加速度
)

func main() {
	// Box-drawing characters
	topLeft := "┌"
	topRight := "┐"
	bottomLeft := "└"
	bottomRight := "┘"
	horizontal := "─"
	vertical := "│"

	// Clear screen and hide cursor
	fmt.Print("\033[2J\033[?25l")
	defer fmt.Print("\033[?25h")

	// State variables
	fallPos := -1.0
	velocity := 0.0
	var frozenTime string
	var colorIdx int
	var lastSpawnSecond int = -1
	var frameNum int = 0

	if DEBUG {
		fmt.Println("=== DEBUG MODE ===")
		fmt.Printf("Frame rate: %v\n", frameRate)
		fmt.Printf("Frames to bottom: %d\n", numFrames)
		fmt.Printf("Acceleration: %f\n", acceleration)
		fmt.Printf("Inner height: %d rows\n", innerHeight)
		fmt.Println("==================")
		time.Sleep(1 * time.Second)
	}

	for {
		now := time.Now()
		currentSecond := now.Second()

		// Spawn new time exactly once per second (on second boundary)
		if currentSecond != lastSpawnSecond {
			frozenTime = fmt.Sprintf("%02d:%02d:%02d", now.Hour(), now.Minute(), now.Second())
			colorIdx = (currentSecond / 12) % 12 // 12-second cycle
			fallPos = 0
			velocity = 0
			frameNum = 0
			lastSpawnSecond = currentSecond

			if DEBUG {
				fmt.Printf("\n[SPAWN] Second=%d, Time=%s, ColorIdx=%d\n", currentSecond, frozenTime, colorIdx)
			}
		}

		// Apply acceleration
		velocity += acceleration
		fallPos += velocity
		frameNum++

		// When reaches bottom, keep it there until next second spawns
		if fallPos >= float64(innerHeight-1) {
			fallPos = float64(innerHeight - 1) // Stop at bottom row
		}

		// Get color code
		colorCode := gradientColors[colorIdx]

		// Draw frame
		fmt.Print("\033[H")

		// Draw debug info header
		if DEBUG {
			fmt.Printf("\033[2J\033[H")
			fmt.Printf("Frame:%02d Pos:%5.2f Vel:%5.3f Second:%02d ColorIdx:%d Time:%s\n",
				frameNum, fallPos, velocity, currentSecond, colorIdx, frozenTime)
			fmt.Println("===============================================")
		} else {
			fmt.Print("\033[H")
		}

		// Top border
		fmt.Print(topLeft)
		for i := 0; i < innerWidth; i++ {
			fmt.Print(horizontal)
		}
		fmt.Println(topRight)

		// Middle rows
		for row := 0; row < innerHeight; row++ {
			fmt.Print(vertical)
			for col := 0; col < innerWidth; col++ {
				// Center the 8-char time (HH:MM:SS) in the 18-width frame
				startCol := (innerWidth - 8) / 2
				if row == int(fallPos) && col >= startCol && col < startCol+8 {
					charIdx := col - startCol
					if charIdx < len(frozenTime) {
						fmt.Printf("\033[38;5;%dm%c\033[0m", colorCode, frozenTime[charIdx])
					} else {
						fmt.Print(" ")
					}
				} else {
					fmt.Print(" ")
				}
			}
			// Show position marker on each row in debug mode
			if DEBUG {
				if row == int(fallPos) {
					fmt.Printf(" ◀ POS")
				} else {
					fmt.Printf(" %2d", row)
				}
			}
			fmt.Println(vertical)
		}

		// Bottom border
		fmt.Print(bottomLeft)
		for i := 0; i < innerWidth; i++ {
			fmt.Print(horizontal)
		}
		fmt.Println(bottomRight)

		if DEBUG && frameNum >= numFrames {
			fmt.Printf("[REACHED BOTTOM] Frame=%d, Pos=%.2f\n", frameNum, fallPos)
		}

		// Sleep until next frame
		time.Sleep(frameRate)
	}

	os.Exit(0)
}
