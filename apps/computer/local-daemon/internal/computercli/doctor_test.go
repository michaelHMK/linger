package computercli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/simplexai-labs/linger/apps/computer/local-daemon/internal/linger/localtools"
)

// Without Chrome, doctor reports the browser tools working in Edge, and
// warns only when neither browser is installed.
func TestDoctorBrowserCheckAcceptsEdgeWithoutChrome(t *testing.T) {
	root := t.TempDir()
	environment := map[string]string{"PROGRAMFILES": root}
	if check := inspectBrowserMode(t.TempDir(), environment, "windows"); check.Status != "warn" {
		t.Fatalf("no browser: %+v", check)
	}
	edge := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
	if err := os.MkdirAll(filepath.Dir(edge), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(edge, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	if check := inspectBrowserMode(t.TempDir(), environment, "windows"); check.Status != "pass" || !strings.Contains(check.Detail, "Microsoft Edge") {
		t.Fatalf("Edge only: %+v", check)
	}
}

func TestDoctorBrowserCheckDetectsUnpackedLingerExtension(t *testing.T) {
	home := t.TempDir()
	chrome := filepath.Join(home, "Applications", "Google Chrome.app", "Contents", "MacOS", "Google Chrome")
	if err := os.MkdirAll(filepath.Dir(chrome), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chrome, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	profileDir := filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "Default")
	if err := os.MkdirAll(profileDir, 0o700); err != nil {
		t.Fatal(err)
	}
	prefs := `{"extensions":{"settings":{"dlcekmdooeiimphejbclfcgfcgdamaee":{"location":4,"state":1,"path":"/tmp/dist"}}}}`
	if err := os.WriteFile(filepath.Join(profileDir, "Preferences"), []byte(prefs), 0o600); err != nil {
		t.Fatal(err)
	}
	check := inspectBrowserMode(home, map[string]string{"HOME": home}, "darwin")
	if check.Status != "pass" || !strings.Contains(check.Detail, "Linger Browser Bridge") || !strings.Contains(check.Detail, "Default") {
		t.Fatalf("unpacked Linger extension check = %+v", check)
	}
}

func TestDoctorBrowserCheckDetectsStoreLingerExtension(t *testing.T) {
	home := t.TempDir()
	chrome := filepath.Join(home, "Applications", "Google Chrome.app", "Contents", "MacOS", "Google Chrome")
	if err := os.MkdirAll(filepath.Dir(chrome), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chrome, nil, 0o700); err != nil {
		t.Fatal(err)
	}
	storeDir := filepath.Join(home, "Library", "Application Support", "Google", "Chrome", "Profile 1", "Extensions", "iimfdanpgnpccnaobfpiiofkegjeckjh")
	if err := os.MkdirAll(storeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	check := inspectBrowserMode(home, map[string]string{"HOME": home}, "darwin")
	if check.Status != "pass" || !strings.Contains(check.Detail, "Linger Browser Bridge") || !strings.Contains(check.Detail, "Profile 1") {
		t.Fatalf("store Linger extension check = %+v", check)
	}
}

func TestDoctorBrowserCheckDetectsLinuxLingerExtension(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "google-chrome"), nil, 0o700); err != nil {
		t.Fatal(err)
	}

	// Default ~/.config user data directory.
	defaultData := localtools.ChromeUserDataDirectory("linux", []string{"HOME=" + home, "PATH=" + bin})
	storeDir := filepath.Join(defaultData, "Default", "Extensions", localtools.LingerStoreExtensionID)
	if err := os.MkdirAll(storeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	check := inspectBrowserMode(home, map[string]string{"HOME": home, "PATH": bin}, "linux")
	if check.Status != "pass" || !strings.Contains(check.Detail, "Linger Browser Bridge") || !strings.Contains(check.Detail, "Default") {
		t.Fatalf("linux default Linger extension check = %+v", check)
	}

	// Custom XDG_CONFIG_HOME user data directory.
	xdg := t.TempDir()
	xdgEnv := []string{"HOME=" + home, "PATH=" + bin, "XDG_CONFIG_HOME=" + xdg}
	xdgData := localtools.ChromeUserDataDirectory("linux", xdgEnv)
	if !strings.HasPrefix(xdgData, xdg) {
		t.Fatalf("expected XDG_CONFIG_HOME prefix %q, got %q", xdg, xdgData)
	}
	xdgStoreDir := filepath.Join(xdgData, "Profile 2", "Extensions", localtools.LingerStoreExtensionID)
	if err := os.MkdirAll(xdgStoreDir, 0o700); err != nil {
		t.Fatal(err)
	}
	checkXDG := inspectBrowserMode(home, map[string]string{"HOME": home, "PATH": bin, "XDG_CONFIG_HOME": xdg}, "linux")
	if checkXDG.Status != "pass" || !strings.Contains(checkXDG.Detail, "Linger Browser Bridge") || !strings.Contains(checkXDG.Detail, "Profile 2") {
		t.Fatalf("linux XDG Linger extension check = %+v", checkXDG)
	}
}
