package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestProgram(t *testing.T) {
	for want, all := range map[string][][]string{
		"": {nil, {"/bin/sh", "-c", ""}, {"/bin/sh", "-c", "env A=1"}},
		"claude2": {{"claude2"}, {"/bin/sh", "/usr/local/bin/claude2", "--resume", "x"}, {"/bin/bash", "-c", "exec env A=1 '/opt/claude2' --x"},
			{"/bin/sh", "-c", `A="a b" '/opt/a folder/claude2' --x`}, {"node", "/usr/local/bin/claude2", "--resume"}},
		"vim":  {{"/usr/bin/vim", "/home/user/claude"}, {"vim", "claude"}},
		"cat":  {{"/bin/sh", "-c", "cat claude"}},
		"zsh":  {{"/bin/zsh"}},
		"node": {{"node", "claude"}, {"node"}, {"node", "--inspect", "/usr/local/bin/claude"}},
	} {
		for _, args := range all {
			assert.Equal(t, want, Program(args), "%v", args)
		}
	}
}
