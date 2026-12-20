package monitor

import (
	"bytes"
	"encoding/binary"
	"os"
	"time"
)

type UserSession struct {
	Username  string
	Terminal  string
	Host      string
	PID       int32
	LoginTime time.Time
}

// GetLoggedInUsers reads /var/run/utmp (or /run/utmp) for active USER_PROCESS (type 7) sessions
func GetLoggedInUsers() []UserSession {
	data, err := os.ReadFile("/var/run/utmp")
	if err != nil {
		data, err = os.ReadFile("/run/utmp")
		if err != nil {
			return nil
		}
	}

	// Standard 64-bit Linux struct utmp size is 384 bytes
	const recordSize = 384
	var sessions []UserSession

	for offset := 0; offset+recordSize <= len(data); offset += recordSize {
		rec := data[offset : offset+recordSize]

		// Bytes 0..1: ut_type (int16). Type 7 == USER_PROCESS
		utType := int16(binary.LittleEndian.Uint16(rec[0:2]))
		if utType != 7 {
			continue
		}

		// Bytes 4..7: ut_pid (int32)
		pid := int32(binary.LittleEndian.Uint32(rec[4:8]))

		// Bytes 8..39: ut_line (32 bytes)
		tty := extractCString(rec[8:40])

		// Bytes 44..75: ut_user (32 bytes)
		user := extractCString(rec[44:76])

		// Bytes 76..331: ut_host (256 bytes)
		host := extractCString(rec[76:332])
		if host == "" {
			host = "local"
		}

		// Bytes 340..343: ut_tv.tv_sec (int32 timestamp)
		sec := int64(int32(binary.LittleEndian.Uint32(rec[340:344])))

		sessions = append(sessions, UserSession{
			Username:  user,
			Terminal:  tty,
			Host:      host,
			PID:       pid,
			LoginTime: time.Unix(sec, 0),
		})
	}

	return sessions
}

func extractCString(b []byte) string {
	if idx := bytes.IndexByte(b, 0); idx != -1 {
		return string(b[:idx])
	}
	return string(b)
}
