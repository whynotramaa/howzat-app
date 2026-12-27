package share

import (
	"strings"
	"unicode"

	"github.com/whynotramaa/howzat-app/server/internal/secret"
)

const namedMost = 28

func Slug(token string, names ...string) string {
	parts := make([]string, 0, len(names))
	for _, name := range names {
		if plain := plainly(name); plain != "" {
			parts = append(parts, plain)
		}
	}
	named := strings.Join(parts, "-v-")
	if len(named) > namedMost {
		named = named[:max(strings.LastIndex(named[:namedMost+1], "-"), 0)]
		named = strings.TrimSuffix(named, "-v")
	}
	if named == "" {
		return token
	}
	return named + "-" + token
}

func plainly(name string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(strings.NewReplacer("'", "", "’", "").Replace(name)), func(r rune) bool {
		return r > unicode.MaxASCII || !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), "-")
}

func Token(slug string) string {
	if at := strings.LastIndexByte(slug, '-'); at >= 0 && secret.IsShort(slug[at+1:]) {
		return slug[at+1:]
	}
	return slug
}
