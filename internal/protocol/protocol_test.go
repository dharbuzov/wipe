package protocol

import "testing"

func TestParseLinePlainText(t *testing.T) {
	cmd, err := ParseLine("hello world")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cmd.Type != CommandMsg {
		t.Fatalf("expected MSG, got %v", cmd.Type)
	}
	if len(cmd.Args) != 1 || cmd.Args[0] != "hello world" {
		t.Fatalf("unexpected args: %#v", cmd.Args)
	}
}

func TestParseLineCommands(t *testing.T) {
	cases := []struct {
		line  string
		type_ CommandType
		arg   string
	}{
		{"/help", CommandHelp, ""},
		{"/list", CommandList, ""},
		{"/join room", CommandJoin, "room"},
		{"/who", CommandWho, ""},
		{"/msg hi", CommandMsg, "hi"},
		{"/quit", CommandQuit, ""},
		{"/nick bob", CommandNick, "bob"},
		{"/status coding", CommandStatus, "coding"},
		{"/direct alice", CommandDirect, "alice"},
		{"/accept alice", CommandAccept, "alice"},
		{"/ignore alice", CommandIgnore, "alice"},
		{"/panic", CommandPanic, ""},
	}

	for _, c := range cases {
		cmd, err := ParseLine(c.line)
		if err != nil {
			t.Fatalf("unexpected err for %q: %v", c.line, err)
		}
		if cmd.Type != c.type_ {
			t.Fatalf("expected %v for %q, got %v", c.type_, c.line, cmd.Type)
		}
		if c.arg == "" {
			if len(cmd.Args) != 0 {
				t.Fatalf("expected no args for %q, got %#v", c.line, cmd.Args)
			}
			continue
		}
		if len(cmd.Args) != 1 || cmd.Args[0] != c.arg {
			t.Fatalf("unexpected args for %q: %#v", c.line, cmd.Args)
		}
	}
}

func TestParseLineUnknown(t *testing.T) {
	if _, err := ParseLine("/nope"); err == nil {
		t.Fatalf("expected error for unknown command")
	}
}
