package libterm

import (
	"os"
	"testing"
)

func TestStyle(t *testing.T) {
	t.Parallel()

	enabled, disabled := New(true), New(false)

	for _, test := range []struct {
		wrap func(Style, string) string
		want string
	}{
		{Style.Bold, "\x1b[1mtext\x1b[0m"},
		{Style.Dim, "\x1b[2mtext\x1b[0m"},
		{Style.Red, "\x1b[31mtext\x1b[0m"},
		{Style.Green, "\x1b[32mtext\x1b[0m"},
		{Style.Yellow, "\x1b[33mtext\x1b[0m"},
		{Style.Cyan, "\x1b[36mtext\x1b[0m"},
	} {
		if got := test.wrap(enabled, "text"); got != test.want {
			t.Errorf("enabled = %q, want %q", got, test.want)
		}

		if got := test.wrap(disabled, "text"); got != "text" {
			t.Errorf("disabled = %q, want plain text", got)
		}

		if got := test.wrap(Style{}, "text"); got != "text" {
			t.Errorf("zero value = %q, want plain text", got)
		}

		if got := test.wrap(enabled, ""); got != "" {
			t.Errorf("empty string became %q", got)
		}
	}

	const nested = "\x1b[1m\x1b[36mtext\x1b[0m\x1b[0m"
	if got := enabled.Bold(enabled.Cyan("text")); got != nested {
		t.Errorf("nested styles = %q, want %q", got, nested)
	}
}

func TestAutoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	t.Setenv("TERM", "xterm")

	if AutoColor() {
		t.Error("NO_COLOR must disable color on stdout")
	}
}

func TestAutoColorOutput(t *testing.T) {
	t.Parallel()

	// A character device lets this test exercise the enabled case in CI.
	out, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}

	if !autoColor(out, "", "xterm") || !autoColor(out, "", "") {
		t.Error("expected color on a character device")
	}

	if autoColor(out, "0", "xterm") {
		t.Error("even NO_COLOR=0 disables color")
	}

	if autoColor(out, "", "DuMb") {
		t.Error("TERM=dumb must disable color regardless of case")
	}

	if err := out.Close(); err != nil {
		t.Fatal(err)
	}

	if autoColor(out, "", "xterm") {
		t.Error("failed stat must disable color")
	}

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	if autoColor(writer, "", "xterm") {
		t.Error("piped output must be plain")
	}

	if err := writer.Close(); err != nil {
		t.Error(err)
	}

	if err := reader.Close(); err != nil {
		t.Error(err)
	}
}
