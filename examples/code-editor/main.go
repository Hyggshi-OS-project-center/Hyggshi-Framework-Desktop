package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/hyggshi/hfd"
)

//go:embed all:frontend/dist
var distFS embed.FS

// ── DTOs ──────────────────────────────────────────────────────────────────

type PickFileArgs struct {
	Title string `json:"title"`
}

type PickFileResult struct {
	Path     string `json:"path"`
	Canceled bool   `json:"canceled"`
}

type PickFolderArgs struct {
	Title string `json:"title"`
}

type PickFolderResult struct {
	Path     string `json:"path"`
	Canceled bool   `json:"canceled"`
}

type OpenFileArgs struct {
	Path string `json:"path"` // if empty, opens native file dialog
}

type OpenFileResult struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Language string `json:"language"`
	Size     int64  `json:"size"`
	Canceled bool   `json:"canceled"`
}

type SaveFileArgs struct {
	Path    string `json:"path"` // if empty, opens Save As dialog
	Content string `json:"content"`
}

type SaveFileResult struct {
	Path     string `json:"path"`
	Bytes    int    `json:"bytes"`
	Canceled bool   `json:"canceled"`
}

type FileNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"isDir"`
	Size     int64      `json:"size"`
	Language string     `json:"language,omitempty"`
	Children []FileNode `json:"children,omitempty"`
}

type ReadDirArgs struct {
	Path     string `json:"path"`
	MaxDepth int    `json:"maxDepth"` // default 3
}

type ReadDirResult struct {
	Root FileNode `json:"root"`
}

type ReadFileArgs struct {
	Path string `json:"path"`
}

type ReadFileResult struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Content  string `json:"content"`
	Language string `json:"language"`
	Size     int64  `json:"size"`
}

type WriteFileArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type WriteFileResult struct {
	Success bool  `json:"success"`
	Size    int64 `json:"size"`
}

type SetTitleArgs struct {
	Title string `json:"title"`
}

type SetTitleResult struct {
	Success bool `json:"success"`
}

type NotifyArgs struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type NotifyResult struct {
	Sent bool `json:"sent"`
}

type ClipboardSetArgs struct {
	Text string `json:"text"`
}

type ClipboardResult struct {
	Text    string `json:"text"`
	Success bool   `json:"success"`
}

type StatsArgs struct {
	Content string `json:"content"`
}

type StatsResult struct {
	Lines      int `json:"lines"`
	Words      int `json:"words"`
	Characters int `json:"characters"`
	Bytes      int `json:"bytes"`
}

type WindowControlArgs struct{}

type WindowControlResult struct {
	Success bool `json:"success"`
}

type WindowToggleResult struct {
	Maximized bool `json:"maximized"`
}

// ── Language Detection ────────────────────────────────────────────────────

func detectLanguage(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	base := strings.ToLower(filepath.Base(filename))

	// Known exact names
	switch base {
	case "dockerfile":
		return "dockerfile"
	case "makefile":
		return "makefile"
	case "go.mod", "go.sum":
		return "go"
	}

	switch ext {
	case ".go":
		return "go"
	case ".ts", ".tsx":
		return "typescript"
	case ".js", ".jsx", ".mjs", ".cjs":
		return "javascript"
	case ".json":
		return "json"
	case ".html", ".htm":
		return "html"
	case ".css":
		return "css"
	case ".scss", ".sass":
		return "scss"
	case ".less":
		return "less"
	case ".py":
		return "python"
	case ".rs":
		return "rust"
	case ".c", ".h":
		return "c"
	case ".cpp", ".cc", ".cxx", ".hpp":
		return "cpp"
	case ".java":
		return "java"
	case ".php":
		return "php"
	case ".rb":
		return "ruby"
	case ".sh", ".bash", ".zsh":
		return "shell"
	case ".sql":
		return "sql"
	case ".yaml", ".yml":
		return "yaml"
	case ".xml", ".svg":
		return "xml"
	case ".md", ".markdown":
		return "markdown"
	case ".ini", ".conf", ".toml":
		return "ini"
	default:
		return "plaintext"
	}
}

// ── App Implementation ───────────────────────────────────────────────────

type App struct{}

func (a *App) PickFile(args PickFileArgs) (PickFileResult, error) {
	if args.Title == "" {
		args.Title = "Open File"
	}
	path, ok, err := hfd.OpenFileDialog(hfd.FileDialogOptions{
		Title:    args.Title,
		StartDir: ".",
		Filters: []hfd.FileFilter{
			{Name: "All Supported Code", Patterns: []string{"*.go", "*.ts", "*.tsx", "*.js", "*.jsx", "*.json", "*.html", "*.css", "*.py", "*.rs", "*.md", "*.yaml", "*.yml", "*.sql", "*.c", "*.cpp"}},
			{Name: "All Files", Patterns: []string{"*"}},
		},
	})
	if err != nil {
		return PickFileResult{}, err
	}
	return PickFileResult{Path: path, Canceled: !ok}, nil
}

func (a *App) PickFolder(args PickFolderArgs) (PickFolderResult, error) {
	if args.Title == "" {
		args.Title = "Open Folder / Workspace"
	}
	path, ok, err := hfd.OpenFolderDialog(hfd.FolderDialogOptions{
		Title:    args.Title,
		StartDir: ".",
	})
	if err != nil {
		return PickFolderResult{}, err
	}
	return PickFolderResult{Path: path, Canceled: !ok}, nil
}

func (a *App) OpenFile(args OpenFileArgs) (OpenFileResult, error) {
	targetPath := args.Path
	if targetPath == "" {
		p, ok, err := hfd.OpenFileDialog(hfd.FileDialogOptions{
			Title: "Open File",
			Filters: []hfd.FileFilter{
				{Name: "All Files", Patterns: []string{"*"}},
			},
		})
		if err != nil {
			return OpenFileResult{}, err
		}
		if !ok {
			return OpenFileResult{Canceled: true}, nil
		}
		targetPath = p
	}

	data, err := os.ReadFile(targetPath)
	if err != nil {
		return OpenFileResult{}, fmt.Errorf("read file: %w", err)
	}

	name := filepath.Base(targetPath)
	lang := detectLanguage(name)

	return OpenFileResult{
		Path:     targetPath,
		Name:     name,
		Content:  string(data),
		Language: lang,
		Size:     int64(len(data)),
	}, nil
}

func (a *App) SaveFile(args SaveFileArgs) (SaveFileResult, error) {
	targetPath := args.Path
	if targetPath == "" {
		p, ok, err := hfd.SaveFileDialog(hfd.FileDialogOptions{
			Title:       "Save File",
			InitialName: "untitled.txt",
		})
		if err != nil {
			return SaveFileResult{}, err
		}
		if !ok {
			return SaveFileResult{Canceled: true}, nil
		}
		targetPath = p
	}

	if err := os.WriteFile(targetPath, []byte(args.Content), 0o644); err != nil {
		return SaveFileResult{}, fmt.Errorf("save file: %w", err)
	}

	return SaveFileResult{
		Path:     targetPath,
		Bytes:    len(args.Content),
		Canceled: false,
	}, nil
}

func (a *App) ReadDir(args ReadDirArgs) (ReadDirResult, error) {
	if args.Path == "" {
		wd, err := os.Getwd()
		if err != nil {
			return ReadDirResult{}, err
		}
		args.Path = wd
	}
	absPath, err := filepath.Abs(args.Path)
	if err != nil {
		return ReadDirResult{}, err
	}

	maxDepth := args.MaxDepth
	if maxDepth <= 0 {
		maxDepth = 3
	}

	rootNode := buildFileTree(absPath, 0, maxDepth)
	return ReadDirResult{Root: rootNode}, nil
}

func buildFileTree(dirPath string, currentDepth, maxDepth int) FileNode {
	name := filepath.Base(dirPath)
	node := FileNode{
		Name:     name,
		Path:     dirPath,
		IsDir:    true,
		Children: []FileNode{},
	}

	if currentDepth >= maxDepth {
		return node
	}

	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return node
	}

	for _, entry := range entries {
		entryName := entry.Name()
		// Skip hidden files, node_modules, .git, etc.
		if strings.HasPrefix(entryName, ".") || entryName == "node_modules" || entryName == "dist" || entryName == "build" {
			continue
		}

		childPath := filepath.Join(dirPath, entryName)
		if entry.IsDir() {
			childNode := buildFileTree(childPath, currentDepth+1, maxDepth)
			node.Children = append(node.Children, childNode)
		} else {
			info, _ := entry.Info()
			size := int64(0)
			if info != nil {
				size = info.Size()
			}
			node.Children = append(node.Children, FileNode{
				Name:     entryName,
				Path:     childPath,
				IsDir:    false,
				Size:     size,
				Language: detectLanguage(entryName),
			})
		}
	}

	// Sort: directories first, then alphabetically
	sort.Slice(node.Children, func(i, j int) bool {
		if node.Children[i].IsDir != node.Children[j].IsDir {
			return node.Children[i].IsDir
		}
		return strings.ToLower(node.Children[i].Name) < strings.ToLower(node.Children[j].Name)
	})

	return node
}

func (a *App) ReadFile(args ReadFileArgs) (ReadFileResult, error) {
	data, err := os.ReadFile(args.Path)
	if err != nil {
		return ReadFileResult{}, err
	}
	name := filepath.Base(args.Path)
	return ReadFileResult{
		Path:     args.Path,
		Name:     name,
		Content:  string(data),
		Language: detectLanguage(name),
		Size:     int64(len(data)),
	}, nil
}

func (a *App) WriteFile(args WriteFileArgs) (WriteFileResult, error) {
	if err := os.WriteFile(args.Path, []byte(args.Content), 0o644); err != nil {
		return WriteFileResult{Success: false}, err
	}
	return WriteFileResult{Success: true, Size: int64(len(args.Content))}, nil
}

func (a *App) SetTitle(args SetTitleArgs) (SetTitleResult, error) {
	err := hfd.SetTitle(args.Title)
	return SetTitleResult{Success: err == nil}, err
}

func (a *App) Notify(args NotifyArgs) (NotifyResult, error) {
	if args.Title == "" {
		args.Title = "HFD Code Editor"
	}
	err := hfd.Notify(args.Title, args.Body)
	return NotifyResult{Sent: err == nil}, nil
}

func (a *App) ClipboardSet(args ClipboardSetArgs) (ClipboardResult, error) {
	err := hfd.SetClipboard(args.Text)
	return ClipboardResult{Success: err == nil}, err
}

func (a *App) ClipboardGet(_ ClipboardSetArgs) (ClipboardResult, error) {
	txt, err := hfd.GetClipboard()
	return ClipboardResult{Text: txt, Success: err == nil}, err
}

func (a *App) Stats(args StatsArgs) (StatsResult, error) {
	content := args.Content
	lines := strings.Count(content, "\n")
	if len(content) > 0 && !strings.HasSuffix(content, "\n") {
		lines++
	}
	words := len(strings.Fields(content))
	chars := utf8.RuneCountInString(content)
	return StatsResult{
		Lines:      lines,
		Words:      words,
		Characters: chars,
		Bytes:      len(content),
	}, nil
}

func (a *App) WindowMinimize(_ WindowControlArgs) (WindowControlResult, error) {
	err := hfd.MinimizeWindow()
	return WindowControlResult{Success: err == nil}, err
}

func (a *App) WindowMaximize(_ WindowControlArgs) (WindowControlResult, error) {
	err := hfd.MaximizeWindow()
	return WindowControlResult{Success: err == nil}, err
}

func (a *App) WindowUnmaximize(_ WindowControlArgs) (WindowControlResult, error) {
	err := hfd.UnmaximizeWindow()
	return WindowControlResult{Success: err == nil}, err
}

func (a *App) WindowToggleMaximize(_ WindowControlArgs) (WindowToggleResult, error) {
	max, err := hfd.ToggleMaximize()
	return WindowToggleResult{Maximized: max}, err
}

func (a *App) WindowIsMaximized(_ WindowControlArgs) (WindowToggleResult, error) {
	max, err := hfd.IsMaximized()
	return WindowToggleResult{Maximized: max}, err
}

func (a *App) WindowClose(_ WindowControlArgs) (WindowControlResult, error) {
	err := hfd.CloseWindow()
	return WindowControlResult{Success: err == nil}, err
}

func (a *App) WindowStartDrag(_ WindowControlArgs) (WindowControlResult, error) {
	err := hfd.StartDrag()
	return WindowControlResult{Success: err == nil}, err
}

// ── Main ─────────────────────────────────────────────────────────────────

func main() {
	assets, err := fs.Sub(distFS, "frontend/dist")
	if err != nil {
		panic(err)
	}

	app := &App{}

	hfd.BindTyped("PickFile", app.PickFile)
	hfd.BindTyped("PickFolder", app.PickFolder)
	hfd.BindTyped("OpenFile", app.OpenFile)
	hfd.BindTyped("SaveFile", app.SaveFile)
	hfd.BindTyped("ReadDir", app.ReadDir)
	hfd.BindTyped("ReadFile", app.ReadFile)
	hfd.BindTyped("WriteFile", app.WriteFile)
	hfd.BindTyped("SetTitle", app.SetTitle)
	hfd.BindTyped("Notify", app.Notify)
	hfd.BindTyped("ClipboardSet", app.ClipboardSet)
	hfd.BindTyped("ClipboardGet", app.ClipboardGet)
	hfd.BindTyped("Stats", app.Stats)
	hfd.BindTyped("WindowMinimize", app.WindowMinimize)
	hfd.BindTyped("WindowMaximize", app.WindowMaximize)
	hfd.BindTyped("WindowUnmaximize", app.WindowUnmaximize)
	hfd.BindTyped("WindowToggleMaximize", app.WindowToggleMaximize)
	hfd.BindTyped("WindowIsMaximized", app.WindowIsMaximized)
	hfd.BindTyped("WindowClose", app.WindowClose)
	hfd.BindTyped("WindowStartDrag", app.WindowStartDrag)

	if err := hfd.Run(hfd.Options{
		Title:     "HFD Code Editor",
		Width:     1280,
		Height:    850,
		Frameless: true,
		Assets:    assets,
		Debug:     true,
	}); err != nil {
		log.Println("hfd code-editor error:", err)
		os.Exit(1)
	}
}
