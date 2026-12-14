package updates

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"yohaku"
	"yohaku/internal/updatefeed"
)

// Injected alongside MyGo's packageUpdateKey. A build without a key only
// offers the manual release page.
var publicKey string

const target = runtime.GOOS + "-" + runtime.GOARCH

func (r Release) CanInstall() bool {
	if publicKey == "" || r.Draft || r.Preview && !yohaku.Preview || !strings.HasPrefix(r.Tag, "v") || slices.Compare(version(r.Tag[1:]), version(yohaku.Version)) <= 0 {
		return false
	}
	base := updatefeed.Base(r.Tag[1:], target)
	var archive, manifest bool
	for _, a := range r.Assets {
		archive = archive || a.Name == base+".tar.gz"
		manifest = manifest || a.Name == base+".json"
	}
	// A portable Windows EXE may share a folder with unrelated files. Only
	// let MyGo replace the contents of an installation managed by Setup.
	suffix := packageSuffix()
	return archive && manifest && (suffix == "macos-"+runtime.GOARCH+".dmg" || suffix == "windows-"+runtime.GOARCH+"-setup.exe") && mygo.Updater.Enabled()
}

// Keep the bounded download separate from Install: MyGo can replace files
// immediately, so the editor must finish saving between those operations.
type source struct {
	manifest updatefeed.Manifest
	archive  []byte
}

func (s *source) Manifest(context.Context, bool) (io.ReadCloser, error) {
	b, err := json.Marshal(s.manifest)
	return io.NopCloser(bytes.NewReader(b)), err
}

func (s *source) Open(_ context.Context, name string) (io.ReadCloser, error) {
	if name != s.manifest.URL {
		return nil, errors.New("unexpected update archive")
	}
	return io.NopCloser(bytes.NewReader(s.archive)), nil
}

func fetch(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, errors.New(resp.Status)
	}
	return resp.Body, nil
}

func (r Release) Download(ctx context.Context, progress func(int)) (*mygo.Update, error) {
	if !r.CanInstall() {
		return nil, mygo.ErrUpdatesDisabled
	}
	root := Releases + "/download/" + r.Tag + "/"
	body, err := fetch(ctx, root+updatefeed.Base(r.Tag[1:], target)+".json")
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(body, 8192))
	body.Close()
	if err != nil {
		return nil, err
	}
	key, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil {
		return nil, err
	}
	m, err := updatefeed.Verify(data, key, r.Tag[1:], target, r.Preview)
	if err != nil {
		return nil, err
	}
	s := &source{manifest: m}
	mygo.Updater.SetSource(s)
	defer mygo.Updater.SetSource(nil)
	up, err := mygo.Updater.Check(ctx)
	if err != nil {
		return nil, err
	}
	if up == nil {
		return nil, errors.New("no newer update")
	}
	body, err = fetch(ctx, root+m.URL)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	s.archive = make([]byte, m.Size)
	for offset := 0; offset < len(s.archive); {
		end := min(offset+128*1024, len(s.archive))
		if _, err := io.ReadFull(body, s.archive[offset:end]); err != nil {
			return nil, err
		}
		offset = end
		progress(100 * offset / len(s.archive))
	}
	var extra [1]byte
	if n, err := body.Read(extra[:]); n != 0 || err != io.EOF {
		return nil, errors.New("unexpected update length")
	}
	// Install verifies the archive's Ed25519 signature before extracting it.
	return up, nil
}
