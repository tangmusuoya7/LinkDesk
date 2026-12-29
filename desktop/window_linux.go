package main

import (
	_ "embed"
	"net"
	"net/http"
)

func run(s *http.Server, l net.Listener, url string) { s.Serve(l) }

//go:embed link.ico
var icon []byte

func pickFolder() string             { return "" }
func openFolder(string) error        { return nil }
func hasSpace(string, uint64) bool   { return true }
func localSensors(map[string]string) {}
func nativeWindow() bool             { return false }

func pickFolderFor(string) string   { return "" }
func tracePermission(string) string { return "仅 Windows 可用" }
