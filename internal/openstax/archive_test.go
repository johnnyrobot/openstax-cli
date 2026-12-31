package openstax

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// These synthetic fixtures model the fields the client reads. No requests
// leave the test, including requests to an unexpected URL.
type archiveTransport map[string]string

func (pages archiveTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := pages[req.URL.String()]
	if !ok || req.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request: %s %s", req.Method, req.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

const readerURL = "https://openstax.org/books/sample-science/pages/light"

func archiveClient(t *testing.T, pages archiveTransport) *Client {
	t.Helper()
	redirectCache(t)
	client := New(0)
	client.httpClient.Transport = pages
	return client
}

func TestArchiveBook(t *testing.T) {
	reader, err := os.ReadFile("testdata/reader.html")
	if err != nil {
		t.Fatal(err)
	}
	archive, err := os.ReadFile("testdata/archive.json")
	if err != nil {
		t.Fatal(err)
	}
	const base = "https://openstax.org/apps/archive/r12"
	client := archiveClient(t, archiveTransport{
		readerURL:                           string(reader),
		base + "/contents/book-id@3.1.json": string(archive),
	})
	got, err := client.ArchiveBook(t.Context(), Book{WebviewRexLink: readerURL})
	if err != nil {
		t.Fatal(err)
	}
	if got.ArchiveURL != base || got.ArchiveVersion != "r12" {
		t.Errorf("archive URL %q, version %q", got.ArchiveURL, got.ArchiveVersion)
	}
	if len(got.Tree.Contents) != 1 || len(got.Tree.Contents[0].Contents) != 2 {
		t.Fatalf("unexpected tree: %+v", got.Tree)
	}
	// Inspect the decorated nodes directly. FlattenPages recomputes depth and title.
	for i, want := range []struct{ slug, id, title string }{
		{"light", "p1", "Light"},
		{"waves", "p2", "Waves & Sound"},
	} {
		leaf := got.Tree.Contents[0].Contents[i]
		if leaf.OpenStaxPageURL != "https://openstax.org/books/sample-science/pages/"+want.slug ||
			leaf.ArchivePageURL != base+"/contents/book-id@3.1:"+want.id+".xhtml" ||
			leaf.Depth != 2 || leaf.TextTitle != want.title {
			t.Errorf("leaf %d: %+v, want depth 2 and %+v", i, leaf, want)
		}
	}
}

func TestArchiveBookInvalidState(t *testing.T) {
	const missing = "missing archive metadata in OpenStax page state"
	for _, tt := range []struct{ name, state, want string }{
		{"absent", "", "OpenStax preloaded state not found"},
		{"content", `{}`, "preloaded state has no content object"},
		{"book", `{"content":{}}`, "preloaded state has no content.book object"},
		{"id", `{"content":{"book":{"id":"","archiveVersion":"r12","contentVersion":"3.1"}}}`, missing},
		{"archive version", `{"content":{"book":{"id":"book-id","archiveVersion":"","contentVersion":"3.1"}}}`, missing},
		{"content version", `{"content":{"book":{"id":"book-id","archiveVersion":"r12","contentVersion":""}}}`, missing},
	} {
		t.Run(tt.name, func(t *testing.T) {
			page := "<script>window.__PRELOADED_STATE__ = " + tt.state + "</script>"
			client := archiveClient(t, archiveTransport{readerURL: page})
			_, err := client.ArchiveBook(t.Context(), Book{WebviewRexLink: readerURL})
			if err == nil || err.Error() != tt.want {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
		})
	}
}

func TestResolveBook(t *testing.T) {
	client := archiveClient(t, archiveTransport{
		CatalogURL: `{"books":[{"slug":"other","title":"Other"},{"slug":"sample-science","title":"Sample Science","webview_rex_link":"` + readerURL + `"}]}`,
	})
	for _, ref := range []string{"sample-science", "https://openstax.org/details/books/sample-science", "SAMPLE SCIENCE"} {
		t.Run(ref, func(t *testing.T) {
			got, err := client.ResolveBook(t.Context(), ref)
			if err != nil {
				t.Fatal(err)
			}
			if got.Slug != "sample-science" || got.WebviewRexLink != readerURL {
				t.Errorf("unexpected book: %+v", got)
			}
		})
	}
	if _, err := client.ResolveBook(t.Context(), "unknown"); err == nil || !strings.Contains(err.Error(), `book "unknown" not found`) {
		t.Errorf("unknown book: %v", err)
	}
}
