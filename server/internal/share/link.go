package share

const named = 32

func Token(slug string) string {
	if at := len(slug) - named; at > 0 && slug[at-1] == '-' {
		return slug[at:]
	}
	return slug
}
