package urlutil

import (
	"net/url"
	"strings"
)

func IsUrl(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}

func IsInternal(test string, base string) bool {
	utest, err := url.Parse(test)
	if err != nil {
		return false
	}
	ubase, err := url.Parse(base)
	if err != nil {
		return false
	}
	return strings.EqualFold(ubase.Hostname(), utest.Hostname())
}
