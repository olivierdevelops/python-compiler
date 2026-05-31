package orchusecases

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"pythoncompiler/domain"
)

// ReadFn reads the file at path, reporting whether it was found. It is the
// single filesystem capability the bundler is given — everything else here is
// pure string and path logic.
type ReadFn func(path string) (string, bool)

// BundleImpl follows a program's local import graph and discovers every
// reachable module. Dependencies come before the modules that import them, so
// the entry module — the one with the bottom-level main() call — lands last.
// Imports that don't resolve to a sibling .py file (stdlib, third-party) are
// left in place and ignored by the compiler, exactly as a single-file program
// would treat them. The discovered set is handed to the program lowering,
// which links the modules into one binary while preserving each module's own
// namespace and import-time init order.
type BundleImpl struct {
	read ReadFn
}

// MakeBundle wires a file-reading capability into the module bundler.
func MakeBundle(read ReadFn) *BundleImpl {
	return &BundleImpl{read: read}
}

// errEntryUnreadable is returned when the entry file itself cannot be read.
var errEntryUnreadable = errors.New("could not read the entry source file")

var (
	reFrom   = regexp.MustCompile(`^\s*from\s+([.\w]+)\s+import\b(.*)$`)
	reImport = regexp.MustCompile(`^\s*import\s+([.\w]+(?:\s*,\s*[.\w]+)*)`)
)

// Modules reads the entry file and every local module it (transitively)
// imports, returning them in dependency order (entry last), each tagged with
// a stable, C-safe ID derived from its path relative to the entry directory.
func (b *BundleImpl) Modules(entry string) (domain.Program, error) {
	code, ok := b.read(entry)
	if !ok {
		return domain.Program{}, errEntryUnreadable
	}
	s := &scan{
		read:     b.read,
		entryDir: filepath.Dir(entry),
		visited:  map[string]bool{},
		pathID:   map[string]string{},
		usedID:   map[string]bool{},
	}
	s.walk(entry, code)
	return domain.Program{Entry: s.idFor(entry), Modules: s.mods}, nil
}

// scan carries the depth-first traversal state: which paths have been
// visited, the ID assigned to each, and the modules collected so far.
type scan struct {
	read     ReadFn
	entryDir string
	visited  map[string]bool
	pathID   map[string]string
	usedID   map[string]bool
	mods     []domain.ModuleSource
}

// walk performs a post-order depth-first traversal of the import graph: it
// resolves a module's dependencies first, then records the module itself. The
// visited set keys on the cleaned path so a diamond import is included only
// once (a second copy would be a C redefinition) and cycles terminate.
func (s *scan) walk(path, code string) {
	key := filepath.Clean(path)
	if s.visited[key] {
		return
	}
	s.visited[key] = true

	dir := filepath.Dir(path)
	for _, name := range importNames(code) {
		dep := modulePath(dir, name)
		if dep == "" {
			continue
		}
		depCode, found := s.read(dep)
		if !found {
			continue // external module (stdlib / third-party): tolerated, ignored
		}
		s.walk(dep, depCode)
	}
	s.mods = append(s.mods, domain.ModuleSource{ID: s.idFor(path), Path: path, Code: code})
}

// idFor returns a stable, unique, C-safe identifier for a module path. IDs
// derive from the path relative to the entry directory so sibling files get
// readable names (arithmetic.py → "arithmetic") and sub-package files stay
// distinct (pkg/util.py → "pkg_util").
func (s *scan) idFor(path string) string {
	key := filepath.Clean(path)
	if id, ok := s.pathID[key]; ok {
		return id
	}
	base := sanitizeID(s.relName(path))
	id := base
	for n := 2; s.usedID[id]; n++ {
		id = fmt.Sprintf("%s_%d", base, n)
	}
	s.usedID[id] = true
	s.pathID[key] = id
	return id
}

func (s *scan) relName(path string) string {
	rel, err := filepath.Rel(s.entryDir, path)
	if err != nil {
		rel = filepath.Base(path)
	}
	return strings.TrimSuffix(rel, ".py")
}

// sanitizeID maps an arbitrary relative path into a valid C identifier:
// letters, digits and underscores survive, everything else (path
// separators, dots, dashes) becomes an underscore, and a leading digit is
// pushed back behind one.
func sanitizeID(rel string) string {
	var b strings.Builder
	for i, r := range rel {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '_':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			if i == 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "mod"
	}
	return b.String()
}

// importNames extracts the imported module names from a module's source,
// handling `import a, b`, `from pkg import x`, and relative `from . import m`.
func importNames(code string) []string {
	var names []string
	for _, line := range strings.Split(code, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i] // drop trailing comment
		}
		if m := reFrom.FindStringSubmatch(line); m != nil {
			module := m[1]
			if strings.Trim(module, ".") == "" {
				// `from . import a, b` — the imported items are the modules.
				names = append(names, importedItems(m[2])...)
			} else {
				names = append(names, module)
			}
			continue
		}
		if m := reImport.FindStringSubmatch(line); m != nil {
			for _, part := range strings.Split(m[1], ",") {
				names = append(names, strings.TrimSpace(part))
			}
		}
	}
	return names
}

// importedItems parses the comma-separated tail of a `from . import a, b as c`
// clause into bare module names.
func importedItems(tail string) []string {
	var out []string
	for _, part := range strings.Split(tail, ",") {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		out = append(out, fields[0]) // ignore any "as alias"
	}
	return out
}

// modulePath turns a (possibly dotted or relative) module name into the path
// of its sibling .py file, relative to the importing module's directory.
// Dotted names map onto sub-directories; leading dots (relative imports)
// resolve against the same directory.
func modulePath(dir, name string) string {
	name = strings.TrimLeft(name, ".")
	if name == "" {
		return ""
	}
	rel := strings.ReplaceAll(name, ".", string(filepath.Separator)) + ".py"
	return filepath.Join(dir, rel)
}
