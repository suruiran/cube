package action

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/suruiran/cube"
)

type _RoFsAdminChecker struct {
	secret    []byte
	fsdir     string
	header    string
	filesize  int64
	wtest     sync.Once
	haswp     bool
	usedfiles sync.Map
}

func (ac *_RoFsAdminChecker) Do(ctx context.Context, cli *http.Client, req *http.Request) (*http.Response, error) {
	if cli == nil {
		cli = http.DefaultClient
	}
	cleanup, err := ac.make(req)
	if err != nil {
		return nil, err
	}
	defer cleanup()
	return cli.Do(req)
}

var (
	filenameRegexp = regexp.MustCompile(`^[a-z0-9]{12}$`)
)

func (ac *_RoFsAdminChecker) make(req *http.Request) (func(), error) {
	filename := ""
	fullpath := ""
	for {
		filename = string(cube.RandChoices(cube.LowerAsciiChars, 12))
		fullpath = filepath.Join(ac.fsdir, filename)
		if _, err := os.Stat(fullpath); os.IsNotExist(err) {
			break
		}
	}

	fobj, err := os.OpenFile(fullpath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return nil, fmt.Errorf("action.FsAdminChecker: create file error: %w", err)
	}
	defer fobj.Close() //nolint:errcheck

	cleanup := func() { _ = os.Remove(fullpath) }

	buf := cube.RandChoices(cube.AsciiChars, int(ac.filesize))
	_, err = fobj.Write(buf)
	if err != nil {
		return nil, fmt.Errorf("action.FsAdminChecker: write file error: %w", err)
	}

	fnhash := hmac.New(sha256.New, ac.secret)
	fnhash.Write([]byte(filename))
	fnhash.Write([]byte(req.URL.Path))

	fchash := hmac.New(sha256.New, ac.secret)
	fchash.Write(buf)

	req.Header.Set(
		ac.header,
		fmt.Sprintf("%s:%s:%s",
			base64.RawURLEncoding.EncodeToString(fnhash.Sum(nil)),
			filename,
			base64.RawURLEncoding.EncodeToString(fchash.Sum(nil)),
		),
	)

	return cleanup, nil
}

func equalbytes(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}

func (ac *_RoFsAdminChecker) Check(ctx context.Context, ip string, req *http.Request) error {
	ac.wtest.Do(func() {
		fullpath := filepath.Join(ac.fsdir, fmt.Sprintf(".wtest.%d", time.Now().UnixMilli()))
		fobj, err := os.OpenFile(fullpath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err != nil {
			cube.FlyAsSwallow(func() {
				for {
					time.Sleep(time.Minute * 2)
					ac.usedfiles.Range(func(key, value any) bool {
						fn := key.(string)
						at := value.(time.Time)
						if time.Since(at) > time.Minute {
							ac.usedfiles.Delete(fn)
						}
						return true
					})
				}
			})
			return
		}
		defer fobj.Close()  //nolint:errcheck
		os.Remove(fullpath) //nolint:errcheck
		ac.haswp = true
	})

	if ac.haswp {
		return fmt.Errorf("FsAdminChecker: I has the write permission, so reject all requests")
	}

	header := req.Header.Get(ac.header)
	if header == "" {
		return fmt.Errorf("FsAdminChecker: empty header")
	}
	parts := strings.SplitN(header, ":", 3)
	if len(parts) != 3 {
		return fmt.Errorf("FsAdminChecker: bad header format")
	}
	clifnhval, filename, clifchval := parts[0], parts[1], parts[2]
	if !filenameRegexp.MatchString(filename) {
		return fmt.Errorf("FsAdminChecker: bad filename format")
	}

	// check filename hash
	clifnhvalbytes, err := base64.RawURLEncoding.DecodeString(clifnhval)
	if err != nil {
		return fmt.Errorf("FsAdminChecker: bad filename hash format")
	}
	fnhash := hmac.New(sha256.New, ac.secret)
	fnhash.Write([]byte(filename))
	fnhash.Write([]byte(req.URL.Path))
	if !equalbytes(fnhash.Sum(nil), clifnhvalbytes) {
		return fmt.Errorf("FsAdminChecker: filename hash not match")
	}
	clifchvalbytes, err := base64.RawURLEncoding.DecodeString(clifchval)
	if err != nil {
		return fmt.Errorf("FsAdminChecker: bad file content hash format")
	}

	// read file
	fullpath := filepath.Join(ac.fsdir, filename)
	if _, ok := ac.usedfiles.LoadOrStore(filename, time.Now()); ok {
		return fmt.Errorf("FsAdminChecker: file %s is used", filename)
	}
	fobj, err := os.Open(fullpath)
	if err != nil {
		return fmt.Errorf("FsAdminChecker: open file error: %w", err)
	}
	defer fobj.Close() //nolint:errcheck

	// check stat
	stat, err := fobj.Stat()
	if err != nil {
		return fmt.Errorf("FsAdminChecker: stat file error: %w", err)
	}
	if time.Since(stat.ModTime()) > time.Minute {
		return fmt.Errorf("FsAdminChecker: file modified time is too old, %s", filename)
	}
	if stat.Size() != ac.filesize {
		return fmt.Errorf("FsAdminChecker: file size is too large, %s", filename)
	}

	// check file content hash
	fchash := hmac.New(sha256.New, ac.secret)
	_, err = io.Copy(fchash, fobj)
	if err != nil {
		return fmt.Errorf("FsAdminChecker: read file error: %w", err)
	}
	if !equalbytes(fchash.Sum(nil), clifchvalbytes) {
		return fmt.Errorf("FsAdminChecker: file content hash not match")
	}
	return nil
}

var _ IAdminChecker = (*_RoFsAdminChecker)(nil)

// NewReadonlyFsAdminChecker
// Help dockerized services to verify that admin requests from the host.
// It mandates a read-only mounted fsdir, rejecting all requests if write permission is detected.
func NewReadonlyFsAdminChecker(secret string, fsdir string, header string, filesize int64) IAdminChecker {
	if filesize <= 0 {
		filesize = 512
	}
	if header == "" {
		header = "X-FsAdmin-Token"
	}
	return &_RoFsAdminChecker{
		secret:   []byte(secret),
		fsdir:    fsdir,
		header:   header,
		filesize: filesize,
	}
}

type _SameHostAdminChecker struct{}

func (*_SameHostAdminChecker) Check(ctx context.Context, ip string, req *http.Request) error {
	addr, _, err := net.SplitHostPort(ip)
	if err != nil {
		return err
	}
	netip := net.ParseIP(addr)
	if netip == nil || !netip.IsLoopback() {
		return fmt.Errorf(
			"SameHostAdminChecker: reject remote ip %s",
			ip,
		)
	}
	return nil
}

func (*_SameHostAdminChecker) Do(ctx context.Context, cli *http.Client, req *http.Request) (*http.Response, error) {
	if cli == nil {
		cli = http.DefaultClient
	}
	return cli.Do(req)
}

var _ IAdminChecker = (*_SameHostAdminChecker)(nil)

func NewSameHostAdminChecker() IAdminChecker {
	return &_SameHostAdminChecker{}
}

type _PasswdAdminChecker struct {
	passwd    string
	logbadpwd bool
	get       func(req *http.Request) string
}

func (pac *_PasswdAdminChecker) Check(ctx context.Context, ip string, req *http.Request) error {
	passwd := pac.get(req)
	if subtle.ConstantTimeCompare([]byte(passwd), []byte(pac.passwd)) != 1 {
		if pac.logbadpwd {
			return fmt.Errorf("PasswdAdminChecker: reject passwd %s", passwd)
		}
		return fmt.Errorf("PasswdAdminChecker: bad passwd")
	}
	return nil
}

func (*_PasswdAdminChecker) Do(ctx context.Context, cli *http.Client, req *http.Request) (*http.Response, error) {
	if cli == nil {
		cli = http.DefaultClient
	}
	return cli.Do(req)
}

var _ IAdminChecker = (*_PasswdAdminChecker)(nil)

func NewPasswdAdminChecker(passwd string, get func(req *http.Request) string, logbadpwd bool) IAdminChecker {
	return &_PasswdAdminChecker{
		passwd:    passwd,
		get:       get,
		logbadpwd: logbadpwd,
	}
}
