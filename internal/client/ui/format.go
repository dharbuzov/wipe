package ui

import (
	"strings"
)

const prefixWidth = 2

type formatResult struct {
	line string
	icon string
	kind string
}

// FormatLine converts raw server text into a styled chat line.
func FormatLine(line string, color bool) string {
	res := classify(line)
	prefix := padIcon(res.icon)
	return prefix + applyStyle(res, color)
}

func classify(line string) formatResult {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return formatResult{line: "", icon: "•", kind: "system"}
	}

	if strings.HasPrefix(trimmed, "[dm -> ") {
		return formatResult{line: trimmed, icon: "→", kind: "dm-out"}
	}
	if strings.HasPrefix(trimmed, "[dm <- ") {
		return formatResult{line: trimmed, icon: "←", kind: "dm-in"}
	}

	if strings.HasPrefix(trimmed, "ERR ") || strings.HasPrefix(trimmed, "error ") {
		return formatResult{line: trimmed, icon: "✗", kind: "error"}
	}
	if strings.Contains(trimmed, "[PANIC]") {
		return formatResult{line: trimmed, icon: "✗", kind: "error"}
	}
	if strings.HasPrefix(trimmed, "[SYS]") {
		return formatResult{line: trimmed, icon: "•", kind: "system"}
	}
	if strings.HasPrefix(trimmed, "user ") && strings.HasSuffix(trimmed, " not found") {
		return formatResult{line: trimmed, icon: "✗", kind: "error"}
	}
	if strings.HasPrefix(trimmed, "cannot ") || strings.HasPrefix(trimmed, "no pending ") {
		return formatResult{line: trimmed, icon: "!", kind: "warn"}
	}
	if strings.HasPrefix(trimmed, "OK ") || strings.HasPrefix(trimmed, "direct request sent") {
		return formatResult{line: trimmed, icon: "✓", kind: "success"}
	}

	if strings.HasPrefix(trimmed, "[") && strings.Contains(trimmed, "] ") {
		if strings.Contains(trimmed, "] system:") {
			return formatResult{line: trimmed, icon: "•", kind: "system"}
		}
		return formatResult{line: trimmed, icon: "•", kind: "room"}
	}

	return formatResult{line: trimmed, icon: "•", kind: "system"}
}

func padIcon(icon string) string {
	if len(icon) >= prefixWidth {
		return icon + " "
	}
	return icon + strings.Repeat(" ", prefixWidth-len(icon)) + " "
}

func applyStyle(res formatResult, color bool) string {
	line := res.line
	switch res.kind {
	case "dm-out":
		return colorize(color, colorMagenta, highlightBracket(line, color))
	case "dm-in":
		return colorize(color, colorCyan, highlightBracket(line, color))
	case "error":
		return colorize(color, colorRed, line)
	case "warn":
		return colorize(color, colorYellow, line)
	case "success":
		return colorize(color, colorGreen, line)
	case "system":
		return colorize(color, colorDim, line)
	case "room":
		return highlightBracket(line, color)
	default:
		return line
	}
}

func highlightBracket(line string, color bool) string {
	start := strings.Index(line, "[")
	end := strings.Index(line, "]")
	if start != 0 || end == -1 {
		return line
	}
	room := line[start+1 : end]
	rest := strings.TrimSpace(line[end+1:])
	if rest == "" {
		return line
	}

	coloredRoom := colorize(color, colorBlue, "["+room+"]")

	parts := strings.SplitN(rest, ":", 2)
	if len(parts) != 2 {
		return coloredRoom + " " + rest
	}
	nick := strings.TrimSpace(parts[0])
	text := strings.TrimSpace(parts[1])
	coloredNick := colorize(color, colorBold+colorCyan, nick)
	return coloredRoom + " " + coloredNick + ": " + text
}
