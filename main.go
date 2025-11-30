package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- Styles ---
var (
	appStyle = lipgloss.NewStyle().Margin(1, 2)

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#7653FC")). // Purple
			Padding(0, 1).
			Bold(true)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("205")). // Pink
				Bold(true).
				PaddingLeft(2)

	itemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")). // Grey
			PaddingLeft(2)

	warningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFA000")).
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#FFA000")).
			Padding(0, 1)

	pathBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1).
			Width(70)
)

// --- Model & State ---

type step int

const (
	stepMenu step = iota
	stepPaths
	stepConfirm
	stepRunning
	stepDone
)

type copyMode struct {
	title       string
	desc        string
	flags       string
	destructive bool // True if it deletes files (Move/Mirror)
}

type model struct {
	step          step
	modes         []copyMode
	advancedModes []copyMode
	showingAdvanced bool
	cursor        int
	sourcePath    string
	destPath      string
	selectedMode  copyMode
	output        string // Logs from robocopy
	activePathBtn int    // 0 = Source, 1 = Dest, 2 = Next
}

func initialModel() model {
	return model{
		step: stepMenu,
		modes: []copyMode{
			{
				title:       "🚀 Fast Update (Standard)",
				desc:        "Copy new/changed files only. High speed (64 threads). \nSafe: No deletions.",
				flags:       "/E /XO /MT:64 /R:0 /W:0 /NFL /NDL",
				destructive: false,
			},
			{
				title:       "🛡️ Full Archive (Timestamps+ACLs)",
				desc:        "Preserves Original Creation Dates & Security Permissions. \nBest for full backups.",
				flags:       "/E /COPYALL /DCOPY:T /MT:16 /R:1 /W:1 /NFL /NDL",
				destructive: false,
			},
			{
				title:       "🆕 Add Missing Only (No Overwrite)",
				desc:        "Only copies files that do not exist in destination. \nIgnores newer/changed files.",
				flags:       "/E /XC /XN /XO /MT:32 /R:0 /W:0 /NFL /NDL",
				destructive: false,
			},
			{
				title:       "🚚 Move Files (Delete Source)",
				desc:        "Moves files to destination. \nWARNING: Source files are DELETED after copy.",
				flags:       "/MOVE /E /MT:32 /R:0 /W:0",
				destructive: true,
			},
			{
				title:       "🌐 Network Resilient (Restartable)",
				desc:        "Resumes if connection drops (VPN/Wi-Fi). \nSlower, but reliable.",
				flags:       "/E /Z /MT:8 /R:5 /W:5 /TEE",
				destructive: false,
			},
			{
				title:       "📦 Large File Optimized (Unbuffered)",
				desc:        "Best for Movies, ISOs, VHDs (>1GB). \nBypasses RAM cache to prevent freezing.",
				flags:       "/E /J /MT:8 /R:1 /W:1 /NFL /NDL",
				destructive: false,
			},
			{
				title:       "📅 Recent Files Only (Last 7 Days)",
				desc:        "Only copies files modified in the last 7 days. \nGood for weekly syncs.",
				flags:       "/E /MAXAGE:7 /MT:32 /R:0 /W:0 /NFL /NDL",
				destructive: false,
			},
			{
				title:       "🏗️ Structure Only (No Files)",
				desc:        "Copies the folder tree structure but NO files. \nGood for setting up project skeletons.",
				flags:       "/E /NOCOPY /R:0 /W:0",
				destructive: false,
			},
			{
				title:       "📄 Documents Only (*.pdf *.docx)",
				desc:        "Filters for office documents and text files only.",
				flags:       "*.pdf *.docx *.xlsx *.pptx *.txt /E /MT:32 /R:0 /W:0",
				destructive: false,
			},
			{
				title:       "🐌 Bandwidth Saver (Slow Network)",
				desc:        "Adds a gap between packets to let other traffic pass. \nPrevents choking the network.",
				flags:       "/E /Z /IPG:10 /MT:8 /R:5 /W:5",
				destructive: false,
			},
			{
				title:       "🔄 Sync (Mirror)",
				desc:        "Mirrors source to destination. DELETES files in destination if not in source.",
				flags:       "/MIR /MT:32 /R:1 /W:1",
				destructive: true,
			},
			{
				title:       "💾 FAT32 Target",
				desc:        "For copying to FAT32 drives. Removes unsupported file attributes.",
				flags:       "/E /FFT /COPY:DAT /DCOPY:T /R:1 /W:1",
				destructive: false,
			},
			{
				title:       "🧹 Exclude Junk",
				desc:        "Excludes common junk files and folders (Thumbs.db, $RECYCLE.BIN).",
				flags:       "/E /XF Thumbs.db /XD $RECYCLE.BIN",
				destructive: false,
			},
		},
		advancedModes: []copyMode{
			{
				title:       "💣 Sync with Backup",
				desc:        "Mirrors, but moves deleted files to C:\\robocopy_backups\\. \nRequires admin rights for C: drive.",
				flags:       "/E /PURGE /B /BACKUP:C:\\robocopy_backups\\",
				destructive: true,
			},
			{
				title:       "🔒 ACL Security Sweep",
				desc:        "Applies security settings (ACLs) from source to destination without recopying data.",
				flags:       "/E /COPY:S /IS /IT",
				destructive: false,
			},
			{
				title:       "👑 Ownership Fix-up",
				desc:        "Applies file ownership from source to destination without recopying data.",
				flags:       "/E /COPY:O /IS /IT",
				destructive: false,
			},
			{
				title:       "🐢 Extreme Throttle (1Mbit/s)",
				desc:        "For very slow networks. Throttles to ~1Mbit/s. Very slow.",
				flags:       "/E /Z /IPG:80 /MT:1 /R:10 /W:10",
				destructive: false,
			},
			{
				title:       "🚀 Aggressive Retry",
				desc:        "For very unstable connections. Retries 100 times with 10s waits.",
				flags:       "/E /Z /R:100 /W:10",
				destructive: false,
			},
			{
				title:       "⏳ Timestamp-only Update",
				desc:        "Updates file timestamps at destination to match source, without recopying file data.",
				flags:       "/E /TIMFIX /IS /IT",
				destructive: false,
			},
			{
				title:       "🚫 Exclude System/Hidden Files",
				desc:        "Excludes files with System or Hidden attributes set.",
				flags:       "/E /XA:SH",
				destructive: false,
			},
			{
				title:       "📥 Archive Attribute Backup",
				desc:        "Copies only files with the Archive attribute, then resets it on the source. Classic backup strategy.",
				flags:       "/E /A:A /M",
				destructive: false,
			},
			{
				title:       "💀 Create Ghost Tree",
				desc:        "Creates a directory structure with 0-byte files. Useful for testing paths or permissions.",
				flags:       "/E /CREATE",
				destructive: false,
			},
			{
				title:       "🔐 Copy Encrypted Files (Raw)",
				desc:        "Copies EFS encrypted files in their raw, encrypted state. Requires matching certificates on destination.",
				flags:       "/E /EFSRAW",
				destructive: false,
			},
		},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

// --- Logic Update Loop ---

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.step {
		case stepMenu:
			switch msg.String() {
			case "up", "k":
				if m.cursor > 0 {
					m.cursor--
				}
			case "down", "j":
				var listLen int
				if m.showingAdvanced {
					listLen = len(m.advancedModes)
				} else {
					listLen = len(m.modes)
				}
				if m.cursor < listLen-1 {
					m.cursor++
				}
			case "enter":
				var currentModes []copyMode
				if m.showingAdvanced {
					currentModes = m.advancedModes
				} else {
					currentModes = m.modes
				}
				m.selectedMode = currentModes[m.cursor]
				m.step = stepPaths
				m.activePathBtn = 0
			case "a":
				m.showingAdvanced = !m.showingAdvanced
				m.cursor = 0 // Reset cursor
			}

		case stepPaths:
			switch msg.String() {
			case "tab", "down", "j":
				m.activePathBtn = (m.activePathBtn + 1) % 3
			case "shift+tab", "up", "k":
				if m.activePathBtn > 0 {
					m.activePathBtn--
				} else {
					m.activePathBtn = 2
				}
			case "esc":
				m.step = stepMenu
			case "enter":
				if m.activePathBtn == 0 {
					return m, pickFolder("Select Source Folder")
				} else if m.activePathBtn == 1 {
					return m, pickFolder("Select Destination Folder")
				} else if m.activePathBtn == 2 {
					if m.sourcePath != "" && m.destPath != "" {
						m.step = stepConfirm
					}
				}
			}

		case stepConfirm:
			switch msg.String() {
			case "y", "enter":
				m.step = stepRunning
				return m, runRobocopy(m)
			case "n", "esc":
				m.step = stepPaths
			}

		case stepDone:
			if msg.String() == "q" || msg.String() == "esc" {
				return m, tea.Quit
			}
		}

	// Message from the File Picker
	case folderPickedMsg:
		if m.activePathBtn == 0 {
			m.sourcePath = msg.path
		} else {
			m.destPath = msg.path
		}
		// Auto advance focus for better UX
		if m.sourcePath != "" && m.destPath == "" {
			m.activePathBtn = 1
		} else if m.sourcePath != "" && m.destPath != "" {
			m.activePathBtn = 2
		}

	// Message from Robocopy Execution
	case robocopyResultMsg:
		m.output = msg.output
		m.step = stepDone
	}

	return m, nil
}

// --- View Rendering ---

func (m model) View() string {
	var s string

	switch m.step {
	case stepMenu:
		var currentModes []copyMode
		var title string
		if m.showingAdvanced {
			title = "ROBOCOPY GO-TOOLKIT (ADVANCED)"
			currentModes = m.advancedModes
		} else {
			title = "ROBOCOPY GO-TOOLKIT"
			currentModes = m.modes
		}

		s += titleStyle.Render(title) + "\n\n"
		s += "Select Operation Mode:\n\n"

		for i, choice := range currentModes {
			cursor := " "
			style := itemStyle
			if m.cursor == i {
				cursor = ">"
				style = selectedItemStyle
			}
			s += style.Render(fmt.Sprintf("%s %s", cursor, choice.title)) + "\n"
		}

		s += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(currentModes[m.cursor].desc)
		
		if m.showingAdvanced {
			s += "\n\n(Press 'a' for standard options. Use arrows, Enter to confirm)"
		} else {
			s += "\n\n(Press 'a' for advanced options. Use arrows, Enter to confirm)"
		}

	case stepPaths:
		s += titleStyle.Render("STEP 2: PATH CONFIGURATION") + "\n\n"

		btnSrc := "[ Select Source Folder ]"
		if m.sourcePath != "" {
			btnSrc = fmt.Sprintf("[ Source: %s ]", m.sourcePath)
		}

		btnDst := "[ Select Destination Folder ]"
		if m.destPath != "" {
			btnDst = fmt.Sprintf("[ Dest: %s ]", m.destPath)
		}
		
		btnNext := "[ NEXT > ]"

		// Highlight active button
		activeStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true)
		inactiveStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

		if m.activePathBtn == 0 {
			s += activeStyle.Render(btnSrc) + "\n"
		} else {
			s += inactiveStyle.Render(btnSrc) + "\n"
		}

		if m.activePathBtn == 1 {
			s += activeStyle.Render(btnDst) + "\n"
		} else {
			s += inactiveStyle.Render(btnDst) + "\n"
		}

		s += "\n"
		if m.activePathBtn == 2 {
			s += activeStyle.Render(btnNext)
		} else {
			s += inactiveStyle.Render(btnNext)
		}

		s += "\n\n(Use Tab to switch, Enter to select path using Windows Dialog)"

	case stepConfirm:
		s += titleStyle.Render("STEP 3: CONFIRMATION") + "\n\n"
		s += fmt.Sprintf("Source:      %s\n", m.sourcePath)
		s += fmt.Sprintf("Destination: %s\n", m.destPath)
		s += fmt.Sprintf("Mode:        %s\n", m.selectedMode.title)
		s += "\n"

		if m.selectedMode.destructive {
			s += warningStyle.Render("⚠️  WARNING: This mode will DELETE files from Source.") + "\n"
			s += warningStyle.Render("   (Move Mode operation)") + "\n\n"
		}

		s += lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("Equivalent Command:") + "\n"
		s += fmt.Sprintf("robocopy \"%s\" \"%s\" %s\n\n", m.sourcePath, m.destPath, m.selectedMode.flags)

		s += "Ready to execute? (Y/N)"

	case stepRunning:
		s += titleStyle.Render("RUNNING ROBOCOPY...") + "\n\n"
		s += "Please wait. Large transfers may take time...\n"
		s += "The application will update when finished."

	case stepDone:
		s += titleStyle.Render("DONE") + "\n\n"
		s += "Robocopy Output Summary:\n"
		s += pathBoxStyle.Render(m.output)
		s += "\n\nPress Q to quit."
	}

	return appStyle.Render(s)
}

// --- Commands & Windows Integration ---

type folderPickedMsg struct{ path string }
type robocopyResultMsg struct{ output string }

// pickFolder opens a Native Windows Folder Dialog using a PowerShell one-liner.
// This avoids using CGO or heavy GUI libraries.
func pickFolder(title string) tea.Cmd {
	return func() tea.Msg {
		psScript := fmt.Sprintf(`
		Add-Type -AssemblyName System.Windows.Forms
		$f = New-Object System.Windows.Forms.FolderBrowserDialog
		$f.Description = "%s"
		$f.ShowNewFolderButton = $true
		if ($f.ShowDialog() -eq "OK") { return $f.SelectedPath }
		`, title)

		cmd := exec.Command("powershell", "-Command", psScript)
		out, err := cmd.Output()
		if err != nil {
			return folderPickedMsg{path: ""}
		}
		return folderPickedMsg{path: strings.TrimSpace(string(out))}
	}
}

func runRobocopy(m model) tea.Cmd {
	return func() tea.Msg {
		// Construct args. Robocopy args are space separated.
		// Note: We need to parse the flag string into a slice for exec.Command
		flags := strings.Fields(m.selectedMode.flags)

		args := []string{m.sourcePath, m.destPath}
		args = append(args, flags...)

		cmd := exec.Command("robocopy", args...)
		output, _ := cmd.CombinedOutput() // Robocopy returns exit codes even on success, ignoring error here is okay-ish for a simple wrapper

		// Robocopy Exit Codes:
		// 0-7 = Success / Copy performed
		// 8+ = Failures
		// We just pass the text output to the view.

		return robocopyResultMsg{output: string(output)}
	}
}

func main() {
	if runtime.GOOS != "windows" {
		fmt.Printf("Error: This application is designed to run only on Windows. You are currently on %s.\n", runtime.GOOS)
		os.Exit(1)
	}

	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

