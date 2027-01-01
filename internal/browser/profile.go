package browser

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const preferredLanguages = "en-US,en"

// Update only the managed profile while Chrome is closed.
func configureProfile(profile string, picker bool) error {
	dir := filepath.Join(profile, "Default")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	path := filepath.Join(dir, "Preferences")
	prefs := make(map[string]json.RawMessage)
	data, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(data, &prefs); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	intl := make(map[string]json.RawMessage)
	if raw, ok := prefs["intl"]; ok {
		if err := json.Unmarshal(raw, &intl); err != nil {
			return err
		}
	}
	languages, err := json.Marshal(preferredLanguages)
	if err != nil {
		return err
	}
	omnibox := make(map[string]json.RawMessage)
	if raw, ok := prefs["omnibox"]; ok {
		if err := json.Unmarshal(raw, &omnibox); err != nil {
			return err
		}
	}
	if picker {
		// Chromium's "Continue where you left off" also retains session storage.
		session := make(map[string]json.RawMessage)
		if raw, ok := prefs["session"]; ok {
			if err := json.Unmarshal(raw, &session); err != nil {
				return err
			}
		}
		session["restore_on_startup"] = json.RawMessage("1")
		prefs["session"], err = json.Marshal(session)
		if err != nil {
			return err
		}
	}
	if !picker && string(intl["selected_languages"]) == string(languages) &&
		string(omnibox["ai_mode_settings"]) == "1" &&
		string(omnibox["show_ai_mode_omnibox_button"]) == "false" {
		return nil
	}
	// Chromium uses 1 for disallowed and 0 for allowed.
	omnibox["ai_mode_settings"] = json.RawMessage("1")
	omnibox["show_ai_mode_omnibox_button"] = json.RawMessage("false")
	prefs["omnibox"], err = json.Marshal(omnibox)
	if err != nil {
		return err
	}
	intl["selected_languages"] = languages
	prefs["intl"], err = json.Marshal(intl)
	if err != nil {
		return err
	}
	data, err = json.Marshal(prefs)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", data, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
