**Smart File Organiser (Go)**

A simple command-line tool written in Go that organises files in a directory
based on configurable rules defined in a JSON file.

This project was built to demonstrate my understanding of core Go concepts such
as file handling, JSON parsing, and building basic CLI programs.

---

**What the program does**

- Scans a target folder provided via the command line
- Reads file organisation rules from a `rules.json` configuration file
- Creates destination folders if they do not already exist
- Moves files into the appropriate folders based on their file extensions
- Prints each action to the terminal as it runs

---

**How it works**

1. The program reads the folder path from the command line
2. Organisation rules are loaded from `rules.json`
3. Each file in the folder is checked for its extension
4. Files are moved into matching folders
5. Folders are created automatically if required

---

**Example usage**

```bash
go run main.go <folder-path>
