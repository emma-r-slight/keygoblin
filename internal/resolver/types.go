package resolver

type CommandLibrary struct {
	Version  int       `json:"version"`
	Name     string    `json:"name"`
	Sources  []Source  `json:"sources"`
	Commands []Command `json:"commands"`
}

type Source struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Command struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Mode          string   `json:"mode"`
	Keys          string   `json:"keys"`
	SpokenAliases []string `json:"spoken_aliases"`
	Category      string   `json:"category"`
	Level         string   `json:"level"`
	Concepts      []string `json:"concepts"`
	Display       string   `json:"display"`
	Explanation   string   `json:"explanation"`
	Alternatives  []string `json:"alternatives"`
	Danger        string   `json:"danger"`
	Help          string   `json:"help"`
}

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

func ResultFromCommand(command Command) Result {
	return Result{
		Type:         "command",
		Title:        command.Title,
		Mode:         command.Mode,
		Keys:         command.Keys,
		Display:      command.Display,
		Explanation:  command.Explanation,
		Alternatives: command.Alternatives,
		Danger:       command.Danger,
		Help:         command.Help,
	}
}
