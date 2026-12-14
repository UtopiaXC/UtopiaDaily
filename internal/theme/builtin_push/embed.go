package builtinpush

import "embed"

//go:embed push_classic/* push_modern/*
var FS embed.FS
