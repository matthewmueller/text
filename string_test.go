package text_test

import (
	"testing"

	"github.com/matryer/is"
	"github.com/matthewmueller/text"
)

func TestString(t *testing.T) {
	is := is.New(t)
	is.Equal(text.String("testString").Space(), text.String("test String"))
	is.Equal(text.String("test string").Title(), text.String("Test String"))
	is.Equal(text.String("test string").Camel(), text.String("testString"))
	is.Equal(text.String("test string").Pascal(), text.String("TestString"))
	is.Equal(text.String("test string").Snake(), text.String("test_string"))
	is.Equal(text.String("test string").Slug(), text.String("test-string"))
	is.Equal(text.String("test string").Dot(), text.String("test.string"))
	is.Equal(text.String("test string").Path(), text.String("test/string"))
	is.Equal(text.String("test string").Short(), text.String("ts"))
	is.Equal(text.String("test string").Slim(), text.String("teststring"))
	is.Equal(text.String("tests").Singular(), text.String("test"))
	is.Equal(text.String("test").Plural(), text.String("tests"))
	is.Equal(text.String("test string").Title().Slug(), text.String("Test-String"))
	is.Equal(text.String("test string").Title().Slug().String(), "Test-String")
}
