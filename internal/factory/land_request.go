package factory

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	landRequestKey = "land_request"
	landResultKey  = "land_result"
)

var (
	errLandTimeout = errors.New("timed out waiting for the active run to land")
	errRunEnded    = errors.New("the run ended before serving the land request")
)

// requestLand records a land request with a fresh nonce and clears any stale result.
func requestLand(s *Store) (string, error) {
	nonce := strconv.FormatInt(time.Now().UnixNano(), 10)
	if _, err := s.execErr("DELETE FROM meta WHERE key=?", landResultKey); err != nil {
		return "", err
	}
	if err := s.setMetaErr(landRequestKey, nonce); err != nil {
		return "", err
	}
	return nonce, nil
}

// serveLandRequest runs land when a request is pending, stores its outcome as
// the land result and clears the request. It reports whether it served one.
func serveLandRequest(s *Store, land func(logf func(string, ...any)) error) (bool, error) {
	nonce := s.meta(landRequestKey)
	if nonce == "" {
		return false, nil
	}
	var lines []string
	logf := func(format string, a ...any) {
		lines = append(lines, fmt.Sprintf(format, a...))
	}
	err := land(logf)
	status := "ok"
	if err != nil {
		status = "error"
		lines = append(lines, err.Error())
	}
	if err := s.setMetaErr(landResultKey, nonce+"\n"+status+"\n"+strings.Join(lines, "\n")); err != nil {
		return true, err
	}
	_, err = s.execErr("DELETE FROM meta WHERE key=?", landRequestKey)
	return true, err
}

// waitLand polls for the land result matching nonce until timeout, giving up
// early when alive() reports the run is gone.
func waitLand(s *Store, nonce string, timeout, every time.Duration, alive func() bool) (string, error) {
	deadline := time.Now().Add(timeout)
	for {
		v := s.meta(landResultKey)
		parts := strings.SplitN(v, "\n", 3)
		if len(parts) > 0 && parts[0] == nonce {
			if _, err := s.execErr("DELETE FROM meta WHERE key=?", landResultKey); err != nil {
				return "", err
			}
			msg := ""
			if len(parts) == 3 {
				msg = parts[2]
			}
			if len(parts) > 1 && parts[1] == "ok" {
				return msg, nil
			}
			return msg, errors.New(msg)
		} else if !alive() {
			var cerr error
			if s.meta(landRequestKey) == nonce {
				_, cerr = s.execErr("DELETE FROM meta WHERE key=?", landRequestKey)
			}
			return "", errors.Join(errRunEnded, cerr)
		}
		if !time.Now().Before(deadline) {
			break
		}
		time.Sleep(every)
	}
	var terr error
	if s.meta(landRequestKey) == nonce {
		_, terr = s.execErr("DELETE FROM meta WHERE key=?", landRequestKey)
	}
	return "", errors.Join(errLandTimeout, terr)
}
