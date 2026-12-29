package app

import (
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Optional read-only Home Assistant credential. Load only at startup. An
// invalid file disables this feature without taking working buttons offline.
func (a *App) LoadSensorToken(dir string, isManager func(string) bool) error {
	path := filepath.Join(dir, "sensors.token")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 66 {
		return errors.New("expected a private regular sensors.token file")
	}
	raw, err := os.ReadFile(path)
	key := strings.TrimSpace(string(raw))
	_, invalid := hex.DecodeString(key)
	if err != nil || len(key) != 64 || invalid != nil || isManager(key) {
		return errors.New("expected a distinct 64-character hexadecimal sensor token")
	}
	a.sensorToken = key
	return nil
}

func (a *App) sensorReader(r *http.Request, token string) bool {
	return r.Method == http.MethodGet && r.URL.Path == "/api/sensors" && r.URL.RawQuery == "" &&
		len(a.sensorToken) == 64 && subtle.ConstantTimeCompare([]byte(token), []byte(a.sensorToken)) == 1
}
