package placeholders

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/antihax/optional"
	"github.com/phrase/phrase-cli/cmd/internal/stringz"
)

var (
	anyPlaceholderRegexp = regexp.MustCompile("<(locale_name|tag|locale_code)>")
	localePlaceholder    = regexp.MustCompile("<(locale_name|locale_code)>")
	tagPlaceholder       = regexp.MustCompile("<(tag)>")
)

func ContainsAnyPlaceholders(s string) bool {
	return anyPlaceholderRegexp.MatchString(s)
}

func ContainsLocalePlaceholder(s string) bool {
	return localePlaceholder.MatchString(s)
}

func ContainsTagPlaceholder(s string) bool {
	return tagPlaceholder.MatchString(s)
}

func ToGlobbingPattern(s string) string {
	path := anyPlaceholderRegexp.ReplaceAllString(s, "*")
	baseName := filepath.Base(s)
	extension := filepath.Ext(s)
	if baseName == extension {
		return strings.Replace(path, baseName, "*"+baseName, 1)
	}
	return path
}

// Resolve matches s against pattern and maps placeholders in pattern to
// substrings of s.
// Resolve handles '*' wildcards in the pattern, but will return an error
// if the pattern contains '**'.
func Resolve(s, pattern string) (map[string]string, error) {
	s = filepath.Clean(s)
	pattern = filepath.Clean(pattern)

	if strings.Contains(pattern, "**") {
		return map[string]string{}, fmt.Errorf("'**' wildcard not allowed in pattern")
	}

	placeholders := anyPlaceholderRegexp.FindAllString(pattern, -1)
	if len(placeholders) <= 0 {
		return map[string]string{}, nil
	}

	patternRE := regexp.QuoteMeta(pattern)
	patternRE = strings.Replace(patternRE, "\\*", ".*", -1)

	for _, placeholder := range stringz.RemoveDuplicates(placeholders) {
		placeholder = regexp.QuoteMeta(placeholder)
		placeholderRE := fmt.Sprintf("(?P%s[^/]+)", placeholder) // build named subexpression (capturing group) from placeholder
		patternRE = strings.Replace(patternRE, placeholder, placeholderRE, -1)
	}

	patternRegex, err := regexp.Compile(patternRE)
	if err != nil {
		return nil, err
	}

	matchNames := patternRegex.SubexpNames()
	matches := patternRegex.FindStringSubmatch(s)

	if len(matches) < len(placeholders)+1 || matches[0] != s {
		return nil, fmt.Errorf("string %q does not match pattern %q", s, patternRE)
	}

	// drop first element, which is the entire string s wich match name ""
	matches, matchNames = matches[1:], matchNames[1:]

	values := map[string]string{}
	for i, match := range matches {
		placeholder := matchNames[i]
		if value, ok := values[placeholder]; ok {
			if match != value {
				return nil, fmt.Errorf("string %q does not match pattern %q: placeholder %q is used twice with different values", s, patternRE, placeholder)
			}
		}

		values[placeholder] = match
	}

	return values, nil
}

func ResolveTranslationKeyPrefix(translationKeyPrefix optional.String, filePath string) (optional.String, error) {
	if strings.Contains(translationKeyPrefix.Value(), "<file_path>") {
		currentDir, err := os.Getwd()
		if err != nil {
			return optional.EmptyString(), err
		}

		filePath, err := filepath.Rel(currentDir, filePath)
		if err != nil {
			return optional.EmptyString(), err
		}

		resolvedKeyPrefix := strings.Replace(translationKeyPrefix.Value(), "<file_path>", filePath, 1)
		return optional.NewString(resolvedKeyPrefix), nil
	}

	return translationKeyPrefix, nil
}

const filePathPlaceholder = "<file_path>"

func ContainsFilePathPlaceholder(s string) bool {
	return strings.Contains(s, filePathPlaceholder)
}

const (
	LocaleNameToken = "LOCALE_NAME"
	LocaleCodeToken = "LOCALE_CODE"
)

func ContainsLocaleToken(tag string) bool {
	return strings.Contains(tag, LocaleNameToken) || strings.Contains(tag, LocaleCodeToken)
}

// replaceLocaleWithTokens replaces the parts of path matched by the
// <locale_name> and <locale_code> placeholders of pattern with
// LocaleNameToken and LocaleCodeToken. Both are relative to the working directory.
func replaceLocaleWithTokens(path, pattern string) string {
	if !ContainsLocalePlaceholder(pattern) {
		return path
	}
	if filepath.IsAbs(pattern) {
		if currentDir, err := os.Getwd(); err == nil {
			if relativePattern, err := filepath.Rel(currentDir, pattern); err == nil {
				pattern = relativePattern
			}
		}
	}

	patternRE := regexp.QuoteMeta(filepath.ToSlash(filepath.Clean(pattern)))
	patternRE = strings.ReplaceAll(patternRE, `\*\*`, ".*")
	patternRE = strings.ReplaceAll(patternRE, `\*`, ".*")
	patternRE = strings.ReplaceAll(patternRE, "<tag>", "[^/]+")
	patternRE = strings.Replace(patternRE, "<locale_name>", "(?P<name>[^/]+)", 1)
	patternRE = strings.Replace(patternRE, "<locale_code>", "(?P<code>[^/]+)", 1)

	compiled, err := regexp.Compile("^" + patternRE + "$")
	if err != nil {
		return path
	}
	match := compiled.FindStringSubmatchIndex(path)
	if match == nil {
		return path
	}

	tokens := map[string]string{"name": LocaleNameToken, "code": LocaleCodeToken}
	for i := len(compiled.SubexpNames()) - 1; i > 0; i-- {
		token, ok := tokens[compiled.SubexpNames()[i]]
		if ok && match[2*i] >= 0 {
			path = path[:match[2*i]] + token + path[match[2*i+1]:]
		}
	}
	return path
}

// TagFromFilePath turns a path relative to the working directory into a tag:
// extension removed, path separators replaced by "__"
// (Auth/Login/Widget.json becomes Auth__Login__Widget). Parts matched by
// <locale_name>/<locale_code> in pattern become LOCALE_NAME/LOCALE_CODE, so all
// locales of a file share one tag.
func TagFromFilePath(filePath, pattern string) (string, error) {
	currentDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	relativePath, err := filepath.Rel(currentDir, filePath)
	if err != nil {
		return "", err
	}

	relativePath = replaceLocaleWithTokens(filepath.ToSlash(relativePath), pattern)
	relativePath = strings.TrimSuffix(relativePath, filepath.Ext(relativePath))
	return strings.ReplaceAll(relativePath, "/", "__"), nil
}

// FilePathFromTag is the inverse of TagFromFilePath, without the extension.
// ponytail: lossy for names containing "__" or ending/starting with "_" next to a separator.
func FilePathFromTag(tag, localeName, localeCode string) string {
	path := strings.ReplaceAll(tag, "__", "/")
	path = strings.ReplaceAll(path, LocaleNameToken, localeName)
	return strings.ReplaceAll(path, LocaleCodeToken, localeCode)
}

// ResolveTags replaces <file_path> in a tags param with the tag derived from filePath.
func ResolveTags(tags optional.String, filePath, pattern string) (optional.String, error) {
	if !ContainsFilePathPlaceholder(tags.Value()) {
		return tags, nil
	}

	tag, err := TagFromFilePath(filePath, pattern)
	if err != nil {
		return optional.EmptyString(), err
	}

	return optional.NewString(strings.ReplaceAll(tags.Value(), filePathPlaceholder, tag)), nil
}
