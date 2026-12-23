package main

import (
	"path/filepath"
	"regexp"
	"strings"
)

var appName = regexp.MustCompile(`[^a-z0-9]`)

func nonGame(s string) bool {
	n := appName.ReplaceAllString(strings.ToLower(strings.TrimSuffix(filepath.Base(s), filepath.Ext(s))), "")
	switch n {
	case "ea", "eaapp", "eadesktop", "ealauncher", "eabackgroundservice", "eaclient", "ealink", "eaplay", "origin", "originclientservice", "originwebhelperservice", "ubisoft", "ubisoftconnect", "ubisoftgamelauncher", "ubisoftgamelauncher64", "upc", "uplay", "uplaywebcore", "ubisoftconnectinstaller", "epicgameslauncher", "epicgames", "steam", "steamservice", "steamworkscommonredistributables", "goggalaxy", "galaxyclient", "battlenet", "battle net", "rockstargameslauncher", "rockstarlauncher", "socialclub", "riotclientservices", "riotclient", "riotgames", "xbox", "gamingservices", "gamingservicesnet", "unrealengine", "unrealeditor", "unity", "unityhub", "blender", "launcher", "setup", "installer", "update", "uninstall", "playnite", "hydra", "ankerlauncher", "vortex":
		return true
	}
	return strings.HasPrefix(n, "eadesktop") || strings.HasPrefix(n, "ubisoftconnect") || strings.HasPrefix(n, "epicwebhelper") || strings.HasPrefix(n, "steamwebhelper")
}
