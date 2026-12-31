package browser

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const preferredLanguages = "en-US,en"

// Chrome persists the language list separately from its UI locale. Update
// only the managed profile, while Chrome is closed, including older profiles.
func setProfileLanguage(profile string) error {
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
	if string(intl["selected_languages"]) == string(languages) {
		return nil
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
