//go:build !windows

package localtools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLinuxNativeMessagingManifestDirsHonorXDGConfigHome(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "tmp", "linger-home")
	xdg := filepath.Join(string(filepath.Separator), "tmp", "linger-xdg")

	defaultDirs := nativeMessagingManifestDirs("linux", home, nil)
	if len(defaultDirs) == 0 || defaultDirs[0].dir != filepath.Join(home, ".config", "google-chrome", "NativeMessagingHosts") || defaultDirs[0].onlyIfParentExists {
		t.Fatalf("default linux manifest dirs = %+v", defaultDirs)
	}
	if len(defaultDirs) < 2 || defaultDirs[1].dir != filepath.Join(home, ".config", "chromium", "NativeMessagingHosts") || !defaultDirs[1].onlyIfParentExists {
		t.Fatalf("default linux chromium manifest dir = %+v", defaultDirs)
	}

	relativeDirs := nativeMessagingManifestDirs("linux", home, []string{"XDG_CONFIG_HOME=relative/cfg"})
	if len(relativeDirs) == 0 || relativeDirs[0].dir != filepath.Join(home, ".config", "google-chrome", "NativeMessagingHosts") {
		t.Fatalf("relative XDG_CONFIG_HOME manifest dirs = %+v", relativeDirs)
	}

	xdgDirs := nativeMessagingManifestDirs("linux", home, []string{"XDG_CONFIG_HOME=" + xdg})
	if len(xdgDirs) == 0 || xdgDirs[0].dir != filepath.Join(xdg, "google-chrome", "NativeMessagingHosts") {
		t.Fatalf("absolute XDG_CONFIG_HOME manifest dirs = %+v", xdgDirs)
	}

	if runtime.GOOS == "linux" {
		installHome := t.TempDir()
		installXDG := t.TempDir()
		fakeExec := filepath.Join(t.TempDir(), "linger-computer")
		if err := os.WriteFile(fakeExec, nil, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := InstallNativeMessagingHost(installHome, fakeExec, []string{"XDG_CONFIG_HOME=" + installXDG}); err != nil {
			t.Fatalf("InstallNativeMessagingHost: %v", err)
		}
		manifestPath := filepath.Join(installXDG, "google-chrome", "NativeMessagingHosts", NativeMessagingHostName+".json")
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatalf("expected manifest at %s: %v", manifestPath, err)
		}
		var manifest nativeMessagingManifest
		if err := json.Unmarshal(raw, &manifest); err != nil {
			t.Fatalf("json.Unmarshal(%s): %v", raw, err)
		}
		if manifest.Name != NativeMessagingHostName || manifest.Path != fakeExec || manifest.Type != "stdio" {
			t.Fatalf("unexpected manifest: %+v", manifest)
		}
	}
}
