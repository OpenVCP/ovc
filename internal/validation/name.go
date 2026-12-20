package validation

import "regexp"

var name = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_-]{0,62}$")

func Name(s string) bool { return name.MatchString(s) }
