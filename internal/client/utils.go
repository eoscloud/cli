package client

import (
	"fmt"
	"regexp"

	"github.com/spf13/viper"
)

var domainRegex = regexp.MustCompile(
	`^(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`,
)

func IsValidDomain(domain string) bool {
	if len(domain) > 253 {
		return false
	}
	return domainRegex.MatchString(domain)
}

func ServiceBaseURL() string {
	return fmt.Sprintf(
		"https://{service}.%s",
		viper.GetString(ViperKeyBaseDomain),
	)
}
