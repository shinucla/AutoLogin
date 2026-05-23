//go:build windows

package coordrec

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/shin/autologin/internal/config"
	"github.com/shin/autologin/internal/wow"
)

func runPlatform(cfg *config.Config, outputPath string, waitSec, realmSlots, charSlots int) error {
	acc := cfg.FirstAccount()
	client := wow.NewClient()

	log.Println("coord mode: launching WoW and logging in (first account from config)")
	if err := client.Launch(cfg.WowExe); err != nil {
		return err
	}

	timing := cfg.Timing
	if err := client.WaitForWindow(cfg.WindowTitle, timing.AfterLaunch()); err != nil {
		_ = client.Close()
		return err
	}
	if err := client.Login(acc.Username, acc.Password, timing); err != nil {
		_ = client.Close()
		return err
	}

	var coords Coords

	x, y, err := captureAfterPrompt(client, waitSec, "Change Realm button")
	if err != nil {
		_ = client.Close()
		return err
	}
	coords.ChangeRealmX, coords.ChangeRealmY = x, y
	log.Printf("Change Realm recorded: x=%d y=%d", x, y)

	coords.RealmSelection = make([]Point, 0, realmSlots)
	for i := 1; i <= realmSlots; i++ {
		x, y, err := captureAfterPrompt(client, waitSec, fmt.Sprintf("realm selection %d/%d", i, realmSlots))
		if err != nil {
			_ = client.Close()
			return fmt.Errorf("realm %d: %w", i, err)
		}
		coords.RealmSelection = append(coords.RealmSelection, Point{X: x, Y: y})
		log.Printf("Realm %d recorded: x=%d y=%d", i, x, y)
	}

	coords.Characters = make([]Point, 0, charSlots)
	for i := 1; i <= charSlots; i++ {
		x, y, err := captureAfterPrompt(client, waitSec, fmt.Sprintf("character selection %d/%d", i, charSlots))
		if err != nil {
			_ = client.Close()
			return fmt.Errorf("character %d: %w", i, err)
		}
		coords.Characters = append(coords.Characters, Point{X: x, Y: y})
		log.Printf("Character %d recorded: x=%d y=%d", i, x, y)
	}

	text := FormatTXT(coords, time.Now())
	if err := os.WriteFile(outputPath, []byte(text), 0644); err != nil {
		_ = client.Close()
		return fmt.Errorf("write %s: %w", outputPath, err)
	}
	log.Printf("Wrote coordinates to %s", outputPath)
	log.Println("Coord recording complete (WoW left running).")
	return nil
}

func captureAfterPrompt(client wow.Client, waitSec int, label string) (int, int, error) {
	log.Printf("Recording %s — hover the target. Capturing in %d seconds...", label, waitSec)
	countdown(waitSec)
	x, y, err := client.CaptureCursorClient()
	if err != nil {
		return 0, 0, err
	}
	return x, y, nil
}

func countdown(sec int) {
	for i := sec; i > 0; i-- {
		log.Printf("  %d...", i)
		time.Sleep(1 * time.Second)
	}
}
