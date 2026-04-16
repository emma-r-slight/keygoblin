package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Result struct {
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Mode         string   `json:"mode"`
	Keys         string   `json:"keys"`
	Display      string   `json:"display"`
	Explanation  string   `json:"explanation"`
	Alternatives []string `json:"alternatives"`
	Danger       string   `json:"danger"`
	Help         string   `json:"help"`
}

type Event struct {
	Timestamp  time.Time `json:"ts"`
	Spoken     string    `json:"spoken"`
	Normalized string    `json:"normalized"`
	MatchedID  string    `json:"matched_id,omitempty"`
	Category   string    `json:"category,omitempty"`
	Keys       string    `json:"keys,omitempty"`
	Outcome    string    `json:"outcome"`
	Concepts   []string  `json:"concepts,omitempty"`
}

type Profile struct {
	SchemaVersion        int                `json:"schema_version"`
	CurrentLevel         string             `json:"current_level"`
	Confidence           map[string]float64 `json:"confidence"`
	PreferredAnswerStyle string             `json:"preferred_answer_style"`
	ShowAlternatives     bool               `json:"show_alternatives"`
	MaxAlternatives      int                `json:"max_alternatives"`
}

type Store struct {
	dir string
}

func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	store := &Store{dir: dir}
	if _, err := os.Stat(store.profilePath()); errors.Is(err, os.ErrNotExist) {
		if err := store.saveProfile(defaultProfile()); err != nil {
			return nil, err
		}
	}
	return store, nil
}

func (s *Store) SaveLastResult(result any) error {
	return writeJSON(s.lastResultPath(), result)
}

func (s *Store) LoadLastResult() (Result, error) {
	var result Result
	content, err := os.ReadFile(s.lastResultPath())
	if err != nil {
		return result, err
	}
	return result, json.Unmarshal(content, &result)
}

func (s *Store) AppendHistory(event Event) error {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	content, err := json.Marshal(event)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(s.historyPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.Write(append(content, '\n')); err != nil {
		return err
	}
	return nil
}

func (s *Store) UpdateProfile(concepts []string) error {
	if len(concepts) == 0 {
		return nil
	}
	profile, err := s.loadProfile()
	if err != nil {
		return err
	}
	if profile.Confidence == nil {
		profile.Confidence = map[string]float64{}
	}
	for _, concept := range concepts {
		profile.Confidence[concept] += 0.05
		if profile.Confidence[concept] > 1 {
			profile.Confidence[concept] = 1
		}
	}
	return s.saveProfile(profile)
}

func (s *Store) IntroSeen() bool {
	_, err := os.Stat(s.introSeenPath())
	return err == nil
}

func (s *Store) MarkIntroSeen() error {
	return os.WriteFile(s.introSeenPath(), []byte("seen\n"), 0o644)
}

func (s *Store) profilePath() string {
	return filepath.Join(s.dir, "user_profile.json")
}

func (s *Store) lastResultPath() string {
	return filepath.Join(s.dir, "last_result.json")
}

func (s *Store) historyPath() string {
	return filepath.Join(s.dir, "command_history.jsonl")
}

func (s *Store) introSeenPath() string {
	return filepath.Join(s.dir, "intro_seen")
}

func (s *Store) loadProfile() (Profile, error) {
	var profile Profile
	content, err := os.ReadFile(s.profilePath())
	if err != nil {
		return profile, err
	}
	return profile, json.Unmarshal(content, &profile)
}

func (s *Store) saveProfile(profile Profile) error {
	return writeJSON(s.profilePath(), profile)
}

func writeJSON(path string, value any) error {
	content, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(content, '\n'), 0o644)
}

func defaultProfile() Profile {
	return Profile{
		SchemaVersion:        1,
		CurrentLevel:         "beginner",
		PreferredAnswerStyle: "concise",
		ShowAlternatives:     true,
		MaxAlternatives:      1,
		Confidence: map[string]float64{
			"modes":          0.4,
			"motions":        0.2,
			"operators":      0.1,
			"text_objects":   0,
			"windows":        0,
			"buffers":        0,
			"search_replace": 0.1,
			"macros":         0,
			"registers":      0,
			"marks":          0,
			"quickfix":       0,
			"lsp":            0,
		},
	}
}
