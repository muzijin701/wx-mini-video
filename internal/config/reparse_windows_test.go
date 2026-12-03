package config

import (
	"os"
	"os/exec"
	"testing"
)

func TestResolveDataDirRejectsJunctions(t *testing.T) {
	testResolveDataDirRejectsLinks(t, func(t *testing.T, target, link string) {
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("could not create junction: %v\n%s", err, output)
		}
		t.Cleanup(func() {
			if err := os.Remove(link); err != nil {
				t.Errorf("could not remove junction: %v", err)
			}
		})
		if !isUnsafeLink(link) {
			t.Fatal("junction should be unsafe")
		}
	})
}
