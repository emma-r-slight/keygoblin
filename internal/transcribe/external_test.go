package transcribe

import "testing"

func TestCleanTranscriptReturnsLastUsefulLine(t *testing.T) {
	output := `
ffmpeg version 7.1
Input #0, avfoundation, from ':0':
whisper_init_from_file_with_params_no_state: loading model
delete this line
`

	got := cleanTranscript(output)
	want := "delete this line"
	if got != want {
		t.Fatalf("cleanTranscript() = %q, want %q", got, want)
	}
}

func TestCleanTranscriptIgnoresTrailingLogs(t *testing.T) {
	output := `
change inside quotes
main: decoder returned
system_info: n_threads = 4
`

	got := cleanTranscript(output)
	want := "change inside quotes"
	if got != want {
		t.Fatalf("cleanTranscript() = %q, want %q", got, want)
	}
}
