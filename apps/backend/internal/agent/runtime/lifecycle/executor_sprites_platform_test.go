package lifecycle

import "testing"

func TestSpriteAgentctlPlatform(t *testing.T) {
	cases := map[string]string{
		"x86_64\n":  "linux/amd64",
		"aarch64\n": "linux/arm64",
		"arm64":     "linux/arm64",
		"":          "linux/amd64",
		"riscv64\n": "linux/amd64",
	}
	for input, want := range cases {
		if got := spriteAgentctlPlatform(input).String(); got != want {
			t.Errorf("spriteAgentctlPlatform(%q) = %q, want %q", input, got, want)
		}
		if err := requireSupportedRemotePlatform(spriteAgentctlPlatform(input)); err != nil {
			t.Errorf("platform for %q is not supported: %v", input, err)
		}
	}
}
