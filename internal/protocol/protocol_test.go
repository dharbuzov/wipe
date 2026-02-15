package protocol

import (
	"encoding/base64"
	"testing"
)

func TestParseLineExamples(t *testing.T) {
	helloData := base64.StdEncoding.EncodeToString([]byte("nick=neon-fox"))
	msgData := base64.StdEncoding.EncodeToString([]byte("hello"))
	sysData := base64.StdEncoding.EncodeToString([]byte("user joined"))
	errData := base64.StdEncoding.EncodeToString([]byte("user offline"))

	cases := []struct {
		line string
		want Message
	}{
		{
			line: "W0|HELLO|pk:ab12cd|*|" + helloData,
			want: Message{Version: Version, Type: TypeHello, From: "pk:ab12cd", To: "*", Data: helloData},
		},
		{
			line: "W0|MSG|pk:A|@pk:B|" + msgData,
			want: Message{Version: Version, Type: TypeMsg, From: "pk:A", To: "@pk:B", Data: msgData},
		},
		{
			line: "W0|SYS|server|*|" + sysData,
			want: Message{Version: Version, Type: TypeSys, From: "server", To: "*", Data: sysData},
		},
		{
			line: "W0|ERR|server|@pk:A|" + errData,
			want: Message{Version: Version, Type: TypeErr, From: "server", To: "@pk:A", Data: errData},
		},
		{
			line: "W0|PING|pk:A|*|-",
			want: Message{Version: Version, Type: TypePing, From: "pk:A", To: "*", Data: "-"},
		},
	}

	for _, tc := range cases {
		got, err := ParseLine(tc.line)
		if err != nil {
			t.Fatalf("unexpected err for %q: %v", tc.line, err)
		}
		if got != tc.want {
			t.Fatalf("unexpected parse for %q: %#v", tc.line, got)
		}
	}
}

func TestRoundTripParseEncode(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte("nick=neon-fox"))
	line := "W0|HELLO|pk:ab12cd|*|" + data

	msg, err := ParseLine(line)
	if err != nil {
		t.Fatalf("unexpected parse err: %v", err)
	}
	encoded, err := EncodeLine(msg)
	if err != nil {
		t.Fatalf("unexpected encode err: %v", err)
	}
	if encoded != line {
		t.Fatalf("roundtrip mismatch: %q != %q", encoded, line)
	}
}

func TestParseLineInvalidVersion(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte("nick=neon-fox"))
	if _, err := ParseLine("W1|HELLO|pk:ab12cd|*|" + data); err == nil {
		t.Fatalf("expected error for bad version")
	}
}

func TestParseLineInvalidFieldCount(t *testing.T) {
	if _, err := ParseLine("W0|PING|pk:A|*"); err == nil {
		t.Fatalf("expected error for field count")
	}
}

func TestParseLineInvalidType(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte("hello"))
	if _, err := ParseLine("W0|NOPE|pk:A|*|" + data); err == nil {
		t.Fatalf("expected error for invalid type")
	}
}

func TestParseLineInvalidBase64(t *testing.T) {
	if _, err := ParseLine("W0|MSG|pk:A|@pk:B|not-base64!"); err == nil {
		t.Fatalf("expected error for invalid base64")
	}
}

func TestParseLineInvalidPingData(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte("hi"))
	if _, err := ParseLine("W0|PING|pk:A|*|" + data); err == nil {
		t.Fatalf("expected error for PING data")
	}
}
