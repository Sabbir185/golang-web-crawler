package crawler

import "strings"

const maxChallengeSize = 60_000

var challengeMarkers = []string{
	"cf-chl-",
	"cf_chl_opt",
	"/_incapsula_resource",
	"px-captcha",
	"captcha-delivery.com",
	"awswafintegration",
	"sec-if-cpt-container",
	"pardon our interruption",
	"<title>access denied",
}

func challengeReason(body string) string {
	if len(body) > maxChallengeSize {
		return ""
	}
	lower := strings.ToLower(body)
	for _, marker := range challengeMarkers {
		if strings.Contains(lower, marker) {
			return "a bot check page"
		}
	}
	return ""
}
