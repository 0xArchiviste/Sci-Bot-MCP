package scibot

import (
	"encoding/json"
	"testing"
)

func TestQueueCountResponseParsesSiteShape(t *testing.T) {
	raw := []byte(`{"queue":41,"busy":0,"slots":1}`)
	var out QueueCountResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.Queue != 41 || out.Busy != 0 || out.Slots != 1 {
		t.Fatalf("unexpected parse: %+v", out)
	}
}

func TestUserSettingsParsesSiteShape(t *testing.T) {
	raw := []byte(`{
		"ok":true,
		"settings":{
			"minReferences":8,
			"citeFormat":"topic",
			"answerLanguage":"en",
			"letterAnimation":false,
			"showReasoning":true,
			"autoScroll":true,
			"maxSpeed":true,
			"publicByDefault":false
		},
		"defaults":{"minReferences":8,"citeFormat":"topic","answerLanguage":"en"},
		"country":"Thailand"
	}`)
	var out UserSettingsResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.Settings.MinReferences != 8 || !out.Settings.MaxSpeed || out.Country != "Thailand" {
		t.Fatalf("unexpected settings: %+v", out)
	}
}

func TestBalanceResponseParses(t *testing.T) {
	raw := []byte(`{"tokens":3557298}`)
	var out BalanceResponse
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	if out.Tokens != 3557298 {
		t.Fatalf("tokens=%d", out.Tokens)
	}
}
