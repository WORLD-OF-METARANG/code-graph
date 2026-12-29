package scanner

import (
	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/safefs"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/WORLD-OF-METARANG/code-graph/indexer/internal/model"
)

var (
	reProtoService = regexp.MustCompile(`(?m)^\s*service\s+([A-Za-z0-9_]+)\s*\{`)
	reProtoRPC     = regexp.MustCompile(`(?m)^\s*rpc\s+([A-Za-z0-9_]+)\s*\(`)
	reSolContract  = regexp.MustCompile(`(?m)^\s*(?:contract|interface|library)\s+([A-Za-z0-9_]+)`)
	reTSExport     = regexp.MustCompile(`(?m)^\s*export\s+(?:async\s+)?(?:function|class|interface|type|const)\s+([A-Za-z0-9_]+)`)
)

func makeSymbolID(repo, relPath, kind, name string, line int) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%s:%d", repo, relPath, kind, name, line)))
	return "sym_" + hex.EncodeToString(h[:8])
}

// ScanRepositoryConcurrent extracts AST/contract symbols across Go, TypeScript, Protobuf, and Solidity using a bounded worker pool.
func ScanRepositoryConcurrent(repoID, rootDir string, workers int) ([]model.Symbol, error) {
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	var candidateFiles []string
	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		canonRoot, canonErr := safefs.CanonicalRoot(rootDir)
		if canonErr != nil {
			return canonErr
		}
		if d.Type()&0o120000 != 0 && !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		if _, vErr := safefs.ValidateWithinRoot(canonRoot, path); vErr != nil {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "vendor" || name == "dist" || name == "Library" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		switch ext {
		case ".go", ".ts", ".tsx", ".proto", ".sol":
			if !strings.HasSuffix(d.Name(), ".d.ts") {
				candidateFiles = append(candidateFiles, path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	jobs := make(chan string, len(candidateFiles))
	results := make(chan []model.Symbol, len(candidateFiles))
	var wg sync.WaitGroup

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for fp := range jobs {
				rel, rErr := filepath.Rel(rootDir, fp)
				if rErr != nil {
					rel = fp
				}
				rel = filepath.ToSlash(rel)
				syms := extractFileSymbols(repoID, fp, rel)
				if len(syms) > 0 {
					results <- syms
				}
			}
		}()
	}

	for _, f := range candidateFiles {
		jobs <- f
	}
	close(jobs)
	wg.Wait()
	close(results)

	var all []model.Symbol
	for batch := range results {
		all = append(all, batch...)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].FilePath == all[j].FilePath {
			return all[i].StartLine < all[j].StartLine
		}
		return all[i].FilePath < all[j].FilePath
	})
	return all, nil
}

func extractFileSymbols(repoID, fullPath, relPath string) []model.Symbol {
	ext := strings.ToLower(filepath.Ext(fullPath))
	if ext == ".go" {
		return parseGoAST(repoID, fullPath, relPath)
	}
	raw, err := safefs.ReadRegularFile(fullPath)
	if err != nil || len(raw) > 2*1024*1024 {
		return nil
	}
	txt := string(raw)
	var out []model.Symbol

	switch ext {
	case ".proto":
		for _, m := range reProtoService.FindAllStringSubmatchIndex(txt, -1) {
			name := txt[m[2]:m[3]]
			line := 1 + strings.Count(txt[:m[0]], "\n")
			out = append(out, model.Symbol{
				ID:            makeSymbolID(repoID, relPath, "grpc_service", name, line),
				RepoID:        repoID,
				FilePath:      relPath,
				Name:          name,
				QualifiedName: repoID + "::" + name,
				Kind:          "grpc_service",
				Language:      "protobuf",
				Signature:     "service " + name,
				StartLine:     line,
				EndLine:       line,
			})
		}
		for _, m := range reProtoRPC.FindAllStringSubmatchIndex(txt, -1) {
			name := txt[m[2]:m[3]]
			line := 1 + strings.Count(txt[:m[0]], "\n")
			out = append(out, model.Symbol{
				ID:            makeSymbolID(repoID, relPath, "grpc_rpc", name, line),
				RepoID:        repoID,
				FilePath:      relPath,
				Name:          name,
				QualifiedName: repoID + "::rpc::" + name,
				Kind:          "grpc_rpc",
				Language:      "protobuf",
				Signature:     "rpc " + name,
				StartLine:     line,
				EndLine:       line,
			})
		}
	case ".sol":
		for _, m := range reSolContract.FindAllStringSubmatchIndex(txt, -1) {
			name := txt[m[2]:m[3]]
			line := 1 + strings.Count(txt[:m[0]], "\n")
			out = append(out, model.Symbol{
				ID:            makeSymbolID(repoID, relPath, "solidity_contract", name, line),
				RepoID:        repoID,
				FilePath:      relPath,
				Name:          name,
				QualifiedName: repoID + "::sol::" + name,
				Kind:          "solidity_contract",
				Language:      "solidity",
				Signature:     "contract " + name,
				StartLine:     line,
				EndLine:       line,
			})
		}
	case ".ts", ".tsx":
		for _, m := range reTSExport.FindAllStringSubmatchIndex(txt, -1) {
			name := txt[m[2]:m[3]]
			line := 1 + strings.Count(txt[:m[0]], "\n")
			out = append(out, model.Symbol{
				ID:            makeSymbolID(repoID, relPath, "ts_export", name, line),
				RepoID:        repoID,
				FilePath:      relPath,
				Name:          name,
				QualifiedName: repoID + ":" + relPath + "#" + name,
				Kind:          "ts_export",
				Language:      "typescript",
				Signature:     "export " + name,
				StartLine:     line,
				EndLine:       line,
			})
		}
	}
	return out
}

func parseGoAST(repoID, fullPath, relPath string) []model.Symbol {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, fullPath, nil, parser.ParseComments)
	if err != nil {
		return nil
	}
	pkgName := node.Name.Name
	var out []model.Symbol

	for _, decl := range node.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			start := fset.Position(d.Pos()).Line
			end := fset.Position(d.End()).Line
			doc := ""
			if d.Doc != nil {
				doc = strings.TrimSpace(d.Doc.Text())
				if len(doc) > 200 {
					doc = doc[:200]
				}
			}
			out = append(out, model.Symbol{
				ID:            makeSymbolID(repoID, relPath, "func", name, start),
				RepoID:        repoID,
				FilePath:      relPath,
				Name:          name,
				QualifiedName: fmt.Sprintf("%s/%s.%s", repoID, pkgName, name),
				Kind:          "func",
				Language:      "go",
				Signature:     fmt.Sprintf("func %s()", name),
				Docstring:     doc,
				StartLine:     start,
				EndLine:       end,
			})
		case *ast.GenDecl:
			if d.Tok == token.TYPE {
				for _, spec := range d.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						name := ts.Name.Name
						start := fset.Position(ts.Pos()).Line
						end := fset.Position(ts.End()).Line
						out = append(out, model.Symbol{
							ID:            makeSymbolID(repoID, relPath, "type", name, start),
							RepoID:        repoID,
							FilePath:      relPath,
							Name:          name,
							QualifiedName: fmt.Sprintf("%s/%s.%s", repoID, pkgName, name),
							Kind:          "type",
							Language:      "go",
							Signature:     fmt.Sprintf("type %s", name),
							StartLine:     start,
							EndLine:       end,
						})
					}
				}
			}
		}
	}
	return out
}
