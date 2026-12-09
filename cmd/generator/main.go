package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/crossplane/upjet/v2/pkg/pipeline"
	tjtypes "github.com/crossplane/upjet/v2/pkg/types"

	"github.com/mubarak-j/provider-upjet-anthropic/config"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "" {
		panic("root directory is required to be given as argument")
	}
	rootDir := os.Args[1]
	absRootDir, err := filepath.Abs(rootDir)
	if err != nil {
		panic(fmt.Sprintf("cannot calculate the absolute path with %s", rootDir))
	}
	// Generate only namespaced (Crossplane v2) resources. pipeline.Run always
	// generates legacy cluster-scoped resources too, so run the namespaced
	// pipeline on its own.
	// shortcut: this skips the storage-version and lifecycle hooks of pipeline.Run, add them back before a kind gets a second API version.
	pc := config.GetProviderNamespaced()
	r := &pipeline.PipelineRunner{
		DirAPIs:        filepath.Join(absRootDir, "apis", "namespaced"),
		DirControllers: filepath.Join(absRootDir, "internal", "controller", "namespaced"),
		DirExamples:    filepath.Join(absRootDir, "examples-generated", "namespaced"),
		DirHack:        filepath.Join(absRootDir, "hack"),

		ModulePathAPIs:        filepath.Join(pc.ModulePath, "apis", "namespaced"),
		ModulePathControllers: filepath.Join(pc.ModulePath, "internal", "controller", "namespaced"),

		Scope: tjtypes.CRDScopeNamespaced,
	}
	r.Run(pc)
}
