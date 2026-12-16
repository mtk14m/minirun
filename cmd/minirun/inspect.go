package main

import (
	"fmt"
	"strings"
)

func parseNSLink(input string) (string, string, error) {

	nsType, val, ok := strings.Cut(input, ":")

	//error cases
	if !ok {
		err := fmt.Errorf("error: can't find separator ':' in the input %q", input)
		return "", "", err
	}

	if !strings.HasPrefix(val, "[") || !strings.HasSuffix(val, "]") {
		err := fmt.Errorf("error: can't find prefix '[' or suffix ']' after the separator ':' in the input %q", input)
		return "", "", err
	}

	//valid entries
	nsID := val[1 : len(val)-1]

	return nsType, nsID, nil
}
