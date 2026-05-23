package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/shin/autologin/internal/config"
	"github.com/shin/autologin/internal/coordrec"
	"github.com/shin/autologin/internal/runner"
	"github.com/shin/autologin/internal/wow"
)

// Set at link time: make windows (see Makefile VERSION ldflag).
var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags)
	os.Exit(run())
}

func run() int {
	configFlag := flag.String("config", "config.json", "path to config.json (relative paths are resolved next to autologin.exe)")
	dryRun := flag.Bool("dry-run", false, "print planned login runs without launching WoW")
	validate := flag.Bool("validate", false, "load and validate config.json, then exit")
	coordMode := flag.Bool("coord", false, "record click coordinates to coords.txt (launches WoW and logs in)")
	coordsMode := flag.Bool("coords", false, "alias for -coord")
	coordOut := flag.String("coord-out", "coords.txt", "output file for -coord mode (relative to autologin.exe)")
	showVersion := flag.Bool("version", false, "print build version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return 0
	}

	recordCoords := *coordMode || *coordsMode

	configPath, err := resolveConfigPath(*configFlag)
	if err != nil {
		exitErr("config path: %v", err)
	}
	log.Printf("using config: %s", configPath)

	cfg, loadErr := func() (*config.Config, error) {
		if recordCoords {
			return config.LoadCoord(configPath)
		}
		return config.Load(configPath)
	}()
	if loadErr != nil {
		exitErr("config: %v", loadErr)
	}
	log.Printf("wow_exe: %s", cfg.WowExe)
	log.Printf("accounts: %d", len(cfg.Accounts))

	if recordCoords {
		outPath := *coordOut
		if !filepath.IsAbs(outPath) {
			if exe, e := os.Executable(); e == nil {
				outPath = filepath.Join(filepath.Dir(exe), outPath)
			}
		}
		if err := coordrec.Run(cfg, outPath); err != nil {
			exitErr("coord: %v", err)
		}
		pauseBeforeExit()
		return 0
	}

	if *validate {
		log.Println("config OK")
		return 0
	}

	if *dryRun {
		log.Println("dry-run: would process the following targets:")
		for i, t := range flattenPreview(cfg) {
			log.Printf("  %d. %s @ %q → %q (slot %d)", i+1, t.AccountUsername, t.ServerName, t.CharacterName, t.CharacterIndex)
		}
		return 0
	}

	client := wow.NewClient()
	if err := runner.Run(cfg, client); err != nil {
		exitErr("run: %v", err)
	}
	log.Println("done")
	return 0
}

func resolveConfigPath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return path, nil
	}
	return filepath.Join(filepath.Dir(exe), path), nil
}

func exitErr(format string, args ...any) {
	log.Printf(format, args...)
	fmt.Fprintln(os.Stderr, "autologin failed — see message above")
	pauseBeforeExit()
	os.Exit(1)
}

func flattenPreview(cfg *config.Config) []struct {
	AccountUsername string
	ServerName      string
	CharacterName   string
	CharacterIndex  int
} {
	var out []struct {
		AccountUsername string
		ServerName      string
		CharacterName   string
		CharacterIndex  int
	}
	for _, acc := range cfg.Accounts {
		for _, srv := range acc.Servers {
			for _, ch := range srv.Characters {
				out = append(out, struct {
					AccountUsername string
					ServerName      string
					CharacterName   string
					CharacterIndex  int
				}{acc.Username, srv.Name, ch.Name, 0})
			}
		}
	}
	return out
}
