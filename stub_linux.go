package main

import (
	"context"
	"errors"
)

func stores() ([]Game, error)                                               { return nil, nil }
func launch(g Game) error                                                   { return errors.New("Windows only") }
func pick(ctx context.Context, folder bool) (string, error)                 { return "", errors.New("Windows only") }
func nativePicker(folder bool) (string, error)                              { return "", nil }
func window(url string)                                                     {}
func steamRoot() string                                                     { return "" }
func fixedVolumes() []string                                                { return nil }
func runningPaths(names map[string]bool, includeSteam bool) map[string]bool { return nil }

func steamView(link string) {}
