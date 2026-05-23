package runner

import (
	"fmt"
	"log"

	"github.com/shin/autologin/internal/config"
	"github.com/shin/autologin/internal/wow"
)

// Run walks every account → server → character. WoW is restarted only when switching accounts.
func Run(cfg *config.Config, client wow.Client) error {
	total := cfg.TotalCharacters()
	if total == 0 {
		return fmt.Errorf("no characters in config")
	}

	done := 0
	for ai, acc := range cfg.Accounts {
		log.Printf("account [%d/%d] %s: starting client", ai+1, len(cfg.Accounts), acc.Username)
		if err := runAccount(cfg, client, acc, &done, total); err != nil {
			return fmt.Errorf("account %q: %w", acc.Username, err)
		}
	}
	return nil
}

func runAccount(cfg *config.Config, client wow.Client, acc config.Account, done *int, total int) error {
	_ = client.Close()
	if err := client.Launch(cfg.WowExe); err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	timing := cfg.Timing
	if err := client.WaitForWindow(cfg.WindowTitle, timing.AfterLaunch()); err != nil {
		return err
	}
	if err := client.Login(acc.Username, acc.Password, timing); err != nil {
		return err
	}

	for _, srv := range acc.Servers {
		if len(srv.Characters) == 0 {
			log.Printf("account=%s server=%q: no characters, skipping realm", acc.Username, srv.Name)
			continue
		}
		for ci, char := range srv.Characters {
			*done++
			log.Printf("[%d/%d] account=%s server=%q character=%q",
				*done, total, acc.Username, srv.Name, char.Name)

			var err error
			if ci == 0 {
				err = client.SelectRealmAndCharacter(srv, char, cfg.UI, timing)
			} else {
				err = client.SelectCharacter(char, timing)
			}
			if err != nil {
				return fmt.Errorf("server %q character %q: %w", srv.Name, char.Name, err)
			}
			if char.LogoutTimeSec > 0 {
				log.Printf("character %q: logouttime %ds after /logout, before after_logout_sec", char.Name, char.LogoutTimeSec)
			}
			if err := client.Logout(char, timing); err != nil {
				return err
			}
		}
	}
	return nil
}
