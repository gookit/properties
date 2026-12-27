package properties

import (
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/gookit/goutil/strutil"
)

// ValDecodeHookFunc returns a mapstructure.DecodeHookFunc that parse time string
func ValDecodeHookFunc() mapstructure.DecodeHookFunc {
	return func(f reflect.Type, t reflect.Type, data any) (any, error) {
		if f.Kind() != reflect.String {
			return data, nil
		}

		str := data.(string)
		ln := len(str)
		if ln < 2 {
			return str, nil
		}

		// parse time string. eg: 10s, 0.5s, -1h30m
		if t.Kind() == reflect.Int64 && str[ln-1] >= 'a' && str[ln-1] <= 'z' {
			dur, err := time.ParseDuration(str)
			if err == nil {
				return dur, nil
			}
		}
		return str, nil
	}
}

// eg: ${some.other.key} -> some.other.key
//
// the name must start with a lower case letter, other names are ENV vars. eg: ${APP_ENV}
var refRegex = regexp.MustCompile(`^[a-z][\w.-]*$`)

func parseVarRefName(val string) (string, bool) {
	if !strings.HasPrefix(val, VarRefStartChars) || !strings.HasSuffix(val, "}") {
		return "", false
	}

	refName := val[2 : len(val)-1]
	if refRegex.MatchString(refName) {
		return refName, true
	}
	return "", false
}

func parseInlineSlice(s string) (ss []string, ok bool) {
	ln := len(s)
	// eg: [34, 56]
	if ln > 2 && s[0] == '[' && s[ln-1] == ']' {
		return strutil.Split(s[1:ln-1], ","), true
	}
	return
}
