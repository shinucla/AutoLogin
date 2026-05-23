//go:build !windows

package wow

import (
	"errors"
	"time"

	"github.com/shin/autologin/internal/config"
)

type stubClient struct{}

func NewClient() Client { return stubClient{} }

func (stubClient) Launch(string) error {
	return errors.New("wow automation requires Windows; build with: make windows")
}

func (stubClient) WaitForWindow(string, time.Duration) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) Login(string, string, config.Timing) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) PressEnter(config.Timing) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) SelectRealmAndCharacter(config.Server, config.Character, config.UI, config.Timing) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) SelectCharacter(config.Character, config.Timing) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) AfterEnterWorld(config.Timing) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) Logout(config.Character, config.Timing) error {
	return errors.New("wow automation requires Windows")
}

func (stubClient) CaptureCursorClient() (int, int, error) {
	return 0, 0, errors.New("wow automation requires Windows")
}

func (stubClient) Close() error { return nil }
