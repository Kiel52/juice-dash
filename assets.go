package main

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
)

var safeArt = regexp.MustCompile("^[a-zA-Z0-9_-]+(/[a-zA-Z0-9_-]+)?[.](jpg|png|webp)$")

func assets(id string) map[string]string {
	out := map[string]string{}
	if !digits.MatchString(id) || len(id) > 12 {
		return out
	}
	<-throttle
	res, err := client.Get("https://api.steamcmd.net/v1/info/" + id)
	if err != nil {
		return out
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return out
	}
	var doc struct {
		Data map[string]struct {
			Common struct {
				Assets map[string]struct{ Image map[string]string } `json:"library_assets_full"`
			}
		}
	}
	if json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&doc) != nil {
		return out
	}
	for key, name := range map[string]string{"hero": "library_hero", "600x900": "library_capsule"} {
		file := doc.Data[id].Common.Assets[name].Image["english"]
		if safeArt.MatchString(file) {
			out[key] = "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/" + id + "/" + file
		}
	}
	return out
}
