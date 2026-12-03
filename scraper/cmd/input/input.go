package cmd

import (
	"bufio"
	"net/url"
	"os"
	s	"strings"
)

func ReadInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	return scanner.Text()
}


func IsUrl(str string) bool {
	u, err := url.Parse(str) 
	return err == nil && u.Scheme != "" && u.Host != ""
} 


func IsInternal(test string, base string) bool {
	utest, err := url.Parse(test) 
	if err != nil { 
	}
	
	ubase, err := url.Parse(base) 
	if err != nil {
	}

	return s.EqualFold(ubase.Hostname(), utest.Hostname())
}
