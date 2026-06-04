// Copyright 2021 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/ahmetb/kubectx/internal/testutil"
)

func TestInteractiveSwitchPipesContextNamesToFZF(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake fzf shell script is unix-only")
	}

	dir := t.TempDir()
	kubeconfigPath := filepath.Join(dir, "kubeconfig")
	kubeconfig := testutil.KC().
		WithCurrentCtx("ctx-a").
		WithCtxs(testutil.Ctx("ctx-a"), testutil.Ctx("ctx-b")).
		ToYAML(t)
	if err := os.WriteFile(kubeconfigPath, []byte(kubeconfig), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBECONFIG", kubeconfigPath)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, "cache"))

	capturePath := filepath.Join(dir, "fzf-stdin")
	binDir := filepath.Join(dir, "bin")
	if err := os.Mkdir(binDir, 0700); err != nil {
		t.Fatal(err)
	}
	fzfPath := filepath.Join(binDir, "fzf")
	fzfScript := "#!/bin/sh\ncat > \"$FZF_STDIN_CAPTURE\"\nprintf 'ctx-b\\n'\n"
	if err := os.WriteFile(fzfPath, []byte(fzfScript), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FZF_STDIN_CAPTURE", capturePath)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	var stderr bytes.Buffer
	if err := (InteractiveSwitchOp{SelfCmd: "kubectx"}).Run(nil, &stderr); err != nil {
		t.Fatalf("InteractiveSwitchOp.Run() error = %v; stderr=%s", err, stderr.String())
	}

	got, err := os.ReadFile(capturePath)
	if err != nil {
		t.Fatal(err)
	}
	want := "ctx-a\nctx-b\n"
	if string(got) != want {
		t.Fatalf("fzf stdin = %q, want %q", string(got), want)
	}
}
