package jellyfin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
)

const testToken = "abc123"

// newTestServer mimics Jellyfin 12: only the MediaBrowser Authorization scheme is accepted.
func newTestServer(t *testing.T, gotPaths *[]string) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != `MediaBrowser Token="`+testToken+`"` {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		if gotPaths != nil {
			*gotPaths = append(*gotPaths, r.Method+" "+r.URL.Path)
		}

		switch r.URL.Path {
		case "/Library/VirtualFolders":
			_, _ = w.Write([]byte(`[{"Name":"Filmes","Locations":["/storage/media/plex/Movies"]}]`))
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
}

func TestAPIClientAuth(t *testing.T) {
	var paths []string
	srv := newTestServer(t, &paths)
	defer srv.Close()

	c := newAPIClient(srv.URL, testToken, zerolog.Nop())

	if err := c.Available(); err != nil {
		t.Fatalf("Available() with valid token: %v", err)
	}

	libs, err := c.Libraries()
	if err != nil {
		t.Fatalf("Libraries(): %v", err)
	}
	if len(libs) != 1 || libs[0].Path != "/storage/media/plex/Movies/" {
		t.Fatalf("unexpected libraries: %+v", libs)
	}

	if err := c.Scan("/storage/media/plex/Movies/X"); err != nil {
		t.Fatalf("Scan(): %v", err)
	}

	want := []string{"GET /System/Info", "GET /Library/VirtualFolders", "POST /Library/Media/Updated"}
	if len(paths) != len(want) {
		t.Fatalf("paths = %v, want %v", paths, want)
	}
	for i := range want {
		if paths[i] != want[i] {
			t.Fatalf("paths = %v, want %v", paths, want)
		}
	}
}

func TestAPIClientInvalidToken(t *testing.T) {
	srv := newTestServer(t, nil)
	defer srv.Close()

	c := newAPIClient(srv.URL, "wrong", zerolog.Nop())
	if err := c.Available(); err == nil {
		t.Fatal("expected error for invalid token")
	}
}
