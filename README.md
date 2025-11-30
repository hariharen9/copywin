#  CopyWin - The Ultimate Robocopy TUI 🚀

<p align="center">
A sleek, modern TUI (Terminal User Interface) for <code>robocopy.exe</code> on Windows, built with Go and the charming <a href="https://github.com/charmbracelet/bubbletea">Bubble Tea</a> framework.
</p>
<p align="center">
  <strong>Say goodbye to cryptic flags and hello to intuitive file copying!</strong>
</p>

---

## 🌟 What is Copywin?

`robocopy` is an incredibly powerful file copying tool, but its command-line interface can be daunting. `copywin` wraps `robocopy` in a user-friendly, wizard-style interface that guides you through the process, from selecting a copy mode to picking your source and destination folders.

It's designed to be:
*   **Intuitive:** No more `/?`! Every option has a clear, concise description.
*   **Safe:** Destructive operations like mirroring or moving files come with clear warnings.
*   **Powerful:** Access a curated list of both common and advanced `robocopy` presets.
*   **Lightweight:** A single, portable binary with no installer needed.

## ✨ Features

-   **Interactive Wizard:** A step-by-step process to build your `robocopy` command.
-   **Native Folder Picker:** Uses a native Windows dialog to select folders, avoiding clumsy path typing.
-   **Standard & Advanced Modes:** Toggle between a simple list for everyday tasks and an advanced list for power users.
-   **Destructive Operation Warnings:** A final confirmation screen warns you before any files are deleted.
-   **Equivalent Command Preview:** See the exact `robocopy` command that will be executed before you run it.

## 🛠️ How to Use

### Prerequisites
-   Go 1.18+ installed on your Windows machine.
-   `robocopy.exe` (included in all modern Windows versions).

### Build & Run
1.  **Clone the repository (or download `main.go`):**
    ```sh
    git clone https://github.com/your-username/copywin.git
    cd copywin
    ```
2.  **Run the application:**
    ```sh
    go run main.go
    ```
3.  **Or, build a standalone executable:**
    ```sh
    go build -o copywin.exe
    ```
    And then run `./copywin.exe`.

## 🗂️ Operation Modes

`copywin` comes with a large set of pre-configured modes. Press `a` in the application to toggle between Standard and Advanced modes.

### Standard Modes

| Title                             | Description                                                                      |
| --------------------------------- | -------------------------------------------------------------------------------- |
| 🚀 Fast Update (Standard)         | Copy new/changed files only. High speed (64 threads). Safe: No deletions.        |
| 🛡️ Full Archive (Timestamps+ACLs)  | Preserves Original Creation Dates & Security Permissions. Best for full backups.   |
| 🆕 Add Missing Only (No Overwrite)| Only copies files that do not exist in destination. Ignores newer/changed files. |
| 🚚 Move Files (Delete Source)     | Moves files to destination. **WARNING: Source files are DELETED after copy.**     |
| 🌐 Network Resilient (Restartable)| Resumes if connection drops (VPN/Wi-Fi). Slower, but reliable.                  |
| 📦 Large File Optimized (Unbuffered)| Best for Movies, ISOs, VHDs (>1GB). Bypasses RAM cache to prevent freezing.       |
| 📅 Recent Files Only (Last 7 Days) | Only copies files modified in the last 7 days. Good for weekly syncs.           |
| 🏗️ Structure Only (No Files)       | Copies the folder tree structure but NO files. Good for setting up project skeletons. |
| 📄 Documents Only (*.pdf *.docx)   | Filters for office documents and text files only.                                |
| 🐌 Bandwidth Saver (Slow Network) | Adds a gap between packets to let other traffic pass. Prevents choking the network. |
| 🔄 Sync (Mirror)                 | Mirrors source to destination. **DELETES files in destination if not in source.**   |
| 💾 FAT32 Target                   | For copying to FAT32 drives. Removes unsupported file attributes.               |
| 🧹 Exclude Junk                   | Excludes common junk files and folders (Thumbs.db, $RECYCLE.BIN).             |

### Advanced Modes

| Title                           | Description                                                                          |
| ------------------------------- | ------------------------------------------------------------------------------------ |
| 💣 Sync with Backup             | Mirrors, but moves deleted files to `C:\robocopy_backups\`. **Requires admin rights.**  |
| 🔒 ACL Security Sweep          | Applies security settings (ACLs) from source to destination without recopying data.  |
| 👑 Ownership Fix-up            | Applies file ownership from source to destination without recopying data.              |
| 🐢 Extreme Throttle (1Mbit/s)  | For very slow networks. Throttles to ~1Mbit/s. Very slow.                             |
| 🚀 Aggressive Retry             | For very unstable connections. Retries 100 times with 10s waits.                       |
| ⏳ Timestamp-only Update       | Updates file timestamps at destination to match source, without recopying file data.   |
| 🚫 Exclude System/Hidden Files  | Excludes files with System or Hidden attributes set.                                   |
| 📥 Archive Attribute Backup     | Copies only files with the Archive attribute, then resets it on the source. Classic backup strategy. |
| 💀 Create Ghost Tree            | Creates a directory structure with 0-byte files. Useful for testing paths or permissions. |
| 🔐 Copy Encrypted Files (Raw)   | Copies EFS encrypted files in their raw, encrypted state. Requires matching certificates on destination. |


## Dependencies

`copywin` is built with the help of these amazing libraries:
-   [Bubble Tea](https://github.com/charmbracelet/bubbletea) - The TUI framework.
-   [Lip Gloss](https://github.com/charmbracelet/lipgloss) - For styling the UI.

---
Made with ❤️ and Go.
