package callconstraints

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"database/sql"
	"io"
	"net/http"
	"strings"
	"sync"

	projectengine "example.com/callconstraints/engine"
	"example.com/callconstraints/factpath"
	sitter "github.com/tree-sitter/go-tree-sitter"
)

type Tracker struct{ stopOnce sync.Once }

var helpers struct{ once sync.Once }

// HelperTokens exercises a field on an anonymous package-level struct.
func HelperTokens() { helpers.once.Do(func() {}) }

type fileTokens struct{ once sync.Once }
type fileComparer struct{ lines map[string]*fileTokens }

// LinesOf exercises a field on a value obtained from a map lookup.
func (fc *fileComparer) LinesOf(name string) {
	ft := fc.lines[name]
	if ft == nil {
		ft = &fileTokens{}
		fc.lines[name] = ft
	}
	ft.once.Do(func() {})
}

type HTTPWrapper struct{ http.Client }

// WrapperDo preserves a promoted standard-library method.
func WrapperDo(wrapper *HTTPWrapper, request *http.Request) { _, _ = wrapper.Do(request) }

// Close exercises a typed field receiver whose method is absent from the API catalog.
func (t *Tracker) Close() { t.stopOnce.Do(func() {}) }

// ByteReader retains the bytes package identity.
func ByteReader(data []byte) io.Reader { return bytes.NewReader(data) }

// TextJoin cannot bind the imported project homonym.
func TextJoin(parts []string) string { return strings.Join(parts, " ") }

// PathJoin is the positive project import.
func PathJoin(parts ...string) string { return factpath.Join(parts...) }

// QueryNodes retains a missing external return-type boundary.
func QueryNodes(q *sitter.Query, root *sitter.Node) {
	qc := sitter.NewQueryCursor()
	defer qc.Close()
	matches := qc.Matches(q, root, nil)
	for m := matches.Next(); m != nil; m = matches.Next() {
	}
}

type Store struct{}

// Query is an in-memory operation with the same name as SQL methods.
func (*Store) Query(kind, scope, name, extra string) []string { return nil }

type Engine struct{ store *Store }

type Server struct{ eng *Engine }

type CrossServer struct{ eng *projectengine.Engine }

// CapturedCrossQuery preserves both captured receiver and cross-package return identities.
func (s *CrossServer) CapturedCrossQuery() func() []string {
	return func() []string {
		store := s.eng.Store()
		return store.Query("symbol", "", "name", "")
	}
}

// CapturedQuery exercises an outer receiver captured by a callback.
func (s *Server) CapturedQuery() func() []string {
	return func() []string {
		store := s.eng.Store()
		return store.Query("symbol", "", "name", "")
	}
}

// Store returns the declared project receiver.
func (e *Engine) Store() *Store { return e.store }

// StoreQuery exercises a method-produced local receiver.
func StoreQuery(engine *Engine, name string) []string {
	store := engine.Store()
	return store.Query("symbol", "", name, "")
}

// ArchiveNext is a positive archive receiver call.
func ArchiveNext(reader *tar.Reader) { _, _ = reader.Next() }

// ArchiveReader is a positive archive factory call.
func ArchiveReader(input io.Reader) *tar.Reader { return tar.NewReader(input) }

// GzipReader is a positive compression factory call.
func GzipReader(input io.Reader) (*gzip.Reader, error) { return gzip.NewReader(input) }

// DatabaseQuery is a positive SQL receiver call.
func DatabaseQuery(db *sql.DB, query string) { _, _ = db.Query(query) }

// HttpDo is a positive HTTP receiver call.
func HttpDo(client *http.Client, request *http.Request) { _, _ = client.Do(request) }
