package main

import "errors"

func stores() ([]Game, error)          { return nil, nil }
func launch(g Game) error              { return errors.New("Windows only") }
func pick(folder bool) (string, error) { return "", errors.New("Windows only") }
func window(url string)                {}
