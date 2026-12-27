package runner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
)

type TaskUserContext struct {
	ID       uint   `json:"id,omitempty"`
	Username string `json:"username,omitempty"`
	Email    string `json:"email,omitempty"`
}

type TaskContext struct {
	Timezone         string           `json:"timezone,omitempty"`
	UTCOffsetSeconds int              `json:"utc_offset_seconds"`
	NowISO           string           `json:"now_iso,omitempty"`
	User             *TaskUserContext `json:"user,omitempty"`
}

type TaskInput struct {
	TaskID     string                 `json:"task_id"`
	Config     map[string]interface{} `json:"config"`
	UserConfig map[string]interface{} `json:"user_config,omitempty"`
	Payload    map[string]interface{} `json:"payload,omitempty"`
	Context    *TaskContext           `json:"context,omitempty"`
}

type TaskOutput struct {
	Status  string          `json:"status"`
	Data    json.RawMessage `json:"data"`
	Message string          `json:"message,omitempty"`
}

type LocalPluginRunner struct {
	DefaultTimeout time.Duration
}

func NewLocalPluginRunner(defaultTimeout time.Duration) *LocalPluginRunner {
	if defaultTimeout <= 0 {
		defaultTimeout = 120 * time.Second
	}
	return &LocalPluginRunner{DefaultTimeout: defaultTimeout}
}

// BuildSubprocessEnv prepares a clean UTF-8 environment for external script runtimes,
// stripping conflicting Python prefix vars and applying optional proxy overrides.
func BuildSubprocessEnv(base []string, extra map[string]string) []string {
	return netutil.MergeSubprocessEnv(
		base,
		extra,
		"PYTHONUTF8=1",
		"PYTHONIOENCODING=utf-8",
		"LC_ALL=C.UTF-8",
	)
}

type pluginTimeoutCtxKey struct{}

// WithPluginTimeout overrides the runner's default execution timeout for the scoped context.
func WithPluginTimeout(ctx context.Context, d time.Duration) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if d <= 0 {
		return ctx
	}
	return context.WithValue(ctx, pluginTimeoutCtxKey{}, d)
}

// PluginTimeoutFromContext extracts a scoped plugin timeout override from ctx.
func PluginTimeoutFromContext(ctx context.Context) (time.Duration, bool) {
	if ctx == nil {
		return 0, false
	}
	if d, ok := ctx.Value(pluginTimeoutCtxKey{}).(time.Duration); ok && d > 0 {
		return d, true
	}
	return netutil.TimeoutFromContext(ctx)
}

type pluginTimezoneCtxKey struct{}

// WithPluginTimezone attaches the system IANA timezone name to ctx for plugin subprocesses.
func WithPluginTimezone(ctx context.Context, tz string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	tz = strings.TrimSpace(tz)
	if tz == "" {
		return ctx
	}
	return context.WithValue(ctx, pluginTimezoneCtxKey{}, tz)
}

// PluginTimezoneFromContext extracts the system timezone name from ctx if attached.
func PluginTimezoneFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if tz, ok := ctx.Value(pluginTimezoneCtxKey{}).(string); ok {
		return strings.TrimSpace(tz)
	}
	return ""
}

func resolveRuntimeTaskContext(ctx context.Context) TaskContext {
	tzName := PluginTimezoneFromContext(ctx)
	var loc *time.Location
	if tzName != "" {
		if loaded, err := time.LoadLocation(tzName); err == nil {
			loc = loaded
		}
	}
	if loc == nil {
		loc = time.Local
		if loc == nil {
			loc = time.UTC
		}
	}
	now := time.Now().In(loc)
	_, offset := now.Zone()
	zoneLabel := loc.String()
	if zoneLabel == "" || zoneLabel == "Local" {
		if name, _ := now.Zone(); name != "" {
			zoneLabel = name
		} else {
			zoneLabel = "UTC"
		}
	}
	return TaskContext{
		Timezone:         zoneLabel,
		UTCOffsetSeconds: offset,
		NowISO:           now.Format(time.RFC3339),
	}
}

func (r *LocalPluginRunner) ExecutePlugin(
	ctx context.Context,
	workingDir string,
	command []string,
	input TaskInput,
) (*TaskOutput, error) {
	if len(command) == 0 {
		return nil, errors.New("command cannot be empty")
	}

	effectiveTimeout := r.DefaultTimeout
	if d, ok := PluginTimeoutFromContext(ctx); ok && d > 0 {
		effectiveTimeout = d
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, effectiveTimeout)
	defer cancel()

	proxyExtra, proxyCleanup, proxyErr := netutil.ResolveProxyEnvVars(ctx)
	if proxyErr != nil {
		slog.Warn("Global proxy configuration ignored for plugin due to invalid settings", "error", proxyErr)
	}
	if proxyCleanup != nil {
		defer proxyCleanup()
	}
	if proxyExtra == nil {
		proxyExtra = make(map[string]string, 4)
	}
	if effectiveTimeout > 0 {
		sec := int(effectiveTimeout.Seconds())
		if sec < 1 {
			sec = 1
		}
		proxyExtra["UTOPIA_TASK_TIMEOUT"] = strconv.Itoa(sec)
	}
	rtCtx := resolveRuntimeTaskContext(ctx)
	proxyExtra["TZ"] = rtCtx.Timezone
	proxyExtra["UTOPIA_TIMEZONE"] = rtCtx.Timezone
	proxyExtra["UTOPIA_UTC_OFFSET_SECONDS"] = strconv.Itoa(rtCtx.UTCOffsetSeconds)
	if input.Context == nil {
		input.Context = &rtCtx
	} else {
		if input.Context.Timezone == "" {
			input.Context.Timezone = rtCtx.Timezone
			input.Context.UTCOffsetSeconds = rtCtx.UTCOffsetSeconds
		}
		if input.Context.NowISO == "" {
			input.Context.NowISO = rtCtx.NowISO
		}
	}

	cmd := exec.CommandContext(timeoutCtx, command[0], command[1:]...)
	cmd.Dir = workingDir
	cmd.Env = BuildSubprocessEnv(os.Environ(), proxyExtra)

	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdin pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start plugin process: %w", err)
	}

	go func() {
		defer func() { _ = stdinPipe.Close() }()
		_ = json.NewEncoder(stdinPipe).Encode(input)
	}()

	waitErr := cmd.Wait()

	if stderrBuf.Len() > 0 {
		slog.Info("Plugin stderr output", "dir", workingDir, "stderr", stderrBuf.String())
	}

	if waitErr != nil {
		if timeoutCtx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("plugin execution timed out after %v", effectiveTimeout)
		}
		return nil, fmt.Errorf("plugin exited with error: %w, stderr: %s", waitErr, stderrBuf.String())
	}

	var output TaskOutput
	if err := json.Unmarshal(stdoutBuf.Bytes(), &output); err != nil {
		return nil, fmt.Errorf("parse plugin output JSON: %w (raw: %s)", err, stdoutBuf.String())
	}

	return &output, nil
}
