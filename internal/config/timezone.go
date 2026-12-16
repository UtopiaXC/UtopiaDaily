package config

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	_ "time/tzdata"
)

var windowsToIANATimezone = map[string]string{
	"UTC":                            "UTC",
	"Coordinated Universal Time":     "UTC",
	"GMT Standard Time":              "Europe/London",
	"W. Europe Standard Time":        "Europe/Berlin",
	"Romance Standard Time":          "Europe/Paris",
	"Central European Standard Time": "Europe/Warsaw",
	"E. Europe Standard Time":        "Europe/Bucharest",
	"Russian Standard Time":          "Europe/Moscow",
	"Turkey Standard Time":           "Europe/Istanbul",
	"Israel Standard Time":           "Asia/Jerusalem",
	"Arab Standard Time":             "Asia/Riyadh",
	"Arabian Standard Time":          "Asia/Dubai",
	"India Standard Time":            "Asia/Kolkata",
	"SE Asia Standard Time":          "Asia/Bangkok",
	"Singapore Standard Time":        "Asia/Singapore",
	"China Standard Time":            "Asia/Shanghai",
	"Taipei Standard Time":           "Asia/Taipei",
	"Tokyo Standard Time":            "Asia/Tokyo",
	"Korea Standard Time":            "Asia/Seoul",
	"AUS Eastern Standard Time":      "Australia/Sydney",
	"New Zealand Standard Time":      "Pacific/Auckland",
	"Eastern Standard Time":          "America/New_York",
	"Central Standard Time":          "America/Chicago",
	"Mountain Standard Time":         "America/Denver",
	"Pacific Standard Time":          "America/Los_Angeles",
	"US Eastern Standard Time":       "America/Indianapolis",
	"Canada Central Standard Time":   "America/Regina",
	"E. South America Standard Time": "America/Sao_Paulo",
	"Argentina Standard Time":        "America/Argentina/Buenos_Aires",
	"SA Pacific Standard Time":       "America/Bogota",
}

var offsetHoursToIANATimezone = map[int]string{
	-10: "Pacific/Honolulu",
	-9:  "America/Anchorage",
	-8:  "America/Los_Angeles",
	-7:  "America/Denver",
	-6:  "America/Chicago",
	-5:  "America/New_York",
	-4:  "America/Halifax",
	-3:  "America/Sao_Paulo",
	0:   "UTC",
	1:   "Europe/Berlin",
	2:   "Europe/Athens",
	3:   "Europe/Moscow",
	4:   "Asia/Dubai",
	7:   "Asia/Bangkok",
	8:   "Asia/Shanghai",
	9:   "Asia/Tokyo",
	10:  "Australia/Sydney",
	12:  "Pacific/Auckland",
}

// DetectDefaultTimezone infers the best IANA timezone name from environment variables,
// OS timezone configuration (Linux /etc/timezone or Windows tzutil), or local UTC offset.
func DetectDefaultTimezone() string {
	if envTZ := strings.TrimSpace(os.Getenv("TZ")); envTZ != "" {
		if loc, err := time.LoadLocation(envTZ); err == nil {
			return loc.String()
		}
	}

	if locName := time.Now().Location().String(); locName != "" && locName != "Local" {
		if loc, err := time.LoadLocation(locName); err == nil {
			return loc.String()
		}
	}

	if runtime.GOOS == "windows" {
		ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
		defer cancel()
		out, err := exec.CommandContext(ctx, "tzutil", "/g").Output()
		if err == nil {
			winName := strings.TrimSpace(string(out))
			if iana, ok := windowsToIANATimezone[winName]; ok {
				if loc, lErr := time.LoadLocation(iana); lErr == nil {
					return loc.String()
				}
			}
			if loc, lErr := time.LoadLocation(winName); lErr == nil {
				return loc.String()
			}
		}
	} else {
		if data, err := os.ReadFile("/etc/timezone"); err == nil {
			cand := strings.TrimSpace(string(data))
			if cand != "" {
				if loc, lErr := time.LoadLocation(cand); lErr == nil {
					return loc.String()
				}
			}
		}
		if target, err := os.Readlink("/etc/localtime"); err == nil {
			norm := filepath.ToSlash(target)
			if idx := strings.Index(norm, "zoneinfo/"); idx >= 0 {
				cand := strings.TrimSpace(norm[idx+len("zoneinfo/"):])
				if cand != "" {
					if loc, lErr := time.LoadLocation(cand); lErr == nil {
						return loc.String()
					}
				}
			}
		}
	}

	_, offsetSec := time.Now().Zone()
	if offsetSec%3600 == 0 {
		if iana, ok := offsetHoursToIANATimezone[offsetSec/3600]; ok {
			if loc, err := time.LoadLocation(iana); err == nil {
				return loc.String()
			}
		}
	} else if offsetSec == 5*3600+30*60 {
		if loc, err := time.LoadLocation("Asia/Kolkata"); err == nil {
			return loc.String()
		}
	}

	return "UTC"
}

// ApplyTimezone loads and applies the specified IANA timezone globally to time.Local and TZ.
func ApplyTimezone(tz string) (*time.Location, error) {
	clean := strings.TrimSpace(tz)
	if clean == "" {
		clean = "UTC"
	}
	loc, err := time.LoadLocation(clean)
	if err != nil {
		return nil, err
	}
	time.Local = loc
	_ = os.Setenv("TZ", loc.String())
	return loc, nil
}

// CommonTimezoneOptions returns a curated list of standard IANA timezone choices.
func CommonTimezoneOptions() []OptionItem {
	zones := []string{
		"UTC",
		"Asia/Shanghai",
		"Asia/Hong_Kong",
		"Asia/Taipei",
		"Asia/Tokyo",
		"Asia/Seoul",
		"Asia/Singapore",
		"Asia/Bangkok",
		"Asia/Kolkata",
		"Asia/Dubai",
		"Europe/London",
		"Europe/Paris",
		"Europe/Berlin",
		"Europe/Zurich",
		"Europe/Amsterdam",
		"Europe/Moscow",
		"Europe/Istanbul",
		"America/New_York",
		"America/Chicago",
		"America/Denver",
		"America/Los_Angeles",
		"America/Toronto",
		"America/Vancouver",
		"America/Sao_Paulo",
		"America/Mexico_City",
		"Australia/Sydney",
		"Australia/Melbourne",
		"Pacific/Auckland",
		"Pacific/Honolulu",
	}
	opts := make([]OptionItem, 0, len(zones))
	for _, z := range zones {
		opts = append(opts, OptionItem{
			Value: z,
			Label: z,
		})
	}
	return opts
}
