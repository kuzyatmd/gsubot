package parser

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const defaultDriveFolder = "https://drive.google.com/drive/folders/1JHbci5iGZpXOwcbOz5zr2HCofKq8Crd_"

var (
	driveFolderRe = regexp.MustCompile(`drive\.google\.com/drive/folders/([a-zA-Z0-9_-]+)`)
	driveFileRe   = regexp.MustCompile(`drive\.google\.com/file/d/([a-zA-Z0-9_-]+)`)
	flipTitleRe   = regexp.MustCompile(`flip-entry-title">([^<]+)`)
	flipIDRe      = regexp.MustCompile(`/file/d/([a-zA-Z0-9_-]+)`)
)

// Source describes where faculty workbooks come from.
type Source struct {
	FacultyHint string
	URL         string
}

// LoadSources reads SCHEDULE_SOURCES or falls back to the FMiTP Google Drive folder.
func LoadSources() []Source {
	raw := strings.TrimSpace(os.Getenv("SCHEDULE_SOURCES"))
	if raw == "" {
		raw = "fmtp|" + defaultDriveFolder
	}
	var out []Source
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		hint, u, ok := strings.Cut(part, "|")
		if !ok {
			out = append(out, Source{URL: part})
			continue
		}
		out = append(out, Source{FacultyHint: strings.TrimSpace(hint), URL: strings.TrimSpace(u)})
	}
	return out
}

// Workbook is a local Excel file ready to be parsed.
type Workbook struct {
	Path        string
	FacultyHint string
}

// CollectWorkbooks downloads remote sources and lists local Excel files.
func CollectWorkbooks(inputDir string, sources []Source, log *slog.Logger) ([]Workbook, error) {
	if log == nil {
		log = slog.Default()
	}
	if err := os.MkdirAll(inputDir, 0o755); err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 45 * time.Second}
	var refs []Workbook

	for _, src := range sources {
		if strings.TrimSpace(src.URL) == "" {
			continue
		}
		downloaded, err := downloadSource(client, inputDir, src, log)
		if err != nil {
			log.Warn("failed to download schedule source", "url", src.URL, "error", err)
			continue
		}
		refs = append(refs, downloaded...)
	}

	local, err := listLocalWorkbooks(inputDir)
	if err != nil {
		return refs, err
	}
	refs = append(refs, local...)
	return uniqueWorkbooks(refs), nil
}

func listLocalWorkbooks(dir string) ([]Workbook, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Workbook
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "~$") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".xlsx" && ext != ".xls" {
			continue
		}
		hint := strings.TrimSuffix(name, filepath.Ext(name))
		out = append(out, Workbook{Path: filepath.Join(dir, name), FacultyHint: hint})
	}
	return out, nil
}

func uniqueWorkbooks(in []Workbook) []Workbook {
	seen := map[string]Workbook{}
	order := []string{}
	for _, w := range in {
		abs, err := filepath.Abs(w.Path)
		if err != nil {
			abs = w.Path
		}
		if prev, ok := seen[abs]; ok {
			if prev.FacultyHint == "" && w.FacultyHint != "" {
				seen[abs] = w
			}
			continue
		}
		seen[abs] = w
		order = append(order, abs)
	}
	out := make([]Workbook, 0, len(order))
	for _, k := range order {
		out = append(out, seen[k])
	}
	return out
}

func downloadSource(client *http.Client, inputDir string, src Source, log *slog.Logger) ([]Workbook, error) {
	u := strings.TrimSpace(src.URL)
	if m := driveFolderRe.FindStringSubmatch(u); m != nil {
		return downloadDriveFolder(client, inputDir, m[1], src.FacultyHint, log)
	}
	if m := driveFileRe.FindStringSubmatch(u); m != nil {
		path, err := downloadDriveFile(client, inputDir, m[1], src.FacultyHint+".xlsx")
		if err != nil {
			return nil, err
		}
		return []Workbook{{Path: path, FacultyHint: src.FacultyHint}}, nil
	}
	path, err := downloadURL(client, inputDir, u, src.FacultyHint)
	if err != nil {
		return nil, err
	}
	return []Workbook{{Path: path, FacultyHint: src.FacultyHint}}, nil
}

func downloadDriveFolder(client *http.Client, inputDir, folderID, hint string, log *slog.Logger) ([]Workbook, error) {
	listURL := "https://drive.google.com/embeddedfolderview?id=" + url.QueryEscape(folderID) + "#list"
	req, err := http.NewRequest(http.MethodGet, listURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gsubot-schedule/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("drive folder listing status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	html := string(body)
	titles := flipTitleRe.FindAllStringSubmatch(html, -1)
	ids := flipIDRe.FindAllStringSubmatch(html, -1)
	if len(ids) == 0 {
		return nil, fmt.Errorf("no files found in drive folder %s", folderID)
	}

	var out []Workbook
	for i, idm := range ids {
		name := "schedule.xlsx"
		if i < len(titles) {
			name = titles[i][1]
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".xlsx" && ext != ".xls" {
			log.Info("skipping non-excel drive file", "name", name)
			continue
		}
		path, err := downloadDriveFile(client, inputDir, idm[1], name)
		if err != nil {
			log.Warn("failed to download drive file", "name", name, "id", idm[1], "error", err)
			continue
		}
		fileHint := hint
		if fileHint == "" {
			fileHint = strings.TrimSuffix(name, filepath.Ext(name))
		}
		out = append(out, Workbook{Path: path, FacultyHint: fileHint})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("drive folder %s has no excel files", folderID)
	}
	return out, nil
}

func downloadDriveFile(client *http.Client, inputDir, fileID, name string) (string, error) {
	u := "https://drive.google.com/uc?export=download&id=" + url.QueryEscape(fileID)
	return downloadTo(client, u, filepath.Join(inputDir, sanitizeFileName(name)))
}

func downloadURL(client *http.Client, inputDir, rawURL, hint string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	name := filepath.Base(parsed.Path)
	if name == "" || name == "." || name == "/" {
		name = hint + ".xlsx"
	}
	if filepath.Ext(name) == "" {
		name += ".xlsx"
	}
	return downloadTo(client, rawURL, filepath.Join(inputDir, sanitizeFileName(name)))
}

func downloadTo(client *http.Client, rawURL, dest string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "gsubot-schedule/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download status %d", resp.StatusCode)
	}
	tmp := dest + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	_, copyErr := io.Copy(f, io.LimitReader(resp.Body, 32<<20))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return "", closeErr
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, nil
}

func sanitizeFileName(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	name = strings.ReplaceAll(name, string(os.PathSeparator), "_")
	if name == "" || name == "." {
		return "schedule.xlsx"
	}
	return name
}
