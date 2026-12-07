package platform

import (
	"encoding/json"
	"testing"
)

func TestExistingRelaisCatalogUpgrade(t *testing.T) {
	base := []byte(`{"Platforms":{"Epic Games":{"custom":true},"Steam":{"Identifiers":["steam"]}}}`)
	embed := []byte(`{"Platforms":{"Epic Games":{},"Steam":{"ExeLocationDefault":"steam.exe"},"Riot Games":{"ExeLocationDefault":"riot.exe"}}}`)
	data, changed, err := addEmbeddedSteamPlatform(base, embed)
	if err != nil || !changed {
		t.Fatal(changed, err)
	}
	var db platformsFile
	if err := json.Unmarshal(data, &db); err != nil {
		t.Fatal(err)
	}
	if len(db.Platforms) != 3 || string(db.Platforms["Epic Games"]) == "{}" {
		t.Fatal("lost original profile")
	}
	if _, changed, err := addEmbeddedSteamPlatform(data, embed); err != nil || changed {
		t.Fatal("upgrade not idempotent")
	}
}
