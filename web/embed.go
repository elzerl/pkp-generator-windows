package web

import "embed"

// StaticFS menyimpan seluruh aset Web UI secara offline di dalam binary .exe.
//
//go:embed static/*
var StaticFS embed.FS
