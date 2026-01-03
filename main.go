package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"

	"github.com/charmbracelet/lipgloss"
	"github.com/fsnotify/fsnotify"
)

type Config struct {
	LanguagesReplacements map[string]string `json:"languages_replacements"`
	ProjectNameOverride   string            `json:"project_name"`
}

type Heartbeat struct {
	Entity          string  `json:"entity"`
	Type            string  `json:"type"`
	Category        string  `json:"category"`
	Time            float64 `json:"time"`
	Project         string  `json:"project"`
	Lines           int     `json:"lines"`
	LineAdditions   int     `json:"line_additions"`
	LineDeletions   int     `json:"line_deletions"`
	LineNo          int     `json:"lineno"`
	CursorPos       int     `json:"cursorpos"`
	IsWrite         bool    `json:"is_write"`
	Editor          string  `json:"editor"`
	Machine         string  `json:"machine"`
	OperatingSystem string  `json:"operating_system"`
	UserAgent       string  `json:"user_agent"`
}

type States struct {
	wakatimeCliPath string
	config          Config
}

// ligploss styles

var titleStyle = lipgloss.NewStyle().Bold(true).Border(lipgloss.RoundedBorder()).Padding(1, 2).Foreground(lipgloss.Color("5")).MarginBottom(1).Margin(1).MarginLeft(1)
var errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true).MarginLeft(1)
var sucessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true).MarginLeft(1)
var infoStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("4")).Italic(true).MarginLeft(1)
var normalStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("7")).MarginLeft(1)

func main() {

	fmt.Println(titleStyle.Render("wakatime for any ide!"))
	fmt.Println(infoStyle.Render("󱐋  Loading config..."))

	var wd, err = os.Getwd()
	if err != nil {
		fmt.Println(errorStyle.Render("Error getting current directory:", err.Error()))
		os.Exit(1)
	}
	cfg, err, found := loadConfig(wd)
	if err != nil {
		fmt.Println(errorStyle.Render("Error loading config:", err.Error()))
		os.Exit(1)
	}
	if !found {
		fmt.Println(infoStyle.Render("No config file found, using defaults."))
	}

	fmt.Println(sucessStyle.Render("Config:", fmt.Sprintf("%+v", cfg)))

	wakatimeCliPath, errW := findWakatimeCli()
	if errW != nil {
		fmt.Println(errorStyle.Render("Error finding wakatime-cli:", err.Error()))
		os.Exit(1)
	}
	fmt.Println(sucessStyle.Render("Found wakatime-cli at", wakatimeCliPath))

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Println(errorStyle.Render("Error creating file watcher:", err.Error()))
		os.Exit(1)
	}
	defer watcher.Close()

	watcher.Add(wd)

	fmt.Println(infoStyle.Render("󰸞  Watching current directory for changes..."))

	// block forever

	for {
		select {
		case event := <-watcher.Events:
			if event.Op&fsnotify.Write == fsnotify.Write {
				fmt.Println(normalStyle.Render("  Modified: ", event.Name))
			}
		case err := <-watcher.Errors:
			fmt.Println("error:", err)
		}
	}
}

// config, error, found
func loadConfig(working_dir string) (Config, error, bool) {
	// search in the current dir for a ~/.anyide-wakatime.json file and load it
	var cfg Config

	configPath := working_dir + "/anyide.json"
	file, err := os.Open(configPath)
	if err != nil {
		return cfg, nil, false
	}
	defer file.Close()

	// parse json
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&cfg)
	if err != nil {
		fmt.Println(errorStyle.Render("Error parsing config file:", err.Error()))
		return cfg, err, true
	}

	fmt.Println(sucessStyle.Render("Config loaded successfully from", configPath))
	return cfg, nil, true
}

func get_file_extension(filename string) string {
	var regex = `\.([a-zA-Z0-9]+)$`
	re := regexp.MustCompile(regex)
	matches := re.FindStringSubmatch(filename)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}
