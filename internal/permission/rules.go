package permission

import (
	"net/url"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/getxeyronoxz/xcli/internal/config"
)

type permissionRule struct {
	Tool string
	Spec string
}

func parseRule(raw string) permissionRule {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return permissionRule{}
	}
	if open := strings.Index(raw, "("); open > 0 && strings.HasSuffix(raw, ")") {
		return permissionRule{
			Tool: strings.ToLower(strings.TrimSpace(raw[:open])),
			Spec: strings.TrimSpace(raw[open+1 : len(raw)-1]),
		}
	}
	return permissionRule{Tool: strings.ToLower(raw)}
}

func wildcardMatch(pattern, value string) bool {
	expr := regexp.QuoteMeta(strings.ToLower(pattern))
	expr = strings.ReplaceAll(expr, `\*`, `.*`)
	matched, err := regexp.MatchString("^"+expr+"$", strings.ToLower(value))
	return err == nil && matched
}

func paramValue(opts CreatePermissionRequest) string {
	value := reflect.ValueOf(opts.Params)
	if value.IsValid() && value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	if value.IsValid() && value.Kind() == reflect.Struct {
		for _, name := range []string{"Command", "FilePath", "URL", "Path"} {
			field := value.FieldByName(name)
			if field.IsValid() && field.Kind() == reflect.String && field.String() != "" {
				return field.String()
			}
		}
	}
	if text, ok := opts.Params.(string); ok {
		return text
	}
	return opts.Description
}

func bashParts(command string) []string {
	// Parse the command into parts, respecting shell quoting and command substitution
	// This is a simplified parser that handles: quoted strings, command substitution $(...), backticks `...`
	var parts []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	inCommandSub := 0 // depth of $(...)
	inBacktick := false
	escaped := false

	for i := 0; i < len(command); i++ {
		c := command[i]

		if escaped {
			current.WriteByte(c)
			escaped = false
			continue
		}

		if c == '\\' && !inSingleQuote {
			escaped = true
			continue
		}

		if c == '\'' && !inDoubleQuote && !inBacktick && inCommandSub == 0 {
			inSingleQuote = !inSingleQuote
			current.WriteByte(c)
			continue
		}

		if c == '"' && !inSingleQuote && !inBacktick && inCommandSub == 0 {
			inDoubleQuote = !inDoubleQuote
			current.WriteByte(c)
			continue
		}

		if c == '`' && !inSingleQuote && !inDoubleQuote && inCommandSub == 0 {
			inBacktick = !inBacktick
			current.WriteByte(c)
			continue
		}

		if c == '$' && i+1 < len(command) && command[i+1] == '(' && !inSingleQuote && !inDoubleQuote && !inBacktick {
			inCommandSub++
			current.WriteByte(c)
			continue
		}

		if c == ')' && inCommandSub > 0 && !inSingleQuote && !inDoubleQuote && !inBacktick {
			inCommandSub--
			current.WriteByte(c)
			continue
		}

		if (c == ';' || c == '|' || c == '&' || c == '\n') && !inSingleQuote && !inDoubleQuote && inCommandSub == 0 && !inBacktick {
			part := strings.TrimSpace(current.String())
			if part != "" {
				parts = append(parts, part)
			}
			current.Reset()
			continue
		}

		current.WriteByte(c)
	}

	part := strings.TrimSpace(current.String())
	if part != "" {
		parts = append(parts, part)
	}

	if len(parts) == 0 {
		return []string{command}
	}
	return parts
}

func ruleMatches(rule permissionRule, tool, value, path string) bool {
	if !wildcardMatch(rule.Tool, tool) {
		return false
	}
	if rule.Spec == "" || rule.Spec == "*" {
		return true
	}
	spec := strings.TrimPrefix(strings.TrimSpace(rule.Spec), "./")
	lowerSpec := strings.ToLower(spec)
	if strings.HasPrefix(lowerSpec, "domain:") {
		parsed, err := url.Parse(value)
		if err != nil {
			return false
		}
		return wildcardMatch(strings.TrimPrefix(lowerSpec, "domain:"), parsed.Hostname())
	}
	return wildcardMatch(spec, value) || wildcardMatch(spec, strings.TrimPrefix(filepath.ToSlash(path), "./"))
}

func matchesRules(rules []string, tool, value, path string, requireAll bool) bool {
	if len(rules) == 0 {
		return false
	}
	parts := []string{value}
	if tool == "bash" {
		parts = bashParts(value)
	}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		matched := false
		for _, raw := range rules {
			if ruleMatches(parseRule(raw), tool, part, path) {
				matched = true
				break
			}
		}
		if requireAll && !matched {
			return false
		}
		if !requireAll && matched {
			return true
		}
	}
	return requireAll
}

func protectedPath(opts CreatePermissionRequest) bool {
	if opts.Action != "write" {
		return false
	}
	for _, segment := range strings.Split(filepath.ToSlash(opts.Path), "/") {
		if segment == ".git" || segment == ".xcli" {
			return true
		}
	}
	return false
}

func currentRules() config.Permissions {
	cfg := config.Get()
	if cfg == nil {
		return config.Permissions{}
	}
	return cfg.Permissions
}

func deniedByRules(opts CreatePermissionRequest) bool {
	value := paramValue(opts)
	return protectedPath(opts) || matchesRules(currentRules().Deny, opts.ToolName, value, opts.Path, false)
}

func askedByRules(opts CreatePermissionRequest) bool {
	return matchesRules(currentRules().Ask, opts.ToolName, paramValue(opts), opts.Path, false)
}

func allowedByRules(opts CreatePermissionRequest) bool {
	return matchesRules(currentRules().Allow, opts.ToolName, paramValue(opts), opts.Path, true)
}
