package placeholders

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/antihax/optional"
)

func TestResolve(t *testing.T) {
	tests := map[struct {
		path    string
		pattern string
	}]map[string]string{
		{
			"english-en_foo.yml",
			"<locale_name>-<locale_code>_<tag>.yml",
		}: {
			"locale_name": "english",
			"locale_code": "en",
			"tag":         "foo",
		},
		{
			"asd-bla.json",
			"*-<tag>*.json",
		}: {
			"tag": "bla",
		},
		{
			"config/locales/en.yml",
			"config/locales/<locale_code>.yml",
		}: {
			"locale_code": "en",
		},
		{
			"abc/defg/en.lproj/Localizable.strings",
			"./abc/defg/<locale_code>.lproj/Localizable.strings",
		}: {
			"locale_code": "en",
		},
		{
			"config/german/de.yml",
			"config/<locale_name>/<locale_code>.yml",
		}: {
			"locale_name": "german",
			"locale_code": "de",
		},
		{
			"config/german/de/de.yml",
			"config/<locale_name>/<locale_code>/*.yml",
		}: {
			"locale_name": "german",
			"locale_code": "de",
		},
		{
			"abc/en.lproj/MyStoryboard.strings",
			"./abc/<locale_code>.lproj/<tag>.strings",
		}: {
			"locale_code": "en",
			"tag":         "MyStoryboard",
		},
		{
			"no_tag/abc/play.en",
			"*/<tag>/<locale_name>.<locale_code>",
		}: {
			"locale_name": "play",
			"locale_code": "en",
			"tag":         "abc",
		},
	}

	for input, expected := range tests {
		result, err := Resolve(input.path, input.pattern)
		if err != nil {
			t.Error(err)
		}

		if !areEqual(result, expected) {
			t.Errorf("got %v, but want %v", result, expected)
		}
	}
}

func TestToGlobbing(t *testing.T) {
	tests := []struct {
		path    string
		pattern string
	}{
		{
			path:    "abc/*.lproj/*.strings",
			pattern: "abc/<locale_code>.lproj/.strings",
		}, {
			path:    "abc/defg/*.lproj/*.strings",
			pattern: "abc/defg/<locale_code>.lproj/.strings",
		}, {
			path:    "abc/defg/*.lproj/Localizable.strings",
			pattern: "abc/defg/<locale_code>.lproj/Localizable.strings",
		},
	}
	for _, test := range tests {
		result := ToGlobbingPattern(test.pattern)

		if result != test.path {
			t.Errorf("expected result to be %q, but got %q", test.path, result)
		}
	}
}

func TestResolve_errorPlaceholderReuse(t *testing.T) {
	tests := []struct {
		path    string
		pattern string
		err     string
	}{
		{
			path:    "en_foo.yml",
			pattern: "<locale_code>_<locale_code>.yml",
			err:     `string "en_foo.yml" does not match pattern "(?P<locale_code>[^/]+)_(?P<locale_code>[^/]+)\\.yml": placeholder "locale_code" is used twice with different values`,
		},
	}

	for _, test := range tests {
		result, err := Resolve(test.path, test.pattern)

		if result != nil {
			t.Errorf("expected result to be <nil>, but got %v", result)
		}

		if err.Error() != test.err {
			t.Errorf("expected error to be %q, but got %q", test.err, err)
		}
	}
}

func areEqual(got, want map[string]string) bool {
	for kw, vw := range want {
		vg, ok := got[kw]

		if !ok || vg != vw {
			return false
		}
	}

	return true
}

func TestResolveTags(t *testing.T) {
	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(currentDir, "Auth", "Login", "Widget.json")

	tests := map[string]string{
		"<file_path>":        "Auth__Login__Widget",
		"shared,<file_path>": "shared,Auth__Login__Widget",
		"plain":              "plain",
		"":                   "",
	}
	for input, expected := range tests {
		got, err := ResolveTags(optional.NewString(input), path, "")
		if err != nil {
			t.Fatal(err)
		}
		if got.Value() != expected {
			t.Errorf("ResolveTags(%q) = %q, want %q", input, got.Value(), expected)
		}
	}

	unset, err := ResolveTags(optional.EmptyString(), path, "")
	if err != nil || unset.IsSet() {
		t.Errorf("unset tags must stay unset, got %v, %v", unset, err)
	}
}

func TestFilePathFromTag(t *testing.T) {
	if got := FilePathFromTag("Auth__Login__Widget_Item", "en", "en"); got != "Auth/Login/Widget_Item" {
		t.Errorf("FilePathFromTag = %q", got)
	}
}

func TestTagWithLocaleRoundTrip(t *testing.T) {
	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	pattern := "./Modules/**/Strings/<locale_name>.lproj/*.strings"
	tests := map[string]string{
		"Modules/Auth/Passkey/Strings/en.lproj/Passkey.strings": "Modules__Auth__Passkey__Strings__LOCALE_NAME.lproj__Passkey",
		"Modules/Auth/Strings/de.lproj/Passkey.strings":         "Modules__Auth__Strings__LOCALE_NAME.lproj__Passkey",
	}
	for relative, expectedTag := range tests {
		tag, err := TagFromFilePath(filepath.Join(currentDir, relative), pattern)
		if err != nil {
			t.Fatal(err)
		}
		if tag != expectedTag {
			t.Errorf("tag = %q, want %q", tag, expectedTag)
		}
		if got := FilePathFromTag(tag, "en", "en") + ".strings"; !ContainsLocaleToken(tag) || got != "Modules/Auth/Passkey/Strings/en.lproj/Passkey.strings" && got != "Modules/Auth/Strings/en.lproj/Passkey.strings" {
			t.Errorf("round trip = %q", got)
		}
	}

	codeTag, err := TagFromFilePath(filepath.Join(currentDir, "res/values-fr/strings.xml"), "res/values-<locale_code>/strings.xml")
	if err != nil || codeTag != "res__values-LOCALE_CODE__strings" {
		t.Errorf("code tag = %q, %v", codeTag, err)
	}
}
