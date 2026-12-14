package external

import (
	"context"

	"github.com/UtopiaXC/UtopiaDaily/internal/runtime"
)

func IsPythonCommand(cmd []string) bool {
	return runtime.IsPythonCommand(cmd)
}

func HasRequirements(dir string) bool {
	return runtime.DefaultManager().HasDependencies(runtime.RuntimePython, dir)
}

func VenvPythonPath(dir string) string {
	return runtime.VenvPythonPath(dir)
}

func IsVenvReady(dir string) bool {
	return runtime.DefaultManager().IsEnvReady(runtime.RuntimePython, dir)
}

func ResolveCommand(dir string, command []string) []string {
	resolved, err := runtime.DefaultManager().ResolveCommand(runtime.RuntimePython, dir, "", command)
	if err != nil {
		return command
	}
	return resolved
}

func SetupVenv(ctx context.Context, dir string) (string, error) {
	return SetupVenvWithProgress(ctx, dir, nil)
}

func SetupVenvWithProgress(ctx context.Context, dir string, onLine func(string)) (string, error) {
	return runtime.DefaultManager().PrepareEnv(ctx, runtime.RuntimePython, dir, onLine)
}
