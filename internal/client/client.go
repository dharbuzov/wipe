package client

import (
	"bufio"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/dharbuzov/wipe/internal/client/ui"
	wire "github.com/dharbuzov/wipe/internal/protocol"
	wipecrypto "github.com/dharbuzov/wipe/pkg/crypto"
)

// Config configures the CLI client.
type Config struct {
	Nickname string
	Debug    bool
	Color    bool
	NoColor  bool
	Profile  string
}

// Client handles user input and network I/O.
type Client struct {
	cfg      Config
	printer  *ui.Printer
	identity wipecrypto.Identity
	peers    map[string]Peer
	profile  string
	aliases  map[string]string
}

// New creates a new client.
func New(cfg Config) *Client {
	printer := ui.NewPrinter(ui.PrinterConfig{
		Debug:   cfg.Debug,
		Color:   cfg.Color,
		NoColor: cfg.NoColor,
	})
	return &Client{cfg: cfg, printer: printer}
}

// Run connects to the server and starts I/O loops.
func (c *Client) Run() error {
	profile, err := resolveProfile(c.cfg.Profile)
	if err != nil {
		return err
	}
	c.profile = profile

	id, created, err := loadOrCreateIdentity(profile)
	if err != nil {
		return err
	}
	c.identity = id

	peers, err := loadPeers(profile)
	if err != nil {
		return err
	}
	c.peers = peers
	c.aliases = aliasIndex(peers)

	if c.cfg.Nickname == "" {
		c.cfg.Nickname = c.identity.Fingerprint()
	}

	var conn net.Conn
	var done chan struct{}

	printBanner(c.printer)
	c.printer.PrintChat("Using WIPE profile: " + profile)
	c.printIdentity()
	if created {
		c.printer.PrintChat("new identity created (use /id to view)")
	}

	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		if done != nil {
			select {
			case <-done:
				conn = nil
				done = nil
			default:
			}
		}

		select {
		case <-done:
			conn = nil
			done = nil
		default:
		}

		line := strings.TrimRight(input.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}

		if handled, err := c.handleLocalCommand(line); handled {
			if err != nil {
				c.printer.PrintError(err.Error())
			}
			continue
		}

		if isConnectCommand(line) {
			addr, err := parseConnectArg(line)
			if err != nil {
				c.printer.PrintError(err.Error())
				continue
			}
			if conn != nil {
				c.printer.PrintError("already connected")
				continue
			}
			c.printer.PrintDebugf("intent=connect addr=%s", addr)
			conn, err = net.Dial("tcp", addr)
			if err != nil {
				c.printer.PrintError("connect failed: " + err.Error())
				conn = nil
				continue
			}
			done = make(chan struct{})
			go c.readFromServer(conn, done)
			c.printer.PrintDebugf("action=connected addr=%s", addr)
			_ = sendLine(conn, "/nick "+c.cfg.Nickname)
			c.printer.PrintChat("[SYS] connected to " + addr + " as " + c.cfg.Nickname)
			c.printer.PrintChat("your nickname is " + c.cfg.Nickname + " (use /nick to change)")
			continue
		}

		if conn == nil {
			c.printer.PrintError("not connected (use /connect <host>)")
			continue
		}

		toSend, err := c.prepareOutgoing(line)
		if err != nil {
			c.printer.PrintError(err.Error())
			continue
		}
		if err := sendLine(conn, toSend); err != nil {
			return err
		}
		c.printer.PrintDebugf("action=send line=%s", toSend)

		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "/quit") {
			c.printer.PrintDebugf("intent=quit")
			return nil
		}
	}

	return input.Err()
}

func printBanner(printer *ui.Printer) {
	lines := readBannerLines()
	for _, line := range lines {
		printer.PrintRaw(line)
	}
	printer.PrintRaw("Welcome to WIPE. Type /connect <host> to get started.")
}

func readBannerLines() []string {
	data, err := os.ReadFile("ascii-banner.txt")
	if err != nil {
		return nil
	}
	raw := strings.ReplaceAll(string(data), "\r\n", "\n")
	raw = strings.TrimRight(raw, "\n")
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func (c *Client) readFromServer(conn net.Conn, done chan struct{}) {
	defer close(done)
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		if handled := c.handleIncoming(line); !handled {
			c.printer.PrintChat(line)
		}
		if strings.Contains(line, "[PANIC]") {
			return
		}
	}
	c.printer.PrintDebugf("action=disconnected")
}

func sendLine(conn net.Conn, line string) error {
	_, err := fmt.Fprintln(conn, line)
	return err
}

func (c *Client) handleLocalCommand(line string) (bool, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return true, nil
	}
	lower := strings.ToLower(trimmed)
	if lower == "/id" {
		c.printIdentity()
		return true, nil
	}
	if lower == "/trusted" {
		c.printTrusted()
		return true, nil
	}
	if strings.HasPrefix(lower, "/whois ") {
		return true, c.handleWhois(trimmed)
	}
	if strings.HasPrefix(lower, "/trust ") {
		return true, c.handleTrust(trimmed)
	}
	return false, nil
}

func (c *Client) printIdentity() {
	c.printer.PrintChat("[ID] fingerprint: " + c.identity.Fingerprint())
	c.printer.PrintChat("[ID] ed25519_pub_b64: " + base64.StdEncoding.EncodeToString(c.identity.Ed25519Public))
	c.printer.PrintChat("[ID] x25519_pub_b64: " + base64.StdEncoding.EncodeToString(c.identity.X25519Public[:]))
	self := Peer{
		Fingerprint:   c.identity.Fingerprint(),
		Ed25519Public: c.identity.Ed25519Public,
		X25519Public:  c.identity.X25519Public,
	}
	token, err := encodeWipeToken(self)
	if err != nil {
		c.printer.PrintChat("[ID] wipe_token: <error>")
		return
	}
	c.printer.PrintChat("[ID] wipe_token: " + token)
}

func (c *Client) handleTrust(line string) error {
	parts := strings.Fields(line)
	if len(parts) == 4 {
		c.printer.PrintChat("[SYS] /trust <pk> <ed> <x> is deprecated; use /trust <wipe-token> <alias>")
		fp := parts[1]
		edPubRaw, err := base64.StdEncoding.DecodeString(parts[2])
		if err != nil {
			return errors.New("invalid ed25519 public key (base64)")
		}
		xPubRaw, err := base64.StdEncoding.DecodeString(parts[3])
		if err != nil {
			return errors.New("invalid x25519 public key (base64)")
		}
		peer, err := newPeer(fp, edPubRaw, xPubRaw)
		if err != nil {
			return err
		}
		peer.Alias = fp
		return c.addOrUpdatePeer(peer, fp)
	}
	if len(parts) != 3 {
		return errors.New("usage: /trust <wipe-token> <alias>")
	}

	peer, err := decodeWipeToken(parts[1])
	if err != nil {
		return err
	}
	alias := parts[2]
	if err := validateAlias(alias); err != nil {
		return err
	}
	peer.Alias = alias
	return c.addOrUpdatePeer(peer, alias)
}

func (c *Client) addOrUpdatePeer(peer Peer, alias string) error {
	if existingFP, ok := c.aliases[strings.ToLower(alias)]; ok && existingFP != peer.Fingerprint {
		return errors.New("alias already in use")
	}
	if existing, ok := c.peers[peer.Fingerprint]; ok && existing.Alias != "" && existing.Alias != alias {
		peer.Alias = alias
	}
	c.peers[peer.Fingerprint] = peer
	c.aliases = aliasIndex(c.peers)
	if err := savePeers(c.profile, c.peers); err != nil {
		return err
	}
	c.printer.PrintChat("[SYS] trusted " + alias + " = " + peer.Fingerprint)
	return nil
}

func validateAlias(alias string) error {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return errors.New("alias required")
	}
	if strings.HasPrefix(alias, "pk:") {
		return errors.New("alias must not start with pk:")
	}
	return nil
}

func (c *Client) printTrusted() {
	if len(c.peers) == 0 {
		c.printer.PrintChat("[SYS] no trusted peers")
		return
	}
	c.printer.PrintChat("alias   fingerprint")
	for _, peer := range c.peers {
		alias := peer.Alias
		if alias == "" {
			alias = "-"
		}
		short := shortenFingerprint(peer.Fingerprint)
		c.printer.PrintChat(alias + "   " + short)
	}
}

func (c *Client) handleWhois(line string) error {
	parts := strings.Fields(line)
	if len(parts) != 2 {
		return errors.New("usage: /whois <alias>")
	}
	alias := parts[1]
	fp, ok := c.aliases[strings.ToLower(alias)]
	if !ok {
		return errors.New("unknown alias")
	}
	peer, ok := c.peers[fp]
	if !ok {
		return errors.New("unknown peer")
	}
	token, err := encodeWipeToken(peer)
	if err != nil {
		return err
	}
	c.printer.PrintChat("[ID] alias: " + peer.Alias)
	c.printer.PrintChat("[ID] fingerprint: " + peer.Fingerprint)
	c.printer.PrintChat("[ID] ed25519_pub_b64: " + base64.StdEncoding.EncodeToString(peer.Ed25519Public))
	c.printer.PrintChat("[ID] x25519_pub_b64: " + base64.StdEncoding.EncodeToString(peer.X25519Public[:]))
	c.printer.PrintChat("[ID] wipe_token: " + token)
	return nil
}

func (c *Client) prepareOutgoing(line string) (string, error) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return "", errors.New("empty line")
	}

	msgText, isMsg := extractMessageText(trimmed)
	if isMsg {
		if strings.HasPrefix(msgText, "@pk:") {
			return c.encryptDirectMessage(msgText)
		}
		if strings.HasPrefix(msgText, "@") {
			return c.encryptDirectMessage(msgText)
		}
		return "", errors.New("unencrypted messages are disabled; use @pk:<fingerprint> or @alias for DMs")
	}

	if !strings.HasPrefix(trimmed, "/") {
		return "", errors.New("unencrypted messages are disabled; use @pk:<fingerprint> or @alias for DMs")
	}
	return trimmed, nil
}

func extractMessageText(line string) (string, bool) {
	lower := strings.ToLower(line)
	if strings.HasPrefix(lower, "/msg ") {
		return strings.TrimSpace(line[5:]), true
	}
	if strings.HasPrefix(line, "@") {
		return line, true
	}
	if !strings.HasPrefix(line, "/") {
		return line, true
	}
	return "", false
}

func (c *Client) encryptDirectMessage(msgText string) (string, error) {
	fields := strings.Fields(msgText)
	if len(fields) == 0 {
		return "", errors.New("invalid direct message")
	}
	originalToken := fields[0]
	targetToken, err := c.resolveTargetToken(originalToken)
	if err != nil {
		return "", err
	}
	body := strings.TrimSpace(strings.TrimPrefix(msgText, originalToken))
	if body == "" {
		return "", errors.New("direct message body is empty")
	}

	peerID := strings.TrimPrefix(targetToken, "@")
	peer, ok := c.peers[peerID]
	if !ok {
		return "", errors.New("unknown peer: " + peerID + " (use /trust)")
	}

	sharedKey, err := wipecrypto.DeriveSharedKey(c.identity, peer.X25519Public[:])
	if err != nil {
		return "", err
	}
	payload, err := wipecrypto.EncryptDM(sharedKey, []byte(body), c.identity.Ed25519Private)
	if err != nil {
		return "", err
	}
	data := base64.StdEncoding.EncodeToString(payload)

	wireMsg := wire.Message{
		Version: wire.Version,
		Type:    wire.TypeMsg,
		From:    c.identity.Fingerprint(),
		To:      "@" + peerID,
		Data:    data,
	}
	wireLine, err := wire.EncodeLine(wireMsg)
	if err != nil {
		return "", err
	}

	return "/msg " + targetToken + " " + wireLine, nil
}

func (c *Client) resolveTargetToken(token string) (string, error) {
	if !strings.HasPrefix(token, "@") {
		return "", errors.New("direct target must start with @")
	}
	if strings.HasPrefix(token, "@pk:") {
		return token, nil
	}
	alias := strings.TrimPrefix(token, "@")
	fp, ok := c.aliases[strings.ToLower(alias)]
	if !ok {
		return "", errors.New("unknown alias: " + alias)
	}
	return "@" + fp, nil
}

func (c *Client) handleIncoming(line string) bool {
	idx := strings.Index(line, wire.Version+"|")
	if idx < 0 {
		return false
	}

	wireLine := line[idx:]
	msg, err := wire.ParseLine(wireLine)
	if err != nil || msg.Type != wire.TypeMsg {
		return false
	}

	rawPayload, err := base64.StdEncoding.DecodeString(msg.Data)
	if err != nil {
		return false
	}

	const minEncryptedLen = 12 + 16 + 64
	if len(rawPayload) < minEncryptedLen {
		c.printer.PrintChat("[WARN] crypto: unencrypted payload dropped")
		return true
	}

	peerID := msg.From
	verifyKey := c.identity.Ed25519Public
	if msg.From == c.identity.Fingerprint() {
		peerID = strings.TrimPrefix(msg.To, "@")
	} else {
		verifyPeer, ok := c.peers[msg.From]
		if !ok {
			c.printer.PrintChat("[WARN] crypto: unknown peer " + msg.From)
			return true
		}
		verifyKey = verifyPeer.Ed25519Public
	}

	peer, ok := c.peers[peerID]
	if !ok && peerID != c.identity.Fingerprint() {
		c.printer.PrintChat("[WARN] crypto: unknown peer " + peerID)
		return true
	}

	sharedKey, err := wipecrypto.DeriveSharedKey(c.identity, peer.X25519Public[:])
	if err != nil {
		c.printer.PrintChat("[WARN] crypto: key derivation failed")
		return true
	}

	plain, err := wipecrypto.DecryptDM(sharedKey, rawPayload, verifyKey)
	if err != nil {
		c.printer.PrintChat("[WARN] crypto: decrypt failed")
		return true
	}

	prefix := c.humanizeDmPrefix(line[:idx])
	c.printer.PrintChat(prefix + string(plain))
	return true
}

func shortenFingerprint(fp string) string {
	if len(fp) <= 12 {
		return fp
	}
	return fp[:7] + "…" + fp[len(fp)-4:]
}

func (c *Client) humanizeDmPrefix(prefix string) string {
	if strings.HasPrefix(prefix, "[dm -> ") {
		return "[dm -> " + c.aliasForPrefix(prefix, "[dm -> ") + "] "
	}
	if strings.HasPrefix(prefix, "[dm <- ") {
		return "[dm <- " + c.aliasForPrefix(prefix, "[dm <- ") + "] "
	}
	return prefix
}

func (c *Client) aliasForPrefix(prefix string, marker string) string {
	start := len(marker)
	end := strings.Index(prefix[start:], "]")
	if end == -1 {
		return strings.TrimSpace(prefix)
	}
	raw := prefix[start : start+end]
	alias := c.aliasForFingerprint(raw)
	if alias == "" {
		return raw
	}
	return alias
}

func (c *Client) aliasForFingerprint(fp string) string {
	peer, ok := c.peers[fp]
	if !ok || peer.Alias == "" {
		return ""
	}
	return peer.Alias
}
