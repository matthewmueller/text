package text

// String is a chainable string type. Useful for templates.
type String string

// String returns the string value of String.
func (s String) String() string {
	return string(s)
}

// Space case (e.g. Space case)
func (s String) Space() String {
	return String(Space(string(s)))
}

// Title case (e.g. Title Case)
func (s String) Title() String {
	return String(Title(string(s)))
}

// Camel case (e.g. camelCase)
func (s String) Camel() String {
	return String(Camel(string(s)))
}

// Pascal case (e.g. PascalCase)
func (s String) Pascal() String {
	return String(Pascal(string(s)))
}

// Snake case (e.g. snake_case)
func (s String) Snake() String {
	return String(Snake(string(s)))
}

// Slug case (e.g. snake-case)
func (s String) Slug() String {
	return String(Slug(string(s)))
}

// Dot case (e.g. dot.case)
func (s String) Dot() String {
	return String(Dot(string(s)))
}

// Path case (e.g. path/case)
func (s String) Path() String {
	return String(Path(string(s)))
}

// Short case (e.g. sc)
func (s String) Short() String {
	return String(Short(string(s)))
}

// Slim case (e.g. Slimcase)
func (s String) Slim() String {
	return String(Slim(string(s)))
}

// Singular string (e.g. apple)
func (s String) Singular() String {
	return String(Singular(string(s)))
}

// Plural string (e.g. apples)
func (s String) Plural() String {
	return String(Plural(string(s)))
}
