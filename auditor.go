package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Dependency is one declared dependency in one manifest.
type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Source  string `json:"source"`
	Kind    string `json:"kind"`
	License string `json:"license,omitempty"`
	Pinned  bool   `json:"pinned"`
	Dev     bool   `json:"dev,omitempty"`
}

type Duplicate struct {
	Name    string   `json:"name"`
	Source  string   `json:"source"`
	Count   int      `json:"count"`
	Version []string `json:"versions"`
}

type Divergence struct {
	Name     string   `json:"name"`
	Versions []string `json:"versions"`
	Sources  []string `json:"sources"`
}

type LicenseInfo struct {
	Source  string `json:"source"`
	Package string `json:"package"`
	License string `json:"license"`
}

type Report struct {
	Dir             string         `json:"dir"`
	Manifests       []string       `json:"manifests"`
	Dependencies    []Dependency   `json:"dependencies"`
	Duplicates      []Duplicate    `json:"duplicates"`
	Divergences     []Divergence   `json:"divergences"`
	Licenses        []LicenseInfo  `json:"licenses"`
	MissingLicense  []string       `json:"missing_license_manifests"`
	Unused          []Dependency   `json:"unused_apparent"`
	Unpinned        []Dependency   `json:"unpinned"`
	CodeFiles       int            `json:"code_files_scanned"`
	Total           int            `json:"total_dependencies"`
	UniqueNames     int            `json:"unique_names"`
	ByKind          map[string]int `json:"by_kind"`
	Warnings        []string       `json:"warnings"`
	UnusedHeuristic string         `json:"unused_heuristic"`
}

var manifestNames = []string{
	"package.json", "package-lock.json", "requirements.txt",
	"pyproject.toml", "Cargo.toml", "go.mod",
}

func normalizeName(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	n = strings.ReplaceAll(n, "_", "-")
	return n
}

// coreVersion strips range operators so ^4.17.21 and 4.17.21 compare equal,
// while 4.17.21 and 4.17.20 still diverge.
func coreVersion(v string) string {
	s := strings.TrimSpace(v)
	if s == "" || s == "*" || strings.EqualFold(s, "latest") || strings.EqualFold(s, "x") {
		return ""
	}
	s = strings.Split(s, ",")[0]
	s = strings.TrimSpace(s)
	for _, p := range []string{"===", "==", ">=", "<=", "!=", "~=", "^", "~", ">", "<", "=", "v"} {
		if strings.HasPrefix(s, p) {
			s = strings.TrimSpace(strings.TrimPrefix(s, p))
			break
		}
	}
	s = strings.TrimSuffix(s, ".*")
	if strings.Contains(s, "*") || strings.Contains(s, "x") && !regexp.MustCompile(`^\d`).MatchString(s) {
		return ""
	}
	// Drop build/pre-release suffixes for comparison of the numeric core.
	if i := strings.IndexAny(s, "+-"); i > 0 {
		s = s[:i]
	}
	return s
}

var exactSemver = regexp.MustCompile(`^\d+\.\d+\.\d+([-.+][0-9A-Za-z.-]+)?$`)

func isPinned(kind, version string) bool {
	v := strings.TrimSpace(version)
	if v == "" || v == "*" || strings.EqualFold(v, "latest") {
		return false
	}
	switch kind {
	case "pip":
		return strings.HasPrefix(v, "==") && !strings.HasSuffix(v, ".*")
	case "go":
		return regexp.MustCompile(`^v\d+\.\d+\.\d+`).MatchString(v)
	case "cargo":
		if strings.HasPrefix(v, "=") {
			return exactSemver.MatchString(strings.TrimSpace(strings.TrimPrefix(v, "=")))
		}
		// A full x.y.z declared in Cargo.toml is the most precise form the
		// manifest offers; Cargo itself still treats it as a caret range,
		// which the README states as a limitation.
		return exactSemver.MatchString(v)
	default: // npm
		return exactSemver.MatchString(v)
	}
}

func addDep(deps *[]Dependency, d Dependency) {
	d.Name = strings.TrimSpace(d.Name)
	d.Version = strings.TrimSpace(d.Version)
	if d.Name == "" {
		return
	}
	d.Pinned = isPinned(d.Kind, d.Version)
	*deps = append(*deps, d)
}

// ---------- package.json ----------

func parsePackageJSON(data []byte, source string) ([]Dependency, []LicenseInfo, error) {
	var raw struct {
		Name            string            `json:"name"`
		License         json.RawMessage   `json:"license"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		PeerDeps        map[string]string `json:"peerDependencies"`
		OptionalDeps    map[string]string `json:"optionalDependencies"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", source, err)
	}
	lic := licenseFromRaw(raw.License)
	var deps []Dependency
	var licenses []LicenseInfo
	if lic != "" {
		pkg := raw.Name
		if pkg == "" {
			pkg = "(projeto)"
		}
		licenses = append(licenses, LicenseInfo{Source: source, Package: pkg, License: lic})
	}
	for _, group := range []struct {
		m   map[string]string
		dev bool
	}{{raw.Dependencies, false}, {raw.DevDependencies, true}, {raw.PeerDeps, false}, {raw.OptionalDeps, false}} {
		for _, name := range sortedKeys(group.m) {
			addDep(&deps, Dependency{Name: name, Version: group.m[name], Source: source, Kind: "npm", Dev: group.dev})
		}
	}
	return deps, licenses, nil
}

func licenseFromRaw(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var obj struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Type)
	}
	var arr []struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &arr) == nil && len(arr) > 0 {
		parts := []string{}
		for _, a := range arr {
			if a.Type != "" {
				parts = append(parts, a.Type)
			}
		}
		return strings.Join(parts, " OR ")
	}
	return ""
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ---------- package-lock.json ----------

func parsePackageLock(data []byte, source string) ([]Dependency, []LicenseInfo, error) {
	var raw struct {
		Name     string `json:"name"`
		Packages map[string]struct {
			Version string          `json:"version"`
			License json.RawMessage `json:"license"`
			Dev     bool            `json:"dev"`
		} `json:"packages"`
		Dependencies map[string]struct {
			Version string `json:"version"`
			Dev     bool   `json:"dev"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", source, err)
	}
	var deps []Dependency
	var licenses []LicenseInfo
	if len(raw.Packages) > 0 {
		keys := make([]string, 0, len(raw.Packages))
		for k := range raw.Packages {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if key == "" {
				continue // the root project entry, not a dependency
			}
			name := key
			if i := strings.LastIndex(key, "node_modules/"); i >= 0 {
				name = key[i+len("node_modules/"):]
			}
			p := raw.Packages[key]
			lic := licenseFromRaw(p.License)
			addDep(&deps, Dependency{Name: name, Version: p.Version, Source: source, Kind: "npm", License: lic, Dev: p.Dev})
			if lic != "" {
				licenses = append(licenses, LicenseInfo{Source: source, Package: name, License: lic})
			}
		}
		return deps, licenses, nil
	}
	for _, name := range sortedKeys2(raw.Dependencies) {
		d := raw.Dependencies[name]
		addDep(&deps, Dependency{Name: name, Version: d.Version, Source: source, Kind: "npm", Dev: d.Dev})
	}
	return deps, licenses, nil
}

func sortedKeys2[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ---------- requirements.txt / PEP 508 ----------

var pep508Re = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*)\s*(\[[^\]]*\])?\s*(.*)$`)

func parseRequirementSpec(spec, source string, dev bool) (Dependency, bool) {
	s := strings.TrimSpace(spec)
	if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "-") {
		return Dependency{}, false
	}
	if i := strings.Index(s, ";"); i >= 0 { // environment marker
		s = strings.TrimSpace(s[:i])
	}
	if i := strings.Index(s, " @ "); i >= 0 { // direct URL reference
		name := strings.TrimSpace(s[:i])
		if m := pep508Re.FindStringSubmatch(name); m != nil {
			name = m[1]
		}
		d := Dependency{Name: name, Version: "@" + strings.TrimSpace(s[i+3:]), Source: source, Kind: "pip", Dev: dev}
		d.Pinned = false
		return d, true
	}
	m := pep508Re.FindStringSubmatch(s)
	if m == nil {
		return Dependency{}, false
	}
	d := Dependency{Name: m[1], Version: strings.ReplaceAll(strings.TrimSpace(m[3]), " ", ""), Source: source, Kind: "pip", Dev: dev}
	d.Pinned = isPinned("pip", d.Version)
	return d, true
}

func parseRequirements(data []byte, source string) ([]Dependency, []LicenseInfo, error) {
	var deps []Dependency
	joined := strings.ReplaceAll(string(data), "\\\n", " ")
	for _, line := range strings.Split(joined, "\n") {
		line = strings.TrimSpace(line)
		if i := strings.Index(line, " #"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if d, ok := parseRequirementSpec(line, source, false); ok {
			deps = append(deps, d)
		}
	}
	return deps, nil, nil
}

// ---------- TOML (simple, line based) ----------

var quotedRe = regexp.MustCompile(`"([^"]*)"|'([^']*)'`)

func quotedStrings(s string) []string {
	var out []string
	for _, m := range quotedRe.FindAllStringSubmatch(s, -1) {
		if m[1] != "" {
			out = append(out, m[1])
		} else {
			out = append(out, m[2])
		}
	}
	return out
}

func tomlKeyValue(line string) (string, string, bool) {
	i := strings.Index(line, "=")
	if i < 0 {
		return "", "", false
	}
	key := strings.Trim(strings.TrimSpace(line[:i]), `"'`)
	return key, strings.TrimSpace(line[i+1:]), true
}

func versionFromInlineTable(val string) string {
	// { version = "1.2.3", features = [...] } or {version="1.2"}
	re := regexp.MustCompile(`version\s*=\s*"([^"]*)"|version\s*=\s*'([^']*)'`)
	m := re.FindStringSubmatch(val)
	if m == nil {
		return ""
	}
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

func stripTomlComment(line string) string {
	inQuote := false
	for i, r := range line {
		if r == '"' {
			inQuote = !inQuote
		}
		if r == '#' && !inQuote {
			return strings.TrimSpace(line[:i])
		}
	}
	return strings.TrimSpace(line)
}

func parsePyproject(data []byte, source string) ([]Dependency, []LicenseInfo, error) {
	var deps []Dependency
	var licenses []LicenseInfo
	section := ""
	lines := strings.Split(string(data), "\n")
	projectName := "(projeto)"
	for i := 0; i < len(lines); i++ {
		line := stripTomlComment(lines[i])
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.Trim(line, "[]")
			continue
		}
		key, val, ok := tomlKeyValue(line)
		if !ok {
			continue
		}
		switch {
		case section == "project" && key == "name":
			if q := quotedStrings(val); len(q) > 0 {
				projectName = q[0]
			}
		case section == "project" && key == "license":
			lic := ""
			if strings.HasPrefix(val, "{") {
				re := regexp.MustCompile(`(?:text|file)\s*=\s*"([^"]*)"`)
				if m := re.FindStringSubmatch(val); m != nil {
					lic = m[1]
				}
			} else if q := quotedStrings(val); len(q) > 0 {
				lic = q[0]
			}
			if lic != "" {
				licenses = append(licenses, LicenseInfo{Source: source, Package: projectName, License: lic})
			}
		case (section == "project" && (key == "dependencies" || key == "optional-dependencies")) ||
			(section == "build-system" && key == "requires"):
			blob := val
			for !strings.Contains(blob, "]") && i+1 < len(lines) {
				i++
				blob += "\n" + stripTomlComment(lines[i])
			}
			for _, spec := range quotedStrings(blob) {
				if d, ok := parseRequirementSpec(spec, source, false); ok {
					deps = append(deps, d)
				}
			}
		case section == "tool.poetry.dependencies" || section == "tool.poetry.dev-dependencies" ||
			section == "tool.poetry.group.dev.dependencies":
			if normalizeName(key) == "python" {
				continue
			}
			version := ""
			if strings.HasPrefix(val, "{") {
				version = versionFromInlineTable(val)
				// Poetry "^1.2" means a range; keep it verbatim and
				// translate a bare version into an exact pin marker.
				if version != "" && !strings.HasPrefix(version, "^") && !strings.HasPrefix(version, "~") &&
					!strings.ContainsAny(version, "<>=*") {
					version = "==" + version
				}
			} else if q := quotedStrings(val); len(q) > 0 {
				version = q[0]
				if version != "" && !strings.HasPrefix(version, "^") && !strings.HasPrefix(version, "~") &&
					!strings.ContainsAny(version, "<>=*") {
					version = "==" + version
				}
			}
			dev := strings.Contains(section, "dev")
			addDep(&deps, Dependency{Name: key, Version: version, Source: source, Kind: "pip", Dev: dev})
		}
	}
	return deps, licenses, nil
}

func parseCargo(data []byte, source string) ([]Dependency, []LicenseInfo, error) {
	var deps []Dependency
	var licenses []LicenseInfo
	section := ""
	pkgName := "(projeto)"
	pendingLicense := ""
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := stripTomlComment(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.Trim(line, "[]")
			continue
		}
		key, val, ok := tomlKeyValue(line)
		if !ok {
			continue
		}
		isDeps := section == "dependencies" || section == "dev-dependencies" ||
			section == "build-dependencies" || strings.HasSuffix(section, ".dependencies") ||
			strings.HasSuffix(section, ".dev-dependencies") || strings.HasSuffix(section, ".build-dependencies")
		switch {
		case section == "package" && key == "name":
			if q := quotedStrings(val); len(q) > 0 {
				pkgName = q[0]
			}
		case section == "package" && key == "license":
			if q := quotedStrings(val); len(q) > 0 {
				pendingLicense = q[0]
			}
		case isDeps:
			// dotted form: serde.version = "1.0"
			name := key
			if strings.HasSuffix(key, ".version") {
				name = strings.TrimSuffix(key, ".version")
				if q := quotedStrings(val); len(q) > 0 {
					addDep(&deps, Dependency{Name: name, Version: q[0], Source: source, Kind: "cargo", Dev: strings.Contains(section, "dev")})
				}
				continue
			}
			version := ""
			if strings.HasPrefix(val, "{") {
				version = versionFromInlineTable(val)
			} else if q := quotedStrings(val); len(q) > 0 {
				version = q[0]
			}
			addDep(&deps, Dependency{Name: name, Version: version, Source: source, Kind: "cargo", Dev: strings.Contains(section, "dev")})
		}
	}
	if pendingLicense != "" {
		licenses = append(licenses, LicenseInfo{Source: source, Package: pkgName, License: pendingLicense})
	}
	return deps, licenses, nil
}

// ---------- go.mod ----------

func parseGoMod(data []byte, source string) ([]Dependency, []LicenseInfo, error) {
	var deps []Dependency
	inRequire := false
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if i := strings.Index(line, "//"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		if line == "require (" {
			inRequire = true
			continue
		}
		if inRequire && line == ")" {
			inRequire = false
			continue
		}
		var rest string
		if inRequire {
			rest = line
		} else if strings.HasPrefix(line, "require ") {
			rest = strings.TrimSpace(strings.TrimPrefix(line, "require "))
			if rest == "(" {
				inRequire = true
				continue
			}
		} else {
			continue
		}
		fields := strings.Fields(rest)
		if len(fields) >= 2 {
			addDep(&deps, Dependency{Name: fields[0], Version: fields[1], Source: source, Kind: "go"})
		}
	}
	return deps, nil, nil
}

// ---------- usage heuristic ----------

var codeExts = map[string]bool{
	".js": true, ".mjs": true, ".cjs": true, ".jsx": true, ".ts": true,
	".tsx": true, ".py": true, ".go": true, ".rs": true, ".rb": true,
	".java": true, ".php": true,
}

var importAliases = map[string][]string{
	"pyyaml": {"yaml"}, "pillow": {"pil"}, "scikit-learn": {"sklearn"},
	"beautifulsoup4": {"bs4"}, "python-dateutil": {"dateutil"},
}

func nameVariants(name string) []string {
	n := strings.ToLower(name)
	set := map[string]bool{n: true}
	base := n
	if i := strings.LastIndex(n, "/"); i >= 0 {
		base = n[i+1:]
		set[base] = true
	}
	set[strings.ReplaceAll(base, "-", "_")] = true
	set[strings.ReplaceAll(base, "_", "-")] = true
	set[strings.ReplaceAll(n, "-", "_")] = true
	for _, a := range importAliases[normalizeName(base)] {
		set[a] = true
	}
	out := make([]string, 0, len(set))
	for v := range set {
		if v != "" {
			out = append(out, v)
		}
	}
	sort.Strings(out)
	return out
}

func collectImportLines(dir string) ([]string, int) {
	var lines []string
	files := 0
	skipDirs := map[string]bool{
		".git": true, "node_modules": true, "vendor": true, "target": true,
		".venv": true, "venv": true, "__pycache__": true, "dist": true, "build": true,
	}
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] || (strings.HasPrefix(d.Name(), ".") && path != dir) {
				return filepath.SkipDir
			}
			return nil
		}
		if !codeExts[strings.ToLower(filepath.Ext(d.Name()))] {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 2<<20 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		files++
		inImportBlock := false
		for _, line := range strings.Split(string(data), "\n") {
			low := strings.ToLower(strings.TrimSpace(line))
			if strings.HasPrefix(low, "import (") || strings.HasPrefix(low, "import(") {
				inImportBlock = true
				lines = append(lines, low)
				continue
			}
			if inImportBlock {
				if low == ")" {
					inImportBlock = false
					continue
				}
				lines = append(lines, low)
				continue
			}
			if strings.Contains(low, "import") || strings.Contains(low, "require(") ||
				strings.HasPrefix(low, "use ") || strings.HasPrefix(low, "from ") ||
				strings.Contains(low, "extern crate") {
				lines = append(lines, low)
			}
		}
		return nil
	})
	return lines, files
}

func appearsUsed(name string, importLines []string) bool {
	for _, variant := range nameVariants(name) {
		for _, line := range importLines {
			if strings.Contains(line, variant) {
				return true
			}
		}
	}
	return false
}

// ---------- scan ----------

func scanDir(dir string) (Report, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return Report{}, fmt.Errorf("pasta não encontrada: %s", dir)
	}
	if !info.IsDir() {
		return Report{}, fmt.Errorf("não é uma pasta: %s", dir)
	}
	rep := Report{
		Dir: dir, Manifests: []string{}, Dependencies: []Dependency{},
		Duplicates: []Duplicate{}, Divergences: []Divergence{},
		Licenses: []LicenseInfo{}, MissingLicense: []string{},
		Unused: []Dependency{}, Unpinned: []Dependency{},
		ByKind: map[string]int{}, Warnings: []string{},
		UnusedHeuristic: "heurística: o nome (ou variante com -/_ e apelidos comuns) não aparece em nenhuma linha de import/require/use do código; pode haver falsos positivos (uso dinâmico, CLI, plugins) e falsos negativos (nome citado sem uso real)",
	}
	parsers := map[string]func([]byte, string) ([]Dependency, []LicenseInfo, error){
		"package.json": parsePackageJSON, "package-lock.json": parsePackageLock,
		"requirements.txt": parseRequirements, "pyproject.toml": parsePyproject,
		"Cargo.toml": parseCargo, "go.mod": parseGoMod,
	}
	licenseByManifest := map[string]bool{}
	for _, name := range manifestNames {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		rep.Manifests = append(rep.Manifests, name)
		deps, licenses, err := parsers[name](data, name)
		if err != nil {
			rep.Warnings = append(rep.Warnings, err.Error())
			continue
		}
		rep.Dependencies = append(rep.Dependencies, deps...)
		rep.Licenses = append(rep.Licenses, licenses...)
		if len(licenses) > 0 {
			licenseByManifest[name] = true
		}
	}
	if len(rep.Manifests) == 0 {
		rep.Warnings = append(rep.Warnings, "nenhum manifesto conhecido na raiz da pasta (package.json, package-lock.json, requirements.txt, pyproject.toml, Cargo.toml, go.mod)")
	}
	for _, m := range rep.Manifests {
		if !licenseByManifest[m] {
			rep.MissingLicense = append(rep.MissingLicense, m)
		}
	}

	sort.Slice(rep.Dependencies, func(i, j int) bool {
		a, b := rep.Dependencies[i], rep.Dependencies[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if normalizeName(a.Name) != normalizeName(b.Name) {
			return normalizeName(a.Name) < normalizeName(b.Name)
		}
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		return a.Version < b.Version
	})
	sort.Slice(rep.Licenses, func(i, j int) bool {
		if rep.Licenses[i].Source != rep.Licenses[j].Source {
			return rep.Licenses[i].Source < rep.Licenses[j].Source
		}
		return rep.Licenses[i].Package < rep.Licenses[j].Package
	})

	rep.Total = len(rep.Dependencies)
	unique := map[string]bool{}
	for _, d := range rep.Dependencies {
		unique[normalizeName(d.Name)] = true
		rep.ByKind[d.Kind]++
		if !d.Pinned {
			rep.Unpinned = append(rep.Unpinned, d)
		}
	}
	rep.UniqueNames = len(unique)

	// Duplicates: same package declared more than once in the same manifest.
	type dupKey struct{ source, name string }
	dupGroups := map[dupKey][]Dependency{}
	for _, d := range rep.Dependencies {
		k := dupKey{d.Source, normalizeName(d.Name)}
		dupGroups[k] = append(dupGroups[k], d)
	}
	for k, group := range dupGroups {
		if len(group) < 2 {
			continue
		}
		versions := []string{}
		seen := map[string]bool{}
		for _, d := range group {
			if !seen[d.Version] {
				seen[d.Version] = true
				versions = append(versions, d.Version)
			}
		}
		sort.Strings(versions)
		rep.Duplicates = append(rep.Duplicates, Duplicate{Name: group[0].Name, Source: k.source, Count: len(group), Version: versions})
	}
	sort.Slice(rep.Duplicates, func(i, j int) bool {
		if rep.Duplicates[i].Source != rep.Duplicates[j].Source {
			return rep.Duplicates[i].Source < rep.Duplicates[j].Source
		}
		return rep.Duplicates[i].Name < rep.Duplicates[j].Name
	})

	// Divergences: same package, different core versions, across manifests.
	byName := map[string][]Dependency{}
	for _, d := range rep.Dependencies {
		byName[normalizeName(d.Name)] = append(byName[normalizeName(d.Name)], d)
	}
	for _, group := range byName {
		cores := map[string]bool{}
		sources := map[string]bool{}
		declared := map[string]bool{}
		for _, d := range group {
			if c := coreVersion(d.Version); c != "" {
				cores[c] = true
				declared[d.Version] = true
			}
			sources[d.Source] = true
		}
		if len(cores) >= 2 && len(sources) >= 2 {
			versions := make([]string, 0, len(declared))
			for v := range declared {
				versions = append(versions, v)
			}
			sort.Strings(versions)
			srcs := make([]string, 0, len(sources))
			for s := range sources {
				srcs = append(srcs, s)
			}
			sort.Strings(srcs)
			rep.Divergences = append(rep.Divergences, Divergence{Name: group[0].Name, Versions: versions, Sources: srcs})
		}
	}
	sort.Slice(rep.Divergences, func(i, j int) bool { return rep.Divergences[i].Name < rep.Divergences[j].Name })

	// Apparent non-use. With no code files there is nothing to judge.
	importLines, codeFiles := collectImportLines(dir)
	rep.CodeFiles = codeFiles
	if codeFiles == 0 {
		rep.Warnings = append(rep.Warnings, "nenhum arquivo de código encontrado: uso aparente não avaliado")
	} else {
		// One entry per unused name, preferring a hand-written manifest
		// over the lockfile as the representative source.
		best := map[string]Dependency{}
		order := []string{}
		for _, d := range rep.Dependencies {
			key := normalizeName(d.Name)
			cur, ok := best[key]
			if !ok {
				best[key] = d
				order = append(order, key)
			} else if cur.Source == "package-lock.json" && d.Source != "package-lock.json" {
				best[key] = d
			}
		}
		for _, key := range order {
			d := best[key]
			if !appearsUsed(d.Name, importLines) {
				rep.Unused = append(rep.Unused, d)
			}
		}
	}
	return rep, nil
}
