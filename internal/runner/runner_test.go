package runner

import (
	"testing"
	"time"

	"github.com/shin/autologin/internal/config"
	"github.com/shin/autologin/internal/wow"
)

type fakeClient struct {
	steps []string
}

func (f *fakeClient) Launch(string) error {
	f.steps = append(f.steps, "launch")
	return nil
}
func (f *fakeClient) WaitForWindow(string, time.Duration) error {
	f.steps = append(f.steps, "window")
	return nil
}
func (f *fakeClient) Login(string, string, config.Timing) error {
	f.steps = append(f.steps, "login")
	return nil
}
func (f *fakeClient) PressEnter(config.Timing) error {
	f.steps = append(f.steps, "enter")
	return nil
}
func (f *fakeClient) SelectRealmAndCharacter(srv config.Server, char config.Character, ui config.UI, timing config.Timing) error {
	_ = srv
	_ = char
	_ = ui
	f.steps = append(f.steps, "realm_and_char")
	return f.AfterEnterWorld(timing)
}
func (f *fakeClient) SelectCharacter(char config.Character, timing config.Timing) error {
	f.steps = append(f.steps, "character")
	return f.AfterEnterWorld(timing)
}
func (f *fakeClient) AfterEnterWorld(timing config.Timing) error {
	f.steps = append(f.steps, "in_game")
	return nil
}
func (f *fakeClient) Logout(char config.Character, timing config.Timing) error {
	f.steps = append(f.steps, "logout")
	return nil
}
func (f *fakeClient) CaptureCursorClient() (int, int, error) {
	return 100, 200, nil
}
func (f *fakeClient) Close() error {
	f.steps = append(f.steps, "close")
	return nil
}

func testUI() config.UI {
	return config.UI{ChangeRealmClientX: 1, ChangeRealmClientY: 1}
}

func testChar(name string) config.Character {
	return config.Character{Name: name, ClickX: 1, ClickY: 1}
}

func TestRunSingleServer(t *testing.T) {
	cfg := &config.Config{
		WowExe: "C:\\Wow.exe",
		UI:     testUI(),
		Accounts: []config.Account{
			{
				Username: "u",
				Password: "p",
				Servers: []config.Server{{
					Name: "R", RealmClickX: 1, RealmClickY: 1,
					Characters: []config.Character{testChar("Main")},
				}},
			},
		},
	}
	fc := &fakeClient{}
	if err := Run(cfg, fc); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"close", "launch", "window", "login",
		"realm_and_char", "in_game", "logout", "close",
	}
	assertSteps(t, fc.steps, want)
}

func TestRunSkipEmptyRealm(t *testing.T) {
	cfg := &config.Config{
		WowExe: "C:\\Wow.exe",
		UI:     testUI(),
		Accounts: []config.Account{
			{
				Username: "u",
				Password: "p",
				Servers: []config.Server{
					{Name: "WithChars", RealmClickX: 1, RealmClickY: 1, Characters: []config.Character{testChar("A1")}},
					{Name: "Empty", RealmClickX: 2, RealmClickY: 2, Characters: nil},
					{Name: "AlsoEmpty", RealmClickX: 3, RealmClickY: 3, Characters: []config.Character{}},
				},
			},
		},
	}
	fc := &fakeClient{}
	if err := Run(cfg, fc); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"close", "launch", "window", "login",
		"realm_and_char", "in_game", "logout", "close",
	}
	assertSteps(t, fc.steps, want)
	if count(fc.steps, "realm_and_char") != 1 {
		t.Fatalf("expected one realm login, got %v", fc.steps)
	}
}

func TestRunMultipleServersOneLaunch(t *testing.T) {
	cfg := &config.Config{
		WowExe: "C:\\Wow.exe",
		UI:     testUI(),
		Accounts: []config.Account{
			{
				Username: "u",
				Password: "p",
				Servers: []config.Server{
					{Name: "A", RealmClickX: 1, RealmClickY: 1, Characters: []config.Character{testChar("A1")}},
					{Name: "B", RealmClickX: 1, RealmClickY: 1, Characters: []config.Character{testChar("B1")}},
				},
			},
		},
	}
	fc := &fakeClient{}
	if err := Run(cfg, fc); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"close", "launch", "window", "login",
		"realm_and_char", "in_game", "logout",
		"realm_and_char", "in_game", "logout", "close",
	}
	assertSteps(t, fc.steps, want)
	if count(fc.steps, "launch") != 1 {
		t.Fatalf("expected one launch, got %v", fc.steps)
	}
}

func TestRunTwoCharactersSameServer(t *testing.T) {
	cfg := &config.Config{
		WowExe: "C:\\Wow.exe",
		UI:     testUI(),
		Accounts: []config.Account{
			{
				Username: "u",
				Password: "p",
				Servers: []config.Server{{
					Name: "R", RealmClickX: 1, RealmClickY: 1,
					Characters: []config.Character{testChar("C1"), testChar("C2")},
				}},
			},
		},
	}
	fc := &fakeClient{}
	if err := Run(cfg, fc); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"close", "launch", "window", "login",
		"realm_and_char", "in_game", "logout",
		"character", "in_game", "logout", "close",
	}
	assertSteps(t, fc.steps, want)
}

func assertSteps(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("steps: got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("step[%d]: got %q want %q (full: %v)", i, got[i], want[i], got)
		}
	}
}

func count(steps []string, name string) int {
	n := 0
	for _, s := range steps {
		if s == name {
			n++
		}
	}
	return n
}

var _ wow.Client = (*fakeClient)(nil)
