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
func requestLand(s *Store) string {
	nonce := strconv.FormatInt(time.Now().UnixNano(), 10)
	s.exec("DELETE FROM meta WHERE key=?", landResultKey)
	s.setMeta(landRequestKey, nonce)
	return nonce
}

// serveLandRequest runs land when a request is pending, stores its outcome as
// the land result and clears the request. It reports whether it served one.
func serveLandRequest(s *Store, land func(logf func(string, ...any)) error) bool {
	nonce := s.meta(landRequestKey)
	if nonce == "" {
		return false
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
	s.setMeta(landResultKey, nonce+"\n"+status+"\n"+strings.Join(lines, "\n"))
	s.exec("DELETE FROM meta WHERE key=?", landRequestKey)
	return true
}

// waitLand polls for the land result matching nonce until timeout, giving up
// early when alive() reports the run is gone.
func waitLand(s *Store, nonce string, timeout, every time.Duration, alive func() bool) (string, error) {
	deadline := time.Now().Add(timeout)
	for {
		v := s.meta(landResultKey)
		parts := strings.SplitN(v, "\n", 3)
		if len(parts) > 0 && parts[0] == nonce {
			s.exec("DELETE FROM meta WHERE key=?", landResultKey)
			msg := ""
			if len(parts) == 3 {
				msg = parts[2]
			}
			if len(parts) > 1 && parts[1] == "ok" {
				return msg, nil
			}
			return msg, errors.New(msg)
		} else if !alive() {
			if s.meta(landRequestKey) == nonce {
				s.exec("DELETE FROM meta WHERE key=?", landRequestKey)
			}
			return "", errRunEnded
		}
		if !time.Now().Before(deadline) {
			break
		}
		time.Sleep(every)
	}
	if s.meta(landRequestKey) == nonce {
		s.exec("DELETE FROM meta WHERE key=?", landRequestKey)
	}
	return "", errLandTimeout
}
