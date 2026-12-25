package main

import "strings"

type option struct{ ID, Section, Key, Value, Help string }

func walkINI(text string, visit func(option, string) string) string {
	lines := strings.SplitAfter(text, "\n")
	section := "General"
	var comments []string
	for index, line := range lines {
		trimmed := strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		switch {
		case strings.HasPrefix(trimmed, ";") || strings.HasPrefix(trimmed, "#"):
			comments = append(comments, strings.TrimSpace(trimmed[1:]))
		case strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]"):
			section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			comments = nil
		default:
			key, value, ok := strings.Cut(trimmed, "=")
			key = strings.TrimSpace(key)
			if ok && key != "" {
				id := strings.ToLower(section + "." + key)
				lines[index] = visit(option{id, section, key, strings.TrimSpace(value), strings.Join(comments, " ")}, line)
			}
			comments = nil
		}
	}
	return strings.Join(lines, "")
}

func parseINI(text string) []option {
	var options []option
	walkINI(text, func(field option, line string) string {
		options = append(options, field)
		return line
	})
	return options
}

func editINI(text string, values map[string]string) string {
	return walkINI(text, func(field option, line string) string {
		value, ok := values[field.ID]
		if !ok || value == field.Value {
			return line
		}
		head, tail, _ := strings.Cut(line, "=")
		suffix := tail[len(strings.TrimRight(tail, " \t\r\n")):]
		if strings.Trim(tail, " \t\r\n") == "" {
			suffix = ""
			if strings.HasSuffix(tail, "\r\n") {
				suffix = "\r\n"
			} else if strings.HasSuffix(tail, "\n") {
				suffix = "\n"
			}
		}
		return head + "= " + value + suffix
	})
}
