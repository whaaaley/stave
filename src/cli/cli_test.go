package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestTheReadmeShowsTheUsagePage(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), "```\n"+page+"```\n") {
		t.Error("README.md shows another usage page than yardstick help prints")
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"--help"}, {"--version"}, {"-v"}} {
		var stdout, stderr bytes.Buffer
		if code := Run(args, &stdout, &stderr); code != 0 || stdout.Len() == 0 || stderr.Len() > 0 {
			t.Errorf("%v exits %d: %s%s", args, code, stdout.String(), stderr.String())
		}
	}
}
