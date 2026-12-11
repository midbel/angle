package xml

import "testing"

func TestUnescapeEntity(t *testing.T) {
	tests := []struct {
		In   string
		Want string
	}{
		{
			In:   "foobar",
			Want: "foobar",
		},
		{
			In:   "foo-bar",
			Want: "foo-bar",
		},
		{
			In:   "foo &amp; bar",
			Want: "foo & bar",
		},
		{
			In:   "foo & bar",
			Want: "foo & bar",
		},
		{
			In:   "&apos;foo&apos; &quot;bar&quot;",
			Want: "'foo' \"bar\"",
		},
		{
			In:   "&lt;foobar&gt;",
			Want: "<foobar>",
		},
	}
	for _, tt := range tests {
		got, err := unescapeString(tt.In)
		if err != nil {
			t.Errorf("%s: error while unescaping string: %s", tt.In, err)
			continue
		}
		if tt.Want != got {
			t.Errorf("%s: result mismatched! want %s, got %s", tt.In, tt.Want, got)
		}
	}
}
