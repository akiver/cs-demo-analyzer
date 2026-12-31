package tests

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/akiver/cs-demo-analyzer/pkg/api"
	"github.com/akiver/cs-demo-analyzer/pkg/api/constants"
	"github.com/akiver/cs-demo-analyzer/tests/testsutils"
	dem "github.com/markus-wa/demoinfocs-golang/v6/pkg/demoinfocs"
)

// TestBrokenCS2Demo checks that a CS2 demo that breaks before any player is known returns the parser's error, and one
// that breaks later the match up to that point.
func TestBrokenCS2Demo(t *testing.T) {
	demo, err := os.ReadFile(testsutils.GetDemoPath("cs2", "esplay_nnQccdWWJtkc_2025_vertigo"))
	if err != nil {
		t.Fatal(err)
	}

	early, late := 2000, len(demo)*6/10

	corruptFrom := func(offset int) []byte {
		garbage := bytes.Repeat([]byte{0xff}, 1000)
		return slices.Concat(demo[:offset], garbage, demo[offset+len(garbage):])
	}

	testCases := []struct {
		name    string
		content []byte
		wantErr error
	}{
		{"truncated early", demo[:early], dem.ErrUnexpectedEndOfDemo},
		{"corrupt early", corruptFrom(early), dem.ErrDecodeFailed},
		{"truncated late", demo[:late], nil},
		{"corrupt late", corruptFrom(late), nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			demoPath := filepath.Join(t.TempDir(), "broken.dem")
			if err := os.WriteFile(demoPath, tc.content, 0o600); err != nil {
				t.Fatal(err)
			}

			match, err := api.AnalyzeDemo(demoPath, api.AnalyzeDemoOptions{Source: constants.DemoSourceEsplay})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want %v", err, tc.wantErr)
			}

			if tc.wantErr == nil && len(match.Rounds) == 0 {
				t.Error("expected the rounds before the demo broke")
			}
		})
	}
}
