package install

import (
	"fmt"
	"strings"
)

const (
	markerPrefix       = "AGENT-HARNESS"
	legacyMarkerPrefix = "HARNESS"
)

type blockMatch struct {
	Body       string
	Start, End int
}

func marker(name string, begin bool, prefix string) string {
	position := "END"
	if begin {
		position = "BEGIN"
	}
	return fmt.Sprintf("<!-- %s:%s %s -->", prefix, position, name)
}

func extractBlock(text, name, prefix string) (blockMatch, bool, error) {
	begin := marker(name, true, prefix)
	end := marker(name, false, prefix)
	start := strings.Index(text, begin)
	finish := strings.Index(text, end)
	if start < 0 && finish < 0 {
		return blockMatch{}, false, nil
	}
	if start < 0 || finish < 0 || finish < start+len(begin) {
		return blockMatch{}, false, fmt.Errorf("unbalanced managed block %s", name)
	}
	if strings.Contains(text[start+len(begin):finish], begin) || strings.Contains(text[finish+len(end):], begin) || strings.Contains(text[finish+len(end):], end) {
		return blockMatch{}, false, fmt.Errorf("duplicate managed block %s", name)
	}
	bodyStart := start + len(begin)
	return blockMatch{
		Body:  strings.Trim(text[bodyStart:finish], "\n"),
		Start: start,
		End:   finish + len(end),
	}, true, nil
}

func renderBlock(name, body string) string {
	return marker(name, true, markerPrefix) + "\n" + strings.TrimSpace(body) + "\n" + marker(name, false, markerPrefix)
}

func replaceOrInsertBlock(text, name, body string) (string, error) {
	block := renderBlock(name, body)
	current, found, err := extractBlock(text, name, markerPrefix)
	if err != nil {
		return "", err
	}
	if found {
		return text[:current.Start] + block + text[current.End:], nil
	}
	legacy, found, err := extractBlock(text, name, legacyMarkerPrefix)
	if err != nil {
		return "", err
	}
	if found {
		return text[:legacy.Start] + block + text[legacy.End:], nil
	}

	leadingNewlines := 0
	switch {
	case text == "" || strings.HasSuffix(text, "\n\n"):
	case strings.HasSuffix(text, "\n"):
		leadingNewlines = 1
	default:
		leadingNewlines = 2
	}
	return text + strings.Repeat("\n", leadingNewlines) + block + "\n", nil
}

func removeBlock(text, name string) (string, string, bool, error) {
	current, found, err := extractBlock(text, name, markerPrefix)
	if err != nil || !found {
		return text, "", found, err
	}
	before := strings.TrimRight(text[:current.Start], "\r\n")
	after := strings.TrimLeft(text[current.End:], "\r\n")
	var updated string
	switch {
	case before != "" && after != "":
		updated = before + "\n\n" + strings.TrimRight(after, "\r\n") + "\n"
	case before != "":
		updated = before + "\n"
	case after != "":
		updated = strings.TrimRight(after, "\r\n") + "\n"
	}
	return updated, current.Body, true, nil
}
